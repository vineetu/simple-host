package sites

// Webhooks on a team's or the event's own site (decision 4): a signed
// message to an https address when a visitor saves something or uploads a
// file. One route set serves both kinds of site:
// /v1/sites/{site}/notifications?event=<event>. Core's Resolve decides who
// may read and change them, as for the site itself: teammates manage their
// team site's until its deadline, organisers the event site's until the
// event ends, and organisers read team sites'. After a team's deadline its
// webhooks keep delivering; they only stop changing. Signing is Standard
// Webhooks v1.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"

	"simplehost/core/db"
	"simplehost/core/web"
	data "simplehost/data/core"
	"simplehost/ops/notify"
	"simplehost/products/hack/core"
	sitescore "simplehost/sites/core"
)

const (
	hooksPerSite = 10
	historyDays  = 7
)

// eventNames are the events a hook may ask for.
var eventNames = []string{"record.added", "record.changed", "file.uploaded"}

var (
	errHookNotFound = web.Refuse(http.StatusNotFound, "notification_not_found", "Check the notification's id in the site's list of notifications.")
	errNotPublished = web.Refuse(http.StatusConflict, "site_not_published", "Publish the site first, then add a notification.")
	errNoEvent      = web.Refuse(http.StatusBadRequest, "event_needed", "Name the event with ?event=<event>.")
	errEvents       = web.Refuse(http.StatusBadRequest, "bad_events", "Ask for one or more of record.added, record.changed and file.uploaded.")
	errHookURL      = web.Refuse(http.StatusBadRequest, "bad_url", "Use an https address without a user name or #.")
	errSecret       = web.Refuse(http.StatusBadRequest, "bad_secret", "Leave the secret out, or send whsec_ followed by 24 to 64 bytes in base64.")
	errStorage      = web.Refuse(http.StatusNotFound, "storage_not_found", "Name a saved-data namespace the site has, or leave it out for all of them.")
	errTooMany      = web.Refuse(http.StatusConflict, "too_many_notifications", "A site has at most 10 notifications. Remove one first.")
	errNoKey        = web.Refuse(http.StatusServiceUnavailable, "notifications_unavailable", "Notifications are not set up on this server yet. Try again later.")
)

// subject is what a webhook request names: the site, and the hook when the
// path names one.
type subject struct {
	site *sitescore.Site
	hook hook
}

// hooks resolves a webhook request's site (and hook) for fn, through
// Resolve: reads for the site's team (or organisers), changes for those
// who may change the site now.
func (h *handler) hooks(fn func(w http.ResponseWriter, r *http.Request, s subject) error) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		event := r.URL.Query().Get("event")
		if event == "" {
			return errNoEvent
		}
		site, err := h.a.Sites.Resolve(r, r.PathValue("site"), event)
		if errors.Is(err, web.NotFound) && r.Method == http.MethodGet && r.PathValue("id") == "" {
			web.JSON(w, http.StatusOK, map[string]any{"notifications": []any{}, "limits": h.limits(nil)})
			return nil
		}
		if err != nil {
			return err
		}
		if site.ID == "" {
			return errNotPublished
		}
		s := subject{site: site}
		if id := r.PathValue("id"); id != "" {
			if s.hook, err = hookOf(r.Context(), h.a.DB, id); err != nil || s.hook.SiteID != site.ID {
				return errHookNotFound
			}
		}
		return fn(w, r, s)
	}
}

// ready: hook secrets can be sealed (the server has its passcode key).
func (h *handler) ready() bool {
	_, err := h.a.Sites.Seal("hook:check", "x")
	return err == nil
}

// limits is what the screen shows about notifications on this site; site
// nil is a site not made yet.
func (h *handler) limits(site *sitescore.Site) map[string]any {
	can := site != nil && site.Managed && (site.PublishClosed.IsZero() || core.Now().Before(site.PublishClosed))
	return map[string]any{"enabled": h.ready(), "per_site": hooksPerSite, "history_days": historyDays, "can_manage": can, "can_create": can}
}

// hook is one hack_site_hooks row.
type hook struct {
	ID, SiteID, URL, Storage, Label string
	Events                          []string
	Secret, PrevSecret              []byte
	PrevSecretUntil                 sql.NullTime
	Paused                          bool
	Cursor                          int64
	Failures                        int
	CreatedAt                       time.Time
	LastAttemptAt, LastSuccessAt    sql.NullTime
	LastResult                      string
}

const hookColumns = `id, site_id, url, storage, label, events, secret, prev_secret, prev_secret_until, paused, cursor, failures,
	created_at, last_attempt_at, last_success_at, last_result FROM hack_site_hooks`

