// Package sharedcopy is the part sh-copy and hack-copy share: one copy run from
// an old service (the old platform's Postgres in one read-only snapshot, and
// its data folder) into a new database and data folder. Tables are copied as
// text through declared old-side queries, keeping old ids; site versions,
// saved data (KV, SQLite, files and the older Postgres kinds) and own domains
// with their certificates are converted the one way both tools use.
//
// Old-side queries name the sites that move as {copied}, the people that move
// as {people}, a copied site's new owner as {owner} (over the old site s) and
// the shared domains that move as {families}; the tool sets them in Frags.
// {dir} (a site's old folder), {app} (the new app domain) and {never} (the
// time given to rows the old service left undated) are filled here.
package sharedcopy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/lib/pq"

	"simplehost/core/db"
	sites "simplehost/sites/core"
)

// Run is one command's state.
type Run struct {
	Old     *sql.Tx // one read-only snapshot of the old database
	New     *sql.DB
	Sites   *sites.Sites
	OldDir  string            // the old data folder
	DataDir string            // the new data folder
	CertDir string            // the old live/ folder of carried certificates
	App     string            // the new app domain
	Frags   map[string]string // {copied}, {people}, {owner}, {families}
	Tmp     string            // scratch folder inside the new data folder
	Keep    map[string]bool   // new folders and files the copy wants (the rest is pruned)
	Changes int               // copy: rows and files changed
	Diffs   []string          // check: differences found
	Notes   []Note            // report: things not carried
	// Guard names the tables whose rows the old service does not name
	// (accounts, events made on the new program since a copy) stop the
	// copy, which would remove them, unless ReplaceNew is set.
	Guard      []string
	ReplaceNew bool
}

// Note is one thing not carried, for report.
type Note struct{ What, SiteID, OwnerID, Detail string }

// Table is one new table: its columns (the first Keys of them are the key)
// and the old-side query giving them, or a Go function for tables whose rows
// come with files or need Go to make.
type Table struct {
	Name string
	Keys int
	Cols []string
	Old  string
	Rows func(ctx context.Context, write bool) ([]Row, error)
}

// Row is one row, every value as text.
type Row = []sql.NullString

// SiteDir is a site's folder under the old data folder.
const SiteDir = `(CASE WHEN s.deleted_at IS NULL THEN 'by-id/' || s.user_id || '/' || s.name ELSE 'deleted/' || s.user_id || '/' || s.id END)`

// IsShort: a custom domain that is one label under the app domain, a free short name.
const IsShort = `lower(s.custom_domain) = split_part(lower(s.custom_domain), '.', 1) || '.' || {app}`

// RecentVisits: the site had people visiting in the last 90 days.
const RecentVisits = `(EXISTS (SELECT 1 FROM site_view_hourly h WHERE h.site_id = s.id AND h.class = 'person' AND h.hour > now() - interval '90 days')
	OR EXISTS (SELECT 1 FROM site_view_daily d WHERE d.site_id = s.id AND d.day > now() - interval '90 days'))`

// Open opens the old database read-only, in one repeatable-read snapshot,
// and the new one. Both sides speak UTC, so values compare as text.
func Open(ctx context.Context, oldDSN, newDSN string) (*sql.DB, *sql.Tx, *sql.DB, error) {
	oldURL, err := withParams(oldDSN, "default_transaction_read_only", "on")
	if err != nil {
		return nil, nil, nil, err
	}
	newURL, err := withParams(newDSN)
	if err != nil {
		return nil, nil, nil, err
	}
	oldDB, err := db.Open(ctx, oldURL)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("old database: %w", err)
	}
	tx, err := oldDB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		oldDB.Close()
		return nil, nil, nil, err
	}
	newDB, err := db.Open(ctx, newURL)
	if err != nil {
		tx.Rollback()
		oldDB.Close()
		return nil, nil, nil, fmt.Errorf("new database: %w", err)
	}
	return oldDB, tx, newDB, nil
}

// withParams adds run-time settings to a postgres:// address.
func withParams(dsn string, kv ...string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("database addresses must be postgres://... URLs")
	}
	q := u.Query()
	q.Set("timezone", "UTC")
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// SQL fills the fragments of an old-side query.
func (r *Run) SQL(q string) string {
	pairs := []string{"{dir}", SiteDir, "{app}", pq.QuoteLiteral(r.App), "{never}", "'2025-01-01 00:00:00+00'::timestamptz"}
	for k, v := range r.Frags {
		pairs = append(pairs, k, v)
	}
	// Twice: a fragment may itself name another ({owner} names {copied}).
	rep := strings.NewReplacer(pairs...)
	return rep.Replace(rep.Replace(q))
}

