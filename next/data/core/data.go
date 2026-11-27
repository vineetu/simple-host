// Package data (data/core) owns saved data: one SQLite file per site
// namespace, holding the owner's tables plus _values and _files. It opens
// that file sandboxed behind exactly two guards (a size cap per site and a
// time limit per query), compiles the namespace's rules, checks Turnstile and
// records data-change events.
package data

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"

	"simplehost/core/db"
	"simplehost/core/limits"
	"simplehost/core/web"
	"simplehost/data/core/rules"
	sites "simplehost/sites/core"
)

// Schema is the data module's table (namespaces). Applied after sites.Schema.
//
//go:embed schema.sql
var Schema string

// Data opens namespaces and checks the rules around them.
type Data struct {
	DB *sql.DB
	// Dir is the data folder: Dir/sites/<site id>/data/<namespace>.sqlite.
	Dir string
	// TurnstileURL is Cloudflare's siteverify address (the fake in tests);
	// TurnstileSecret is the platform's one Turnstile secret.
	TurnstileURL, TurnstileSecret string
	Client                        *http.Client
}

// NS is one open namespace. Close it when the request is done.
type NS struct {
	Site  *sites.Site
	Name  string
	Rules map[string]json.RawMessage // table, "_values" or "_files" -> rule set
	// SpamCheck: the owner switched on the spam check for this namespace.
	SpamCheck bool
	db        *sql.DB
	conn      *sql.Conn     // the one connection: this namespace's sandbox
	raw       *sqlite3.Conn // the same, under database/sql
	spent     bool          // the sandbox ran out of memory
	done      func()        // gives the sandbox back
}

// sandboxes are the database sandboxes that may be open at once: the memory
// given to databases over one sandbox's fixed ceiling.
var sandboxes = make(chan struct{}, max(limits.DatabaseMemory.N/limits.SandboxMemory.N, 1))

// sandbox waits briefly for a free sandbox; all busy: "busy, try again".
func sandbox(ctx context.Context) (func(), error) {
	wait := time.NewTimer(2 * time.Second)
	defer wait.Stop()
	select {
	case sandboxes <- struct{}{}:
		return func() { <-sandboxes }, nil
	case <-wait.C:
	case <-ctx.Done():
	}
	ref := web.Refuse(http.StatusServiceUnavailable, "limit_"+limits.DatabaseMemory.Name, limits.DatabaseMemory.Fix)
	ref.RetryAfter = 5
	return nil, ref
}

var nsName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// ValidName reports whether name may name a namespace.
func ValidName(name string) bool { return nsName.MatchString(name) }

// BuiltIn makes the tables every namespace file starts with: named values
// and file records.
// visitor_id is who added the row (a person's opaque id), the column the
// rules engine and carried rules name, as in the owner's own tables.
const BuiltIn = `
CREATE TABLE IF NOT EXISTS _values (key TEXT PRIMARY KEY, value TEXT NOT NULL, visitor_id TEXT, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS _files (name TEXT PRIMARY KEY, size INTEGER NOT NULL, type TEXT NOT NULL DEFAULT '', visitor_id TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);`

func (d *Data) path(siteID, name string) string {
	return filepath.Join(d.Dir, "sites", siteID, "data", name+".sqlite")
}