func scanHook(row interface{ Scan(...any) error }) (hook, error) {
	var x hook
	err := row.Scan(&x.ID, &x.SiteID, &x.URL, &x.Storage, &x.Label, pq.Array(&x.Events), &x.Secret, &x.PrevSecret, &x.PrevSecretUntil,
		&x.Paused, &x.Cursor, &x.Failures, &x.CreatedAt, &x.LastAttemptAt, &x.LastSuccessAt, &x.LastResult)
	return x, err
}

func hookOf(ctx context.Context, q db.Q, id string) (hook, error) {
	return scanHook(q.QueryRowContext(ctx, `SELECT `+hookColumns+` WHERE id = $1`, id))
}

func hooksWhere(ctx context.Context, q db.Q, where string, args ...any) ([]hook, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+hookColumns+` WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []hook
	for rows.Next() {
		x, err := scanHook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// view is a hook as the screen shows it. The secret is never shown again.
func view(x hook, siteName string) map[string]any {
	at := func(t sql.NullTime) any {
		if !t.Valid {
			return nil
		}
		return t.Time.UTC()
	}
	state := "active"
	if x.Paused {
		state = "paused"
	}
	return map[string]any{"id": x.ID, "site": siteName, "url": x.URL, "events": x.Events, "storage": x.Storage, "label": x.Label,
		"source": "owner", "state": state, "created_at": x.CreatedAt.UTC(), "last_attempt_at": at(x.LastAttemptAt),
		"last_success_at": at(x.LastSuccessAt), "last_result": x.LastResult}
}

func (h *handler) listHooks(w http.ResponseWriter, r *http.Request, s subject) error {
	xs, err := hooksWhere(r.Context(), h.a.DB, `site_id = $1 ORDER BY created_at DESC, id`, s.site.ID)
	if err != nil {
		return err
	}
	out := []map[string]any{}
	for _, x := range xs {
		out = append(out, view(x, s.site.Name))
	}
	web.JSON(w, http.StatusOK, map[string]any{"notifications": out, "limits": h.limits(s.site)})
	return nil
}

func (h *handler) createHook(w http.ResponseWriter, r *http.Request, s subject) error {
	if !h.ready() {
		return errNoKey
	}
	var in struct {
		URL     string   `json:"url"`
		Events  []string `json:"events"`
		Storage string   `json:"storage"`
		Secret  string   `json:"secret"`
		Label   string   `json:"label"`
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	in.Storage = strings.TrimSpace(in.Storage)
	switch {
	case !validEvents(in.Events):
		return errEvents
	case !validURL(in.URL):
		return errHookURL
	}
	if in.Storage != "" {
		nss, err := h.a.Data.Namespaces(ctx, s.site.ID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(nss, func(n data.Namespace) bool { return n.Name == in.Storage }) {
			return errStorage
		}
	}
	if in.Secret == "" {
		in.Secret = newSecret()
	} else if _, err := secretKey(in.Secret); err != nil {
		return errSecret
	}
	id := "hook_" + randomHex(12)
	sealed, err := h.a.Sites.Seal("hook:"+id, in.Secret)
	if err != nil {
		return err
	}
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM hack_site_hooks WHERE site_id = $1`, s.site.ID).Scan(&n); err != nil {
			return err
		}
		if n >= hooksPerSite {
			return errTooMany
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO hack_site_hooks (id, site_id, url, events, storage, label, secret, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id, s.site.ID, in.URL, pq.Array(in.Events), in.Storage, strings.TrimSpace(in.Label), sealed, web.CallerOf(r).ID); err != nil {
			return err
		}
		return watch(ctx, tx, s.site.ID)
	})
	if err != nil {
		return err
	}
	x, err := hookOf(ctx, h.a.DB, id)
	if err == nil {
		web.JSON(w, http.StatusCreated, map[string]any{"notification": view(x, s.site.Name), "secret": in.Secret})
	}
	return err
}

// watch asks the platform to record the site's data changes its active
// hooks listen to (kind "hook"): every namespace when one hook names none.
func watch(ctx context.Context, q db.Q, siteID string) error {
	xs, err := hooksWhere(ctx, q, `site_id = $1 AND NOT paused`, siteID)
	if err != nil {
		return err
	}
	var rules []notify.Rule
	for _, x := range xs {
		if x.Storage == "" {
			rules = []notify.Rule{{Kind: "hook"}}
			break
		}
		if !slices.ContainsFunc(rules, func(r notify.Rule) bool { return r.Namespace == x.Storage }) {
			rules = append(rules, notify.Rule{Kind: "hook", Namespace: x.Storage})
		}
	}
	return notify.Watch(ctx, q, siteID, rules)
}