func (r *Run) Diff(format string, a ...any) { r.Diffs = append(r.Diffs, fmt.Sprintf(format, a...)) }

func (r *Run) Note(what, siteID, format string, a ...any) {
	r.Notes = append(r.Notes, Note{what, siteID, "", fmt.Sprintf(format, a...)})
}

// Cols is a column list written as one string.
func Cols(s string) []string { return strings.Fields(s) }

// Text is a present value.
func Text(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }

// texts selects every column as its text form, so both sides compare as text
// and every value goes back in as text.
func texts(cs []string) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = `"` + c + `"::text`
	}
	return strings.Join(out, ", ")
}

// Query reads rows as text.
func Query(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, sqlText string, args ...any) ([]Row, error) {
	rows, err := q.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("%w in: %.80s", err, strings.Join(strings.Fields(sqlText), " "))
	}
	defer rows.Close()
	n, _ := rows.Columns()
	var out []Row
	for rows.Next() {
		x := make(Row, len(n))
		ptrs := make([]any, len(x))
		for i := range x {
			ptrs[i] = &x[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Want is what the old service says the table should hold.
func (r *Run) Want(ctx context.Context, t Table, write bool) ([]Row, error) {
	if t.Rows != nil {
		return t.Rows(ctx, write)
	}
	q := fmt.Sprintf(`SELECT %s FROM (%s) x(%s)`, texts(t.Cols), r.SQL(t.Old), `"`+strings.Join(t.Cols, `", "`)+`"`)
	return Query(ctx, r.Old, q)
}

// Key is a row's key as one string.
func Key(x Row, n int) string {
	var b strings.Builder
	for _, v := range x[:n] {
		if v.Valid {
			b.WriteString(v.String)
		} else {
			b.WriteString("\x01")
		}
		b.WriteByte(0)
	}
	return b.String()
}

// Copy writes every table: removals first (in reverse order, so nothing
// still points at a removed row and unique values are free), then upserts
// that change only rows that differ, then finish (nil: nothing) in the same
// transaction. Folders the copy no longer wants go last.
func (r *Run) Copy(ctx context.Context, tables []Table, finish func(*sql.Tx) error) error {
	want := make([][]Row, len(tables))
	for i, t := range tables {
		var err error
		if want[i], err = r.Want(ctx, t, true); err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
	}
	tx, err := r.New.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var refused []error // every guarded table is named, not only the first
	for i := len(tables) - 1; i >= 0; i-- {
		t, wanted := tables[i], map[string]bool{}
		for _, x := range want[i] {
			wanted[Key(x, t.Keys)] = true
		}
		have, err := Query(ctx, tx, `SELECT `+texts(t.Cols[:t.Keys])+` FROM `+t.Name)
		if err != nil {
			return err
		}
		where := make([]string, t.Keys)
		for j, c := range t.Cols[:t.Keys] {
			where[j] = fmt.Sprintf(`"%s"::text = $%d`, c, j+1)
		}
		doomed := []string{}
		for _, x := range have {
			if !wanted[Key(x, t.Keys)] {
				doomed = append(doomed, strings.TrimSuffix(strings.ReplaceAll(Key(x, t.Keys), "\x00", " "), " "))
			}
		}
		if err := r.guard(t.Name, doomed); err != nil {
			refused = append(refused, err)
			continue
		}
		for _, x := range have {
			if !wanted[Key(x, t.Keys)] {
				if _, err := tx.ExecContext(ctx, `DELETE FROM `+t.Name+` WHERE `+strings.Join(where, " AND "), Args(x)...); err != nil {
					return fmt.Errorf("%s: %w", t.Name, err)
				}
				r.Changes++
			}
		}
	}
	if len(refused) > 0 {
		return errors.Join(refused...)
	}
	for i, t := range tables {
		types := map[string]string{}
		typed, err := Query(ctx, tx, `SELECT attname, format_type(atttypid, atttypmod) FROM pg_attribute WHERE attrelid = $1::regclass AND attnum > 0`, t.Name)
		for _, x := range typed {
			types[x[0].String] = x[1].String
		}
		if err != nil {
			return err
		}
		stmt, err := tx.PrepareContext(ctx, upsert(t, types))
		if err != nil {
			return err
		}
		for _, x := range want[i] {
			res, err := stmt.ExecContext(ctx, Args(x)...)
			if err != nil {
				return fmt.Errorf("%s %q: %w", t.Name, Key(x, t.Keys), err)
			}
			n, _ := res.RowsAffected()
			r.Changes += int(n)
		}
		stmt.Close()
	}
	if finish != nil {
		if err := finish(tx); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return r.prune()
}

// guard refuses to remove rows of a Guard table, naming each one, unless
// ReplaceNew is set: after the switch they are new data, not leftovers.
func (r *Run) guard(table string, doomed []string) error {
	if len(doomed) == 0 || r.ReplaceNew || !slices.Contains(r.Guard, table) {
		return nil
	}
	return fmt.Errorf("the new database holds %d %s rows the old one does not name; the copy would delete them (and what hangs on them): %s. "+
		"Nothing was changed. If that is truly wanted, run again with --replace-new-data", len(doomed), table, strings.Join(doomed, ", "))
}

// upsert writes one row given as text; each value is cast to its column's
// type, so bytea, arrays and JSON go in exactly as they read out.
func upsert(t Table, types map[string]string) string {
	ph, set, mine, theirs := make([]string, len(t.Cols)), []string{}, []string{}, []string{}
	for i, c := range t.Cols {
		ph[i] = fmt.Sprintf("$%d::text::%s", i+1, types[c])
		if i >= t.Keys {
			set = append(set, fmt.Sprintf(`"%s" = EXCLUDED."%s"`, c, c))
			mine, theirs = append(mine, t.Name+`."`+c+`"`), append(theirs, `EXCLUDED."`+c+`"`)
		}
	}
	q := fmt.Sprintf(`INSERT INTO %s ("%s") VALUES (%s) ON CONFLICT ("%s") `, t.Name, strings.Join(t.Cols, `", "`), strings.Join(ph, ", "),
		strings.Join(t.Cols[:t.Keys], `", "`))
	if len(set) == 0 {
		return q + `DO NOTHING`
	}
	return q + fmt.Sprintf(`DO UPDATE SET %s WHERE (%s) IS DISTINCT FROM (%s)`, strings.Join(set, ", "), strings.Join(mine, ", "), strings.Join(theirs, ", "))
}

// Args is a row as query arguments.
func Args(x Row) []any {
	out := make([]any, len(x))
	for i, v := range x {
		out[i] = v
	}
	return out
}

// Compare reads every new table and lists how it differs from what the old
// service says it should hold. Secrets are never printed: only the column.
func (r *Run) Compare(ctx context.Context, tables []Table) error {
	for _, t := range tables {
		want, err := r.Want(ctx, t, false)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
		have, err := Query(ctx, r.New, `SELECT `+texts(t.Cols)+` FROM `+t.Name)
		if err != nil {
			return err
		}
		got := map[string]Row{}
		for _, x := range have {
			got[Key(x, t.Keys)] = x
		}
		for _, x := range want {
			k := Key(x, t.Keys)
			y, ok := got[k]
			delete(got, k)
			if !ok {
				r.Diff("%s %s: missing in the new database", t.Name, Show(x, t.Keys))
				continue
			}
			for i := t.Keys; i < len(t.Cols); i++ {
				if x[i] != y[i] {
					r.Diff("%s %s: %s differs", t.Name, Show(x, t.Keys), t.Cols[i])
				}
			}
		}
		for _, y := range got {
			r.Diff("%s %s: in the new database but not in the old", t.Name, Show(y, t.Keys))
		}
	}
	return nil
}

// Show is a row's key for a difference line. Hashed keys are shortened.
func Show(x Row, n int) string {
	parts := make([]string, n)
	for i, v := range x[:n] {
		parts[i] = v.String
		if len(parts[i]) > 40 {
			parts[i] = parts[i][:12] + "…"
		}
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// T is a table copied by an old-side query.
func T(name string, keys int, cols, old string) Table {
	return Table{Name: name, Keys: keys, Cols: Cols(cols), Old: old}
}

// G is a table whose rows a Go function makes.
func G(name string, keys int, cols string, rows func(ctx context.Context, write bool) ([]Row, error)) Table {
	return Table{Name: name, Keys: keys, Cols: Cols(cols), Rows: rows}
}