// Create makes a namespace on a site, with its empty file.
// rules, when given, are a new namespace's first rules (an existing one keeps its own).
func (d *Data) Create(ctx context.Context, site *sites.Site, name string, rules ...json.RawMessage) error {
	if !nsName.MatchString(name) {
		return web.Refuse(http.StatusBadRequest, "bad_namespace", "Name the namespace with lower-case letters, digits, _ or -.")
	}
	if err := os.MkdirAll(filepath.Dir(d.path(site.ID, name)), 0o755); err != nil {
		return err
	}
	conn, err := driver.Open("file:" + d.path(site.ID, name))
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(sqlite3.WithMaxMemory(ctx, limits.SandboxMemory.N), BuiltIn); err != nil {
		return err
	}
	first := json.RawMessage(`{}`)
	if len(rules) > 0 {
		first = rules[0]
	}
	_, err = d.DB.ExecContext(ctx, `INSERT INTO namespaces (site_id, name, rules) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, site.ID, name, []byte(first))
	return err
}

// Namespace is one namespace of a site and its rules.
type Namespace struct {
	Name      string                     `json:"name"`
	Rules     map[string]json.RawMessage `json:"rules"`
	SpamCheck bool                       `json:"spam_check"`
}

// Namespaces is a site's namespaces, by name.
func (d *Data) Namespaces(ctx context.Context, siteID string) ([]Namespace, error) {
	rows, err := d.DB.QueryContext(ctx, `SELECT name, rules, spam_check FROM namespaces WHERE site_id = $1 ORDER BY name`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Namespace{}
	for rows.Next() {
		var n Namespace
		var raw []byte
		if err := rows.Scan(&n.Name, &raw, &n.SpamCheck); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &n.Rules); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// Sizes is the bytes each namespace of a site uses on disk.
func (d *Data) Sizes(siteID string) (map[string]int64, int64) {
	out, total := map[string]int64{}, int64(0)
	files, _ := filepath.Glob(filepath.Join(d.Dir, "sites", siteID, "data", "*.sqlite"))
	for _, f := range files {
		if info, err := os.Stat(f); err == nil {
			out[strings.TrimSuffix(filepath.Base(f), ".sqlite")] = info.Size()
			total += info.Size()
		}
	}
	return out, total
}

// safePragmas are the pragmas SQL may use (query_only: the driver itself
// uses it); every other pragma,
// ATTACH and DETACH are refused (the sandbox).
var safePragmas = map[string]bool{"table_info": true, "table_xinfo": true, "table_list": true, "index_list": true,
	"index_info": true, "foreign_key_list": true, "page_count": true, "page_size": true, "freelist_count": true, "query_only": true}

// Open opens a site's namespace for this request. The file may grow only to
// the site's data cap (minus its other namespaces), unless the caller is the
// operator.
func (d *Data) Open(r *http.Request, site *sites.Site, name string) (*NS, error) {
	ns := &NS{Site: site, Name: name}
	var rulesJSON []byte
	err := d.DB.QueryRowContext(r.Context(), `SELECT rules, spam_check FROM namespaces WHERE site_id = $1 AND name = $2`,
		site.ID, name).Scan(&rulesJSON, &ns.SpamCheck)
	if err == sql.ErrNoRows {
		return nil, web.Refuse(http.StatusNotFound, "no_namespace", "This site has no saved data named "+name+". The owner creates it first.")
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rulesJSON, &ns.Rules); err != nil {
		return nil, err
	}
	sizes, total := d.Sizes(site.ID)
	maxPages := (limits.DataBytes.N - (total - sizes[name])) / 4096
	if web.CallerOf(r).Operator {
		maxPages = 1 << 30
	}
	ns.db, err = driver.Open("file:"+d.path(site.ID, name), func(c *sqlite3.Conn) error {
		if err := c.Exec("PRAGMA busy_timeout = 2000; PRAGMA page_size = 4096; PRAGMA max_page_count = " + strconv.FormatInt(max(maxPages, 1), 10)); err != nil {
			return err
		}

		return c.SetAuthorizer(func(action sqlite3.AuthorizerActionCode, a, _, _, _ string) sqlite3.AuthorizerReturnCode {
			if action == sqlite3.AUTH_ATTACH || action == sqlite3.AUTH_DETACH || action == sqlite3.AUTH_PRAGMA && !safePragmas[strings.ToLower(a)] {
				return sqlite3.AUTH_DENY
			}
			return sqlite3.AUTH_OK
		})
	})
	if err != nil {
		return nil, err
	}
	ns.db.SetMaxOpenConns(1)
	// The namespace runs in its own sandbox: one SQLite instance whose
	// memory can never pass limits.SandboxMemory; a query that needs more
	// fails there and hurts nothing else.
	if ns.done, err = sandbox(r.Context()); err != nil {
		ns.db.Close()
		return nil, err
	}
	if ns.conn, err = ns.db.Conn(sqlite3.WithMaxMemory(context.WithoutCancel(r.Context()), limits.SandboxMemory.N)); err != nil {
		ns.done()
		ns.db.Close()
		return nil, err
	}
	ns.conn.Raw(func(c any) error {
		ns.raw = c.(interface{ Raw() *sqlite3.Conn }).Raw()
		return nil
	})
	return ns, nil
}

// Close releases the namespace's file and its sandbox. A sandbox that ran
// out of memory is closed under database/sql, which the driver's panic left
// holding its lock.
func (n *NS) Close() (err error) {
	defer n.done()
	defer func() { recover() }() // a spent sandbox may say so again on close
	if n.spent {
		n.raw.Close()
	} else {
		n.conn.Close()
	}
	return n.db.Close()
}

// ReadsOnly reports whether query is one statement that changes nothing
// (SQLite's own verdict, sqlite3_stmt_readonly).
func (n *NS) ReadsOnly(query string) bool {
	if n.spent {
		return false
	}
	stmt, tail, err := n.raw.Prepare(query)
	if err != nil || stmt == nil {
		return false
	}
	defer stmt.Close()
	return strings.TrimSpace(tail) == "" && stmt.ReadOnly()
}

// Exec runs one writing statement under the two guards.
func (n *NS) Exec(ctx context.Context, query string, args ...any) (res sql.Result, err error) {
	if n.spent {
		return nil, errSandboxFull
	}
	defer n.outOfMemory(&err)
	ctx, cancel := context.WithTimeout(ctx, limits.QueryTime.Per)
	defer cancel()
	res, err = n.conn.ExecContext(ctx, query, args...)
	return res, guard(err)
}

// outOfMemory turns a sandbox running out of memory (the driver panics)
// into a refusal; the namespace is closed after the request anyway.
func (n *NS) outOfMemory(err *error) {
	if p := recover(); p != nil {
		if e, ok := p.(error); !ok || !strings.Contains(e.Error(), "out of memory") {
			panic(p) // not the sandbox's ceiling: a real bug
		}
		n.spent = true
		*err = errSandboxFull
	}
}

var errSandboxFull = web.Refuse(http.StatusRequestEntityTooLarge, "limit_"+limits.SandboxMemory.Name, limits.SandboxMemory.Fix)

// Rows is a query's answer: column names and values in order.
type Rows struct {
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
}

// Query runs one reading statement under the two guards and returns its
// rows. The answer is held for the sandbox, so it counts against the same
// ceiling: past limits.SandboxMemory it fails as the sandbox would.
func (n *NS) Query(ctx context.Context, query string, args ...any) (out Rows, err error) {
	if n.spent {
		return out, errSandboxFull
	}
	defer n.outOfMemory(&err)
	ctx, cancel := context.WithTimeout(ctx, limits.QueryTime.Per)
	defer cancel()
	rows, err := n.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return out, guard(err)
	}
	defer rows.Close()
	if out.Columns, err = rows.Columns(); err != nil {
		return out, err
	}
	size := int64(0)
	for rows.Next() {
		vals := make([]any, len(out.Columns))
		ptrs := make([]any, len(vals))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return out, guard(err)
		}
		for i, v := range vals {
			size += 8
			if b, ok := v.([]byte); ok {
				size += int64(len(b))
			} else if s, ok := v.(string); ok {
				size += int64(len(s))
			}
			if size > limits.SandboxMemory.N {
				return Rows{}, errSandboxFull
			}
			if b, ok := v.([]byte); ok {
				vals[i] = string(b)
			}
		}
		out.Rows = append(out.Rows, vals)
	}
	return out, guard(rows.Err())
}

// guard names the guard an error hit, or reports the SQL mistake plainly.
func guard(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(err, sqlite3.INTERRUPT):
		return web.Refuse(http.StatusRequestTimeout, "limit_"+limits.QueryTime.Name, limits.QueryTime.Fix)
	case errors.Is(err, sqlite3.FULL):
		return web.Refuse(http.StatusRequestEntityTooLarge, "limit_"+limits.DataBytes.Name, limits.DataBytes.Fix)
	case errors.Is(err, sqlite3.TOOBIG):
		return errSandboxFull
	case errors.Is(err, sqlite3.CONSTRAINT):
		// A UNIQUE, NOT NULL or CHECK the row breaks: pages tell "already taken" by this 409.
		return web.Refuse(http.StatusConflict, "row_conflict", err.Error())
	case errors.Is(err, sqlite3.ERROR) || errors.Is(err, sqlite3.AUTH) || errors.Is(err, sqlite3.MISMATCH) || errors.Is(err, sqlite3.RANGE):
		return web.Refuse(http.StatusBadRequest, "sql_error", err.Error())
	}
	return err
}

// Plan compiles the namespace's rules for one table ("_values" and "_files"
// included) against its columns. A nil plan means no rules: only the owner.
// Check web.CallerOf(r) with sites.Manage first: the owner passes every rule.
func (n *NS) Plan(ctx context.Context, table string) (*rules.Plan, error) {
	raw, ok := n.Rules[table]
	if !ok {
		return nil, nil
	}
	set, errs := rules.DecodeSet(raw)
	if len(errs) > 0 {
		return nil, ruleErr(errs)
	}
	cols, err := n.Query(ctx, `SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return nil, err
	}
	t := rules.Table{Name: table, RowKey: "rowid"}
	for _, c := range cols.Rows {
		t.Columns = append(t.Columns, rules.Column{Name: c[0].(string)})
	}
	plan, errs := rules.Compile(set, t, RuleSchema(n.SpamCheck), rules.DefaultLimits())
	if len(errs) > 0 {
		return nil, ruleErr(errs)
	}
	return plan, nil
}

