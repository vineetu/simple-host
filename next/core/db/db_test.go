package db_test

import (
	"context"
	"testing"

	access "simplehost/access/core"
	"simplehost/core/db"
	"simplehost/core/testkit"
	data "simplehost/data/core"
	sites "simplehost/sites/core"
)

// A database at schema version 1 (the live Simple Host's before the product
// seam) is upgraded in place at start: the publish lock column and the
// product watch kind, nothing else touched.
func TestUpgradeFromVersion1(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(ctx, testkit.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	all := []string{access.Schema, sites.Schema, data.Schema, db.Schema}
	if err := db.Apply(ctx, conn, all...); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`ALTER TABLE people DROP COLUMN source, DROP COLUMN campaign`,
		`ALTER TABLE events DROP COLUMN hook_namespace`, `DROP INDEX events_hook_at`,
		`ALTER TABLE sites DROP COLUMN publish_closed_at`, `ALTER TABLE notify_rules DROP CONSTRAINT notify_rules_kind_check`,
		`ALTER TABLE notify_rules ADD CONSTRAINT notify_rules_kind_check CHECK (kind IN ('data', 'access'))`, `DELETE FROM schema_version`,
		`INSERT INTO schema_version (version) VALUES (1)`} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Apply(ctx, conn, all...); err != nil {
		t.Fatal(err)
	}
	var v int
	var col bool
	conn.QueryRowContext(ctx, `SELECT max(version) FROM schema_version`).Scan(&v)
	conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'sites' AND column_name = 'publish_closed_at')`).Scan(&col)
	if v != db.Version || !col {
		t.Fatalf("version %d, column %v", v, col)
	}
	if err := db.Apply(ctx, conn, all...); err != nil { // at Version: left as it is
		t.Fatal(err)
	}
	if err := db.ApplyProduct(ctx, conn, []string{`CREATE TABLE p_one (id INT)`, `ALTER TABLE p_one ADD COLUMN name TEXT`}); err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyProduct(ctx, conn, []string{`CREATE TABLE p_one (id INT)`, `ALTER TABLE p_one ADD COLUMN name TEXT`}); err != nil {
		t.Fatalf("a product step ran twice: %v", err)
	}
}

// Upgrading an existing queue keeps pending hooks for the current store. Rows
// left by a deleted store (including a reused name) have no recipient.
func TestUpgradeQueuedHookEvents(t *testing.T) {
	k := testkit.Start(t)
	ctx, a := t.Context(), k.App
	nina := k.Person(t, "nina")
	site, err := a.Sites.Create(ctx, nina.ID, "cafe")
	if err != nil {
		t.Fatal(err)
	}
	k.Exec(t, `ALTER TABLE events DROP COLUMN hook_namespace; DROP INDEX events_hook_at; DELETE FROM schema_version WHERE version > 3;
		INSERT INTO schema_version (version) VALUES (3)`)
	for _, name := range []string{"kept", "gone", "reused"} {
		if err := a.Data.Create(ctx, site, name); err != nil {
			t.Fatal(err)
		}
		if err := db.Event(ctx, a.DB, "hook", nina.ID, site.ID, map[string]string{"namespace": name, "fields": "value"}); err != nil {
			t.Fatal(err)
		}
	}
	k.Exec(t, `DELETE FROM namespaces WHERE site_id = $1 AND name IN ('gone', 'reused')`, site.ID)
	if err := a.Data.Create(ctx, site, "reused"); err != nil {
		t.Fatal(err)
	}
	if err := db.Apply(ctx, a.DB); err != nil {
		t.Fatal(err)
	}
	rows, err := db.EventsAfter(ctx, a.DB, 0, "hook", []string{site.ID})
	if err != nil || len(rows) != 1 || rows[0].Body["namespace"] != "kept" {
		t.Fatalf("queued after upgrade: %v, %v", rows, err)
	}
	k.Exec(t, `DELETE FROM namespaces WHERE site_id = $1 AND name = 'kept'`, site.ID)
	rows, err = db.EventsAfter(ctx, a.DB, 0, "hook", []string{site.ID})
	if err != nil || len(rows) != 0 {
		t.Fatalf("queued after deleting the upgraded store: %v, %v", rows, err)
	}
}
