package sites

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	maxBody     = 16 << 10
	sendTimeout = 5 * time.Second
)

func deliver(ctx context.Context, a *app.App) {
	h := &handler{a}
	xs, err := hooksWhere(ctx, a.DB, `ORDER BY created_at`)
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
	oldest := core.Now().Add(-24 * time.Hour)
	for _, c := range changes {
		name := eventName(c.Body["target"], c.Body["action"])
		ns := c.Body["namespace"]
		if c.At.Before(oldest) || c.At.Before(x.CreatedAt) || !slices.Contains(x.Events, name) || x.Storage != "" && x.Storage != ns {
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
		if site.LiveVersion > 0 && !site.Offline && !site.TakenDown {
			if err := h.send(ctx, x, id, name, c.At, c.ID, data); err != nil {
				return err // leave the cursor here for the next sweep
			}
		}
		if err := h.advance(ctx, x.ID, c.ID); err != nil {
			return err
		}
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
	_, err := h.a.DB.ExecContext(ctx, `UPDATE hack_site_hooks SET cursor = $2 WHERE id = $1 AND cursor < $2`, id, cursor)
	return err
}

// send posts one signed event to the hook through the platform's guarded
// client (public addresses only, no redirects). The headers are Standard
// Webhooks' (and Svix's, which read the same).
func (h *handler) send(ctx context.Context, x hook, id, name string, at time.Time, cursor int64, data map[string]any) error {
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
		return errHookURL
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	secret, err := h.a.Sites.Open("hook:"+x.ID, x.Secret)
	if err != nil {
		return errors.New("cannot read signing secret")
	}
	sig, err := signature(secret, id, ts, body)
	if err != nil {
		return errors.New("cannot read signing secret")
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, x.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	agent := strings.ReplaceAll(h.a.Config.Brand.Name, " ", "") + "-Webhooks/1"
	for k, v := range map[string]string{"Content-Type": "application/json", "User-Agent": agent, "webhook-id": id, "webhook-timestamp": ts,
		"webhook-signature": sig, "svix-id": id, "svix-timestamp": ts, "svix-signature": sig} {
		req.Header.Set(k, v)
	}
	res, err := h.a.Guarded.Do(req)
	if err != nil {
		return errors.New("receiver unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("receiver answered HTTP %d", res.StatusCode)
	}
	return nil
}