// pauseHook is PATCH {paused}: stop sending, or start again.
func (h *handler) pauseHook(w http.ResponseWriter, r *http.Request, s subject) error {
	var in struct {
		Paused *bool `json:"paused"`
	}
	if err := web.Read(r, &in); err != nil || in.Paused == nil {
		return web.Refuse(http.StatusBadRequest, "bad_change", `Send {"paused": true} or {"paused": false}.`)
	}
	ctx := r.Context()
	err := core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE hack_site_hooks SET paused = $2, failures = 0 WHERE id = $1`, s.hook.ID, *in.Paused); err != nil {
			return err
		}
		return watch(ctx, tx, s.site.ID)
	})
	if err != nil {
		return err
	}
	x, err := hookOf(ctx, h.a.DB, s.hook.ID)
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"notification": view(x, s.site.Name)})
	}
	return err
}

func (h *handler) deleteHook(w http.ResponseWriter, r *http.Request, s subject) error {
	ctx := r.Context()
	err := core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM hack_site_hooks WHERE id = $1`, s.hook.ID); err != nil {
			return err
		}
		return watch(ctx, tx, s.site.ID)
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
	}
	return err
}

// rotateHook gives the hook a new signing secret; the old one keeps
// signing beside it for a day, so the receiver can switch.
func (h *handler) rotateHook(w http.ResponseWriter, r *http.Request, s subject) error {
	secret := newSecret()
	sealed, err := h.a.Sites.Seal("hook:"+s.hook.ID, secret)
	if err != nil {
		return errNoKey
	}
	old, err := h.a.Sites.Open("hook:"+s.hook.ID, s.hook.Secret)
	if err != nil {
		return err
	}
	prev, err := h.a.Sites.Seal("hook:"+s.hook.ID+":prev", old)
	if err != nil {
		return err
	}
	until := core.Now().Add(24 * time.Hour).UTC()
	if _, err := h.a.DB.ExecContext(r.Context(), `UPDATE hack_site_hooks SET secret = $2, prev_secret = $3, prev_secret_until = $4 WHERE id = $1`,
		s.hook.ID, sealed, prev, until); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"secret": secret, "previous_valid_until": until})
	return nil
}

func (h *handler) hookDeliveries(w http.ResponseWriter, r *http.Request, s subject) error {
	rows, err := h.a.DB.QueryContext(r.Context(), `SELECT event_id, name, created_at, state, attempts, status, result, duration_ms
		FROM hack_hook_deliveries WHERE hook_id = $1 ORDER BY id DESC LIMIT 200`, s.hook.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, state, result string
		var at time.Time
		var attempts, status, ms int
		if err := rows.Scan(&id, &name, &at, &state, &attempts, &status, &result, &ms); err != nil {
			return err
		}
		d := map[string]any{"event_id": id, "name": name, "created_at": at.UTC(), "state": state, "attempts": attempts,
			"last_http": nil, "result": result, "duration_ms": ms}
		if status > 0 {
			d["last_http"] = status
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"deliveries": out})
	return nil
}

// testHook sends one notification.test event through the real delivery
// path; a refused receiver, or a site not live, is the answer's result.
func (h *handler) testHook(w http.ResponseWriter, r *http.Request, s subject) error {
	res := result{Result: "site_unavailable"}
	if s.site.LiveVersion > 0 && !s.site.Offline && !s.site.TakenDown {
		data := map[string]any{"v": 1, "site": s.site.Name, "site_url": h.a.Sites.URL(s.site), "test": true}
		res = h.send(r.Context(), s.hook, "evt_test_"+randomHex(16), "notification.test", core.Now(), s.hook.Cursor, data)
	}
	web.JSON(w, http.StatusOK, res)
	return nil
}

// validEvents: one or more known events, none twice.
func validEvents(events []string) bool {
	if len(events) < 1 || len(events) > len(eventNames) {
		return false
	}
	seen := map[string]bool{}
	for _, name := range events {
		if !slices.Contains(eventNames, name) || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

// validURL: an https address without credentials or fragment. Where it
// points is checked when it is called: the platform's guarded client
// dials public addresses only.
func validURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Contains(raw, "#") || u.Opaque != "" {
		return false
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	return true
}

// secretKey decodes a "whsec_" signing secret of 24 to 64 bytes.
func secretKey(secret string) ([]byte, error) {
	encoded, ok := strings.CutPrefix(secret, "whsec_")
	key, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil || len(key) < 24 || len(key) > 64 {
		return nil, errors.New("bad secret")
	}
	return key, nil
}

func newSecret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "whsec_" + base64.StdEncoding.EncodeToString(b)
}

// signature is the Standard Webhooks v1 signature of body.
func signature(secret, id, ts string, body []byte) (string, error) {
	key, err := secretKey(secret)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + ts + "."))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
