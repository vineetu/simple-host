// Command sh-copy copies the old Simple Host's people, sites and saved data
// into the new service, checks the copy, and lists the owners affected by
// what is left behind. It reads the old Postgres in one read-only snapshot
// and the old data folder, and writes only the new database and data folder.
//
//	sh-copy copy     copy, or copy again: keeps ids, upserts, removes what is gone
//	sh-copy check    compare old and new; prints each difference (none = pass)
//	sh-copy report   the owners affected by something dropped
//
// Environment: for the old service OLD_DATABASE_URL (a read-only role),
// OLD_DATA_DIR, OLD_CERT_READY_DIR (one file per handle that has its own
// certificate, so keeps <site>.<handle>.<app domain>) and OLD_LETSENCRYPT_DIR
// (the live/ folder of carried certificates); for the new one DATABASE_URL,
// SH_DATA_DIR, SH_APP_DOMAIN and SH_SITE_DOMAIN as it reads them.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/cmd/shared-copy"
	"simplehost/core/db"
	data "simplehost/data/core"
	sites "simplehost/sites/core"
)

type config struct {
	New                                     app.Config
	OldDB, OldDir, OldCertReady, OldCertDir string
}

func main() {
	if len(os.Args) != 2 || !slices.Contains([]string{"copy", "check", "report"}, os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: sh-copy copy|check|report")
		os.Exit(2)
	}
	cfg := config{New: app.FromEnv(), OldDB: os.Getenv("OLD_DATABASE_URL"), OldDir: os.Getenv("OLD_DATA_DIR"),
		OldCertReady: os.Getenv("OLD_CERT_READY_DIR"), OldCertDir: os.Getenv("OLD_LETSENCRYPT_DIR")}
	n, err := run(context.Background(), cfg, os.Args[1], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sh-copy:", err)
		os.Exit(1)
	}
	if os.Args[1] == "check" && n > 0 {
		os.Exit(1)
	}
}

// runner is one command: the shared copy run plus Simple Host's own settings.
type runner struct {
	*sharedcopy.Run
	cfg config
}

// run does one command and returns its count: changes made (copy),
// differences (check) or affected lines (report).
func run(ctx context.Context, cfg config, cmd string, out io.Writer) (int, error) {
	if cfg.OldDB == "" || cfg.OldDir == "" || cfg.OldCertReady == "" || cfg.OldCertDir == "" || cfg.New.DatabaseURL == "" {
		return 0, fmt.Errorf("set OLD_DATABASE_URL, OLD_DATA_DIR, OLD_CERT_READY_DIR, OLD_LETSENCRYPT_DIR and DATABASE_URL")
	}
	oldDB, tx, newDB, err := sharedcopy.Open(ctx, cfg.OldDB, cfg.New.DatabaseURL)
	if err != nil {
		return 0, err
	}
	defer oldDB.Close()
	defer tx.Rollback()
	defer newDB.Close()
	if err := db.Apply(ctx, newDB, access.Schema, sites.Schema, data.Schema, db.Schema); err != nil {
		return 0, err
	}
	nc := cfg.New
	r := &runner{cfg: cfg, Run: &sharedcopy.Run{Old: tx, New: newDB, OldDir: cfg.OldDir, DataDir: nc.DataDir, CertDir: cfg.OldCertDir, App: nc.AppDomain,
		Frags: map[string]string{"{copied}": copiedSites, "{people}": "(SELECT id FROM users)", "{owner}": "s.user_id", "{families}": "address_families"},
		Keep:  map[string]bool{}, Tmp: filepath.Join(nc.DataDir, ".sh-copy")}}
	if r.Sites, err = sites.New(newDB, &access.People{DB: newDB}, nc.DataDir, nc.AppDomain, nc.SiteDomain, nc.PasscodeKey); err != nil {
		return 0, err
	}
	os.RemoveAll(r.Tmp)
	if err := os.MkdirAll(r.Tmp, 0o755); err != nil {
		return 0, err
	}
	defer os.RemoveAll(r.Tmp)
	switch cmd {
	case "copy":
		// The idle clock of every site starts on the day it is copied.
		err := r.Copy(ctx, r.tables(), func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE sites SET last_visit_at = now() WHERE last_visit_at IS NULL`)
			return err
		})
		if err != nil {
			return r.Changes, err
		}
		// The running service keeps its address lookups in memory.
		fmt.Fprintf(out, "%d changes. Restart simple-host-next so it sees them.\n", r.Changes)
		return r.Changes, nil
	case "check":
		if err := r.check(ctx); err != nil {
			return len(r.Diffs), err
		}
		for _, d := range r.Diffs {
			fmt.Fprintln(out, d)
		}
		fmt.Fprintf(out, "%d differences\n", len(r.Diffs))
		return len(r.Diffs), nil
	}
	return r.report(ctx, out)
}
