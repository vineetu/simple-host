package sites

// The delivery job: each active hook's site changes after its cursor
// (db.EventsAfter, kind "hook"), posted signed to its url. A failed send is
// tried again on the next pass, up to maxAttempts times, then recorded as
// failed and passed. Visitors' saves keep arriving after a team's deadline,
// so their webhooks keep firing.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

const (
	maxAttempts = 5
	maxBody     = 16 << 10
	sendTimeout = 5 * time.Second
)

// result is one send's outcome, also the answer of a test send.
type result struct {
	Delivered bool   `json:"delivered"`
	Status    int    `json:"status"`
	Result    string `json:"result"`
}

// deliver runs one pass over every active hook, then drops history older
// than a week.
func deliver(ctx context.Context, a *app.App) {
	h := &handler{a}
	xs, err := hooksWhere(ctx, a.DB, `NOT paused ORDER BY created_at`)
	if err != nil {
		logf("hooks: %v", err)
		return
	}
	for _, x := range xs {
		if ctx.Err() != nil {
			return
		}
		if err := h.deliverHook(ctx, x); err != nil {
			logf("hook %s: %v", x.ID, err)
		}
	}
	if _, err := a.DB.ExecContext(ctx, `DELETE FROM hack_hook_deliveries WHERE created_at < now() - $1 * interval '1 day'`, historyDays); err != nil {
		logf("hook history: %v", err)
	}
}

// deliverHook sends the hook what happened on its site since its cursor.
func (h *handler) deliverHook(ctx context.Context, x hook) error {
	site, err := h.a.Sites.ByID(ctx, x.SiteID)
	if errors.Is(err, web.NotFound) {
		return nil // the site is in the bin: nothing to send
	}
	if err != nil {
		return err
	}
	changes, err := db.EventsAfter(ctx, h.a.DB, x.Cursor, "hook", []string{x.SiteID})
	if err != nil {
		return err
	}
	for _, c := range changes {
		name := eventName(c.Body["target"], c.Body["action"])
		ns := c.Body["namespace"]
		if c.At.Before(x.CreatedAt) || !slices.Contains(x.Events, name) || x.Storage != "" && x.Storage != ns {
			if err := h.advance(ctx, x.ID, c.ID); err != nil {
				return err
			}
			continue
		}
		data := map[string]any{"v": 1, "site": site.Name, "site_url": h.a.Sites.URL(site), "storage": ns, "kind": kindOf(c.Body["target"]),
			"action": c.Body["action"], "key": c.Body["key"], "untrusted": []string{"fields"}}
		if f := c.Body["fields"]; f != "" {
			data["fields"] = json.RawMessage(f)
		}
		id := "evt_" + strconv.FormatInt(c.ID, 10)
		start := time.Now()
		res := result{Result: "site_unavailable"}
		if site.LiveVersion > 0 && !site.Offline && !site.TakenDown {
			res = h.send(ctx, x, id, name, c.At, c.ID, data)
		}
		state, attempts := "delivered", x.Failures+1
		switch {
		case res.Result == "site_unavailable":
			state = "skipped"
		case !res.Delivered && attempts < maxAttempts:
			state = "pending"
		case !res.Delivered:
			state = "failed"
		}
		if err := h.record(ctx, x, id, name, state, res, attempts, time.Since(start)); err != nil {
			return err
		}
		if state == "pending" {
			return nil // tried again on the next pass
		}
		if err := h.advance(ctx, x.ID, c.ID); err != nil {
			return err
		}
		x.Failures = 0
	}
	return nil
}

// eventName is the event a data change is: an upload is file.uploaded, a
// new row or value record.added, any other change record.changed.
func eventName(target, action string) string {
	switch {
	case target == "_files" && action != "delete":
		return "file.uploaded"
	case action == "add" || action == "put" && target != "_files":
		return "record.added"
	}
	return "record.changed"
}

func kindOf(target string) string {
	switch target {
	case "_files":
		return "files"
	case "_values":
		return "kv"
	}
	return "table"
}