func ruleErr(errs []rules.RuleError) error {
	msg := make([]string, len(errs))
	for i, e := range errs {
		msg[i] = e.Error()
	}
	return web.Refuse(http.StatusBadRequest, "bad_rules", strings.Join(msg, "; "))
}

// RuleSchema is what rules may name about the caller: auth.id (the person's
// opaque id, also written as a row's author), auth.signed_in, auth.role
// ("owner", "visitor" or "anon"), auth.ai and auth.teams (kept so existing
// rules still compile), and auth.checked when the namespace has a spam check.
func RuleSchema(spamCheck bool) rules.BindingSchema {
	s := rules.BindingSchema{
		"auth.id":        {Type: rules.TypeText, Nullable: true},
		"auth.signed_in": {Type: rules.TypeBool},
		"auth.role":      {Type: rules.TypeText},
		"auth.ai":        {Type: rules.TypeBool},
		"auth.teams":     {Type: rules.TypeTextList},
	}
	if spamCheck {
		s["auth.checked"] = rules.Binding{Type: rules.TypeBool, AddCheckOnly: true}
	}
	return s
}

// Bindings are the rule values for this request's caller. owner is the
// answer of sites.Manage; checked is whether a spam check passed. A person's
// AI app is that person, so auth.ai is always false.
func Bindings(r *http.Request, owner, checked bool) rules.Values {
	c := web.CallerOf(r)
	id, role := rules.Null(), "anon"
	if c.ID != "" {
		id, role = rules.Text(c.ID), "visitor"
	}
	if owner {
		role = "owner"
	}
	return rules.Values{"auth.id": id, "auth.signed_in": rules.Bool(c.ID != ""), "auth.role": rules.Text(role),
		"auth.ai": rules.Bool(false), "auth.teams": rules.List(), "auth.checked": rules.Bool(checked)}
}

