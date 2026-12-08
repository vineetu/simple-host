// Package db opens Postgres, applies the embedded schema, and writes the
// events table: the one way a feature tells another that something happened.
package db

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Schema is the ops tables (events, notifications, downloads, admin counts)
// and schema_version. It references people and sites, so it is applied last.
//
//go:embed schema.sql
var Schema string

// Version is the schema version the embedded files describe. A database
// at an older version gets the changes in upgrades, in order.
const Version = 5

// upgrades[v] takes a database from version v to v+1. Each one can be run again on a
// database that already has its changes: going back to an older program means
// deleting the newer schema_version rows, and the newer program then upgrades again.
var upgrades = map[int]string{
	1: `ALTER TABLE sites ADD COLUMN IF NOT EXISTS publish_closed_at TIMESTAMPTZ;
ALTER TABLE notify_rules DROP CONSTRAINT IF EXISTS notify_rules_kind_check;
ALTER TABLE notify_rules ADD CONSTRAINT notify_rules_kind_check CHECK (kind IN ('data', 'access', 'hook'));`,
	2: `ALTER TABLE oauth_codes ADD COLUMN IF NOT EXISTS grant_id UUID REFERENCES oauth_grants(id) ON DELETE SET NULL;
ALTER TABLE oauth_tokens ADD COLUMN IF NOT EXISTS used_at TIMESTAMPTZ;`,
	3: `ALTER TABLE events ADD COLUMN IF NOT EXISTS hook_namespace TEXT GENERATED ALWAYS AS (CASE WHEN kind = 'hook' THEN body->>'namespace' END) STORED;
DELETE FROM events e WHERE kind = 'hook' AND NOT EXISTS (
	SELECT 1 FROM namespaces n WHERE n.site_id = e.site_id AND n.name = e.hook_namespace AND n.created_at <= e.at);
ALTER TABLE events DROP CONSTRAINT IF EXISTS events_site_id_hook_namespace_fkey;
ALTER TABLE events ADD CONSTRAINT events_site_id_hook_namespace_fkey FOREIGN KEY (site_id, hook_namespace) REFERENCES namespaces(site_id, name) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS events_hook_at ON events (at) WHERE kind = 'hook';`,
	4: `ALTER TABLE people ADD COLUMN IF NOT EXISTS source TEXT, ADD COLUMN IF NOT EXISTS campaign TEXT;`,
}

// Q is a *sql.DB or a *sql.Tx.
type Q interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Open connects to Postgres at url (postgres://...) and checks it answers.
func Open(ctx context.Context, url string) (*sql.DB, error) {
	conn, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(20)
	conn.SetConnMaxIdleTime(5 * time.Minute)
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("database does not answer: %w", err)
	}
	return conn, nil
}

// Apply creates every table on an empty database, in one transaction, from
// the modules' schema files in the order given. A database at an older
// version is upgraded; one already at Version is left as it is.
func Apply(ctx context.Context, conn *sql.DB, schemas ...string) error {
	var done bool
	err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'schema_version')`).Scan(&done)
	if err != nil {
		return err
	}
	if done {
		var v int
		if err := conn.QueryRowContext(ctx, `SELECT COALESCE(max(version), 0) FROM schema_version`).Scan(&v); err != nil {
			return err
		}
		if v > Version || upgrades[v] == "" && v != Version {
			return fmt.Errorf("database schema is version %d, this program needs %d", v, Version)
		}
		for ; v < Version; v++ {
			// A short lock wait, tried a few times: an ALTER waiting behind a long
			// transaction would hold every live request on that table behind it.
			for try := 1; ; try++ {
				err := upgrade(ctx, conn, v)
				if err == nil {
					break
				}
				if try == 5 || !strings.Contains(err.Error(), "lock timeout") {
					return fmt.Errorf("upgrade schema to version %d: %w", v+1, err)
				}
				time.Sleep(time.Duration(try) * time.Second)
			}
		}
		return nil
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range schemas {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_version (version) VALUES ($1)`, Version); err != nil {
		return err
	}
	return tx.Commit()
}

// upgrade takes the database from version v to v+1 in one transaction.
func upgrade(ctx context.Context, conn *sql.DB, v int) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SET LOCAL lock_timeout = '5s'`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, upgrades[v]); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_version (version) VALUES ($1)`, v+1); err != nil {
		return err
	}
	return tx.Commit()
}

// Event records something the owner (a person or team) may be told about.
// kind is "data" (saved data changed) or "access" (someone asked for access).
// siteID may be "". Write it in the same transaction as the change.
func Event(ctx context.Context, q Q, kind, ownerID, siteID string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	var site any
	if siteID != "" {
		site = siteID
	}
	_, err = q.ExecContext(ctx, `INSERT INTO events (kind, owner_id, site_id, body) VALUES ($1, $2, $3, $4)`, kind, ownerID, site, b)
	return err
}

// ApplyProduct applies a product's schema: steps[0] is its tables, each
// later step one change, in order. Each step is applied once, in its own
// transaction, and recorded in product_schema(n). No steps: nothing (Simple
// Host has none, so its database has no product_schema).
func ApplyProduct(ctx context.Context, conn *sql.DB, steps []string) error {
	return ApplyProductSteps(ctx, conn, len(steps), func(i int, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, steps[i])
		return err
	})
}

// ApplyProductSteps applies each numbered change once in the same transaction
// as its receipt. A product can move data using its owning packages' APIs.
func ApplyProductSteps(ctx context.Context, conn *sql.DB, count int, apply func(int, *sql.Tx) error) error {
	if count == 0 {
		return nil
	}
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS product_schema (n INTEGER PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	for i := range count {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO product_schema (n) VALUES ($1) ON CONFLICT DO NOTHING`, i+1)
		if err == nil {
			if n, _ := res.RowsAffected(); n == 1 {
				err = apply(i, tx)
			}
		}
		if err == nil {
			err = tx.Commit()
		}
		tx.Rollback()
		if err != nil {
			return fmt.Errorf("product schema step %d: %w", i+1, err)
		}
	}
	return nil
}

// EventsAfter is the events of one kind on the sites given, after cursor
// (an event id), oldest first, at most 100: a product reads its own kind of
// events this way (a "hook" rule's data changes) and keeps its own cursor.
func EventsAfter(ctx context.Context, q Q, cursor int64, kind string, siteIDs []string) ([]Change, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, at, site_id, body FROM events WHERE id > $1 AND kind = $2 AND site_id::text = ANY($3)
		ORDER BY id LIMIT 100`, cursor, kind, pq.Array(siteIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Change
	for rows.Next() {
		var c Change
		var raw []byte
		if err := rows.Scan(&c.ID, &c.At, &c.SiteID, &raw); err != nil {
			return nil, err
		}
		json.Unmarshal(raw, &c.Body)
		out = append(out, c)
	}
	return out, rows.Err()
}

// Change is one event as EventsAfter reads it.
type Change struct {
	ID     int64
	At     time.Time
	SiteID string
	Body   map[string]string
}