func (h *handler) advance(ctx context.Context, id string, cursor int64) error {
	_, err := h.a.DB.ExecContext(ctx, `UPDATE hack_site_hooks SET cursor = $2, failures = 0 WHERE id = $1 AND cursor < $2`, id, cursor)
	return err
}

// record writes the attempt to the history and the hook's last result.
func (h *handler) record(ctx context.Context, x hook, id, name, state string, res result, attempts int, took time.Duration) error {
	return core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM hack_hook_deliveries WHERE hook_id = $1 AND event_id = $2`, x.ID, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO hack_hook_deliveries (hook_id, event_id, name, state, status, result, attempts, duration_ms)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, x.ID, id, name, state, res.Status, res.Result, attempts, took.Milliseconds()); err != nil {
			return err
		}
		if state == "skipped" {
			return nil
		}
		fails := attempts
		if state != "pending" {
			fails = 0
		}
		_, err := tx.ExecContext(ctx, `UPDATE hack_site_hooks SET last_attempt_at = now(), last_result = $2, failures = $3,
			last_success_at = CASE WHEN $4 THEN now() ELSE last_success_at END WHERE id = $1`, x.ID, res.Result, fails, res.Delivered)
		return err
	})
}

// send posts one signed event to the hook through the platform's guarded
// client (public addresses only, no redirects). The headers are Standard
// Webhooks' (and Svix's, which read the same).
func (h *handler) send(ctx context.Context, x hook, id, name string, at time.Time, cursor int64, data map[string]any) result {
	envelope := func() []byte {
		b, _ := json.Marshal(map[string]any{"eventId": id, "name": name, "timestamp": at.UTC().Format(time.RFC3339),
			"cursor": "c_" + strconv.FormatInt(cursor, 10), "data": data})
		return b
	}
	body := envelope()
	if len(body) > maxBody {
		delete(data, "fields")
		data["truncated"] = []string{"fields"}
		body = envelope()
	}
	if !validURL(x.URL) {
		return result{Result: "bad_url"}
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	secret, err := h.a.Sites.Open("hook:"+x.ID, x.Secret)
	if err != nil {
		return result{Result: "secret_unreadable"}
	}
	sig, err := signature(secret, id, ts, body)
	if err != nil {
		return result{Result: "secret_unreadable"}
	}
	if len(x.PrevSecret) > 0 && x.PrevSecretUntil.Valid && core.Now().Before(x.PrevSecretUntil.Time) {
		if prev, err := h.a.Sites.Open("hook:"+x.ID+":prev", x.PrevSecret); err == nil {
			if old, err := signature(prev, id, ts, body); err == nil {
				sig += " " + old
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, x.URL, bytes.NewReader(body))
	if err != nil {
		return result{Result: "connection_refused"}
	}
	agent := strings.ReplaceAll(h.a.Config.Brand.Name, " ", "") + "-Webhooks/1"
	for k, v := range map[string]string{"Content-Type": "application/json", "User-Agent": agent, "webhook-id": id, "webhook-timestamp": ts,
		"webhook-signature": sig, "svix-id": id, "svix-timestamp": ts, "svix-signature": sig} {
		req.Header.Set(k, v)
	}
	res, err := h.a.Guarded.Do(req)
	if err != nil {
		return result{Result: category(err)}
	}
	defer res.Body.Close()
	switch s := res.StatusCode; {
	case s >= 200 && s < 300:
		return result{Delivered: true, Status: s, Result: "ok"}
	case s >= 300 && s < 400:
		return result{Status: s, Result: "redirect"}
	case s >= 400 && s < 500:
		return result{Status: s, Result: "http_4xx"}
	default:
		return result{Status: s, Result: "http_5xx"}
	}
}

// category is the stored result of a send that failed with err.
func category(err error) string {
	var ne net.Error
	switch {
	case strings.Contains(err.Error(), "refused") || strings.Contains(err.Error(), "not public"):
		return "refused_address"
	case strings.Contains(err.Error(), "dns_error"):
		return "dns_error"
	case errors.As(err, &ne) && ne.Timeout():
		return "timeout"
	case strings.Contains(strings.ToLower(err.Error()), "tls") || strings.Contains(err.Error(), "x509"):
		return "tls_error"
	}
	return "connection_refused"
}