// Turnstile asks Cloudflare whether a spam-check token passed, with the
// platform's one key pair.
func (d *Data) Turnstile(r *http.Request, token string) error {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	form := url.Values{"secret": {d.TurnstileSecret}, "response": {token}, "remoteip": {web.ClientIP(r)}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, d.TurnstileURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := d.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var out struct{ Success bool }
	if json.NewDecoder(res.Body).Decode(&out) != nil || !out.Success {
		return web.Refuse(http.StatusForbidden, "spam_check_failed", "The spam check did not pass. Reload the page and try again.")
	}
	return nil
}

// Write is who made one data change and what it touched, as the route
// knows them: Writer is "owner" (the owner, their team or the operator),
// the signed-in writer's person id, or "visitor" (nobody signed in); Key is
// the row id, value key or file path; Fields the written columns or value
// (nil on a delete or a file).
type Write struct {
	Writer, Key string
	Fields      any
}

// Writer is who this request writes as, in Write's terms.
func (q *Req) Writer() string {
	switch id := web.CallerOf(q.r).ID; {
	case q.Owner:
		return "owner"
	case id != "":
		return id
	}
	return "visitor"
}

// Changed records a data change as an event when the site's owner asked to
// be told about this target (a table, "_values" or "_files") of the namespace
// (kind "data"), and once more when a product watches it (kind "hook", where
// an empty namespace or target means any). Only the product's event carries
// w: writer, key and fields (the fields as JSON text).
func (d *Data) Changed(ctx context.Context, site *sites.Site, ns, target, action string, w Write) error {
	rows, err := d.DB.QueryContext(ctx, `SELECT DISTINCT kind FROM notify_rules WHERE site_id = $1 AND kind IN ('data', 'hook')
		AND (namespace = $2 OR kind = 'hook' AND namespace = '') AND (target = $3 OR kind = 'hook' AND target = '') ORDER BY kind`, site.ID, ns, target)
	if err != nil {
		return err
	}
	var kinds []string // "data": the owner is told; "hook": a product watches
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return err
		}
		kinds = append(kinds, k)
	}
	rows.Close()
	for _, k := range kinds {
		body := map[string]string{"site": site.Name, "namespace": ns, "target": target, "action": action}
		if k == "hook" {
			body["writer"], body["key"] = w.Writer, w.Key
			if w.Fields != nil {
				f, err := json.Marshal(w.Fields)
				if err != nil {
					return err
				}
				body["fields"] = string(f)
			}
		}
		if err := db.Event(ctx, d.DB, k, site.OwnerID, site.ID, body); err != nil {
			return err
		}
	}
	return rows.Err()
}
