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
	for _, q := range []string{`ALTER TABLE sites DROP COLUMN publish_closed_at`, `ALTER TABLE notify_rules DROP CONSTRAINT notify_rules_kind_check`,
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
