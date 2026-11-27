// Command hack-copy carries the old Simple Hack into the new one: the events
// that have a real organiser (with everything attached and everyone they
// name), the operators and the key-only test accounts, into the new
// program's platform tables, its Hack tables and its data folder. It reads
// the old Postgres in one read-only snapshot and the old data folder, and
// writes only the new database and data folder. It shares its copy run with
// sh-copy (cmd/shared-copy).
//
//	hack-copy copy   [--also <slug>,...] [--replace-new-data]
//	                 copy, or copy again: keeps ids, upserts, removes what is gone. It stops,
//	                 naming them, when the new database holds accounts or events the old one
//	                 does not (made on the new program since a copy), unless --replace-new-data
//	hack-copy check  [--also <slug>,...]  compare old and new; prints each difference (none = pass)
//	hack-copy report [--also <slug>,...]  every event carried or left and why, counts carried and left
//
// Which events (SPEC d): the owner's two (hackherthon-demo,
// hackherthon-2026), every other event with at least one real organiser (an
// account signed up with an email, not under .invalid, and not issued as a
// key-only test account), and any slug given with --also. Events whose
// organisers are all test accounts stay behind.
//
// Who is carried: the operators, the key-only test accounts (signup_method
// issued: the prod smoke and the handed-out test keys sign in with their
// keys), and every account the carried events' rows name. Browser sessions
// are not carried: everyone signs in once more.
//
// Settings (environment):
//
//	OLD_DATABASE_URL     the old Hack database, a read-only role
//	OLD_DATA_DIR         the old data folder (/srv/simple-hack/sites)
//	DATABASE_URL         the new Hack database (empty, or an earlier copy)
//	SH_DATA_DIR          the new data folder
//	SH_APP_DOMAIN        simple-hack.app unless set
//	PASSCODE_ENC_KEY     the OLD Hack's PASSCODE_ENC_KEY, which the new program keeps: site
//	                     passcodes carry sealed as they are, webhook secrets are opened with
//	                     it and sealed again the new way
//	HACK_COPY_PROBE_KEY  optional, check only: a carried key, sent to the new program
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"simplehost/app"
	"simplehost/cmd/shared-copy"
	"simplehost/products/hack"
	hackcore "simplehost/products/hack/core"
)

// owners are the owner's two events, always carried.
var owners = []string{"hackherthon-demo", "hackherthon-2026"}

type config struct {
	New           app.Config
	OldDB, OldDir string
	Also          []string // more events to carry, by slug
	ProbeKey      string
	ReplaceNew    bool // copy: delete accounts and events the old database does not name
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || !slices.Contains([]string{"copy", "check", "report"}, args[0]) {
		usage()
	}
	cfg := config{New: hack.Config(), OldDB: os.Getenv("OLD_DATABASE_URL"), OldDir: os.Getenv("OLD_DATA_DIR"),
		ProbeKey: os.Getenv("HACK_COPY_PROBE_KEY")}
	if i := slices.Index(args, "--replace-new-data"); i > 0 && args[0] == "copy" {
		cfg.ReplaceNew, args = true, slices.Delete(args, i, i+1)
	}
	switch {
	case len(args) == 3 && args[1] == "--also":
		cfg.Also = strings.Split(args[2], ",")
	case len(args) != 1:
		usage()
	}
	n, err := run(context.Background(), cfg, args[0], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hack-copy:", err)
		os.Exit(1)
	}
	if args[0] == "check" && n > 0 {
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: hack-copy copy|check|report [--also <slug>,...] (copy also: [--replace-new-data])")
	os.Exit(2)
}

// runner is one command: the shared copy run, the new Hack program's app
// (its schema, its sealing, and for check its routes), and the old key.
type runner struct {
	*sharedcopy.Run
	cfg  config
	a    *app.App
	seal *oldSeal
}

// run does one command and returns its count: changes made (copy),
// differences (check) or lines (report).
func run(ctx context.Context, cfg config, cmd string, out io.Writer) (int, error) {
	if cfg.OldDB == "" || cfg.OldDir == "" || cfg.New.DatabaseURL == "" || cfg.New.DataDir == "" || cfg.New.PasscodeKey == "" {
		return 0, fmt.Errorf("set OLD_DATABASE_URL, OLD_DATA_DIR, DATABASE_URL, SH_DATA_DIR and PASSCODE_ENC_KEY")
	}
	seal, err := newOldSeal(cfg.New.PasscodeKey)
	if err != nil {
		return 0, err
	}
	oldDB, tx, newDB, err := sharedcopy.Open(ctx, cfg.OldDB, cfg.New.DatabaseURL)
	if err != nil {
		return 0, err
	}
	defer oldDB.Close()
	defer tx.Rollback()
	defer newDB.Close()
	// The new program's own schema and sealing: app.New applies the schema
	// as the program does when it starts. The copy needs no country file.
	nc := cfg.New
	nc.CountryFile = ""
	hackcore.Configure(hack.Settings())
	a, err := app.New(ctx, nc, hack.Schema...)
	if err != nil {
		return 0, err
	}
	defer a.Close()
	r := &runner{cfg: cfg, a: a, seal: seal, Run: &sharedcopy.Run{Old: tx, New: newDB, Sites: a.Sites, OldDir: cfg.OldDir, DataDir: nc.DataDir,
		App: nc.AppDomain, Frags: frags(append(slices.Clone(owners), cfg.Also...)), Keep: map[string]bool{}, Tmp: filepath.Join(nc.DataDir, ".hack-copy"),
		ReplaceNew: cfg.ReplaceNew}}
	// Every table the copy may delete from is guarded: its own list is the only one.
	for _, t := range r.tables() {
		r.Guard = append(r.Guard, t.Name)
	}
	if err := r.unique(ctx); err != nil {
		return 0, err
	}
	os.RemoveAll(r.Tmp)
	if err := os.MkdirAll(r.Tmp, 0o755); err != nil {
		return 0, err
	}
	defer os.RemoveAll(r.Tmp)
	switch cmd {
	case "copy":
		if err := r.Copy(ctx, r.tables(), nil); err != nil {
			return r.Changes, err
		}
		// The running program keeps its address lookups in memory.
		fmt.Fprintf(out, "%d changes. Restart simple-hack so it sees them.\n", r.Changes)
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

// unique stops when two carried accounts share an email once lower-cased:
// the new people table holds each email once.
func (r *runner) unique(ctx context.Context) error {
	var n int
	err := r.Old.QueryRowContext(ctx, r.SQL(`SELECT count(*) FROM (SELECT `+email+` AS e FROM users WHERE id IN {people}
		GROUP BY 1 HAVING count(*) > 1) x`)).Scan(&n)
	if err == nil && n > 0 {
		return fmt.Errorf("%d emails belong to more than one carried account; merge them in the old database first", n)
	}
	return err
}
