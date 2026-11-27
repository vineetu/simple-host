// Package events is Simple Hack's events (HK3 SPEC b1 "events", cards 1,
// 18, 22 and 23): the event list, creating an event, its name check, the
// event as every screen reads it (GET E), changing it (PATCH E: its own
// fields and every package's settings), deleting it, its six stages, and
// the operator's take-down. The next step and checklist are worked out from
// the event each time (next.go).
//
// It owns no table: the event is core's, and what other packages keep is
// read through core's facts and settings.
package events

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// Schema is the package's tables (none).
//
//go:embed schema.sql
var Schema string

// E is an event's routes.
const E = "/v1/hack/events/{slug}"

type handler struct{ a *app.App }

// Mount mounts the event routes.
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	r.Handle("events", "GET /v1/hack/events", h.list)
	r.Handle("events", "POST /v1/hack/events", h.create)
	r.Handle("events", "GET /v1/hack/names/{slug}", h.name)
	r.Handle("events", "GET "+E, h.get)
	r.Handle("events", "PATCH "+E, h.patch)
	r.Handle("events", "DELETE "+E, h.delete)
	r.Handle("events", "POST "+E+"/stage", h.stage)
	r.Handle("events", "PUT "+E+"/takedown", h.takedown)
}

func readJSON(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return core.ErrBadJSON
	}
	if strings.TrimSpace(string(b)) == "" {
		return nil
	}
	if json.Unmarshal(b, v) != nil {
		return core.ErrBadJSON
	}
	return nil
}

func signedIn(r *http.Request) (web.Caller, error) {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return c, core.ErrSignIn
	}
	return c, nil
}

// caller is the caller in the event. A draft is the organisers' only.
func (h *handler) caller(r *http.Request, write bool, roles ...string) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, roles...)
	if err == nil && x.Event.Stage == core.Draft && !x.Organiser() {
		err = core.ErrEventNotFound
	}
	return x, err
}

func stamp(t sql.NullTime) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC().Format(time.RFC3339)
}

// POST /v1/hack/events: a draft event, the caller its first organiser. A
// taken name is refused with a free one to use. The create form's other
// fields (organiser, organisation, purpose) are not kept: no card asks.
func (h *handler) create(w http.ResponseWriter, r *http.Request) error {
	c, err := signedIn(r)
	if err != nil {
		return err
	}
	var in struct {
		Slug     string `json:"slug"`
		Title    string `json:"title"`
		TimeZone string `json:"time_zone"`
		StartsAt string `json:"starts_at"`
		EndsAt   string `json:"ends_at"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.TimeZone == "" {
		in.TimeZone = "UTC"
	}
	loc, err := time.LoadLocation(in.TimeZone)
	if err != nil {
		return errZone
	}
	n := core.NewEvent{Slug: in.Slug, Name: in.Title, TimeZone: in.TimeZone, CreatorID: c.ID, Operator: c.Operator}
	if n.StartsAt, err = optTime(in.StartsAt, loc); err != nil {
		return err
	}
	if n.EndsAt, err = optTime(in.EndsAt, loc); err != nil {
		return err
	}
	if n.StartsAt.Valid && n.EndsAt.Valid && n.EndsAt.Time.Before(n.StartsAt.Time) {
		return web.Refuse(http.StatusBadRequest, "bad_dates", "Make the event end after it starts.")
	}
	ctx := r.Context()
	var ev core.Event
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		var err error
		ev, err = core.CreateEvent(ctx, h.a, tx, n)
		return err
	})
	var ref *web.Refusal
	if errors.As(err, &ref) && ref.Code == "name_taken" {
		return web.Refuse(http.StatusConflict, "name_taken", "That name is taken. Try "+h.suggest(ctx, in.Slug)+".")
	}
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, map[string]any{"slug": ev.Slug, "url": core.EventURL(h.a, ev.Slug), "stage": ev.Stage,
		"event": map[string]any{"slug": ev.Slug, "title": ev.Name, "stage": ev.Stage}})
	return nil
}

// suggest is a free name like slug: slug-2, slug-3 and on.
func (h *handler) suggest(ctx context.Context, slug string) string {
	slug = strings.ToLower(strings.TrimSpace(slug))
	for i := 2; i < 100; i++ {
		n := "-" + strconv.Itoa(i)
		s := slug + n
		if len(s) > core.MaxSlug {
			s = strings.TrimRight(slug[:core.MaxSlug-len(n)], "-") + n
		}
		if core.NameFree(ctx, h.a.DB, s) == nil {
			return s
		}
	}
	return "another name"
}

// GET /v1/hack/names/{slug}: whether the name is free (CreateEvent's check).
func (h *handler) name(w http.ResponseWriter, r *http.Request) error {
	if _, err := signedIn(r); err != nil {
		return err
	}
	ctx, slug := r.Context(), strings.ToLower(strings.TrimSpace(r.PathValue("slug")))
	err := core.NameFree(ctx, h.a.DB, slug)
	var ref *web.Refusal
	switch {
	case err == nil:
		web.JSON(w, http.StatusOK, map[string]any{"available": true})
	case errors.As(err, &ref):
		out := map[string]any{"available": false, "code": ref.Code, "error": ref.Fix}
		if ref.Code == "name_taken" {
			out["suggestion"] = h.suggest(ctx, slug)
		}
		web.JSON(w, http.StatusOK, out)
	default:
		return err
	}
	return nil
}

var errZone = web.Refuse(http.StatusBadRequest, "bad_time_zone", "Use a time zone such as Europe/London or Asia/Jakarta.")

var errTime = web.Refuse(http.StatusBadRequest, "bad_time", "Give times as 2026-11-20T09:00 in the event's time zone, or as RFC 3339.")

// optTime reads an optional time: "" is none; YYYY-MM-DD, a wall-clock
// YYYY-MM-DDTHH:MM[:SS] in loc, or RFC 3339.
func optTime(s string, loc *time.Location) (sql.NullTime, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullTime{}, nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02T15:04", "2006-01-02T15:04:05"} {
		if len(s) == len(layout) {
			if t, err := time.ParseInLocation(layout, s, loc); err == nil && t.In(loc).Format(layout) == s {
				return sql.NullTime{Time: t, Valid: true}, nil
			}
		}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return sql.NullTime{}, errTime
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

// GET E: the event as the caller sees it (view.go).
func (h *handler) get(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, false)
	if err != nil {
		return err
	}
	out, err := h.view(r.Context(), x)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// DELETE E: the event, its teams, entries and sites, for good. Its name
// stays retired.
func (h *handler) delete(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true, core.Organiser)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		return core.DeleteEvent(ctx, h.a, tx, ev)
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"deleted": true, "slug": x.Event.Slug})
	}
	return err
}

// POST E/stage {stage}: one stage forward, or back one until Ended.
// Starting Judging closes every team, extra time included (core).
func (h *handler) stage(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true, core.Organiser)
	if err != nil {
		return err
	}
	var in struct {
		Stage string `json:"stage"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.MoveStage(ctx, h.a, tx, x.Event.ID, in.Stage)
		x.Event = ev
		return err
	})
	if err != nil {
		return err
	}
	out, err := h.view(ctx, x)
	if err == nil {
		out["stage"] = x.Event.Stage
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// PUT E/takedown {on, reason}: the operator takes the whole event down
// (its page, links and team sites) or restores it as it was.
func (h *handler) takedown(w http.ResponseWriter, r *http.Request) error {
	c, err := signedIn(r)
	if err != nil {
		return err
	}
	if !c.Operator {
		return web.Refuse(http.StatusForbidden, "operator_only", "Only the operator takes events down. Report the page if you think it breaks the rules.")
	}
	var in struct {
		On     *bool  `json:"on"`
		Reason string `json:"reason"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.On == nil {
		return web.Refuse(http.StatusBadRequest, "bad_takedown", "Send on: true to take the event down, or on: false to restore it.")
	}
	ctx := r.Context()
	ev, err := core.EventBySlug(ctx, h.a.DB, r.PathValue("slug"))
	if err != nil {
		return err
	}
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		locked, err := core.LockEvent(ctx, tx, ev.ID)
		if err == nil {
			ev, err = core.TakeDownEvent(ctx, h.a, tx, locked, *in.On, in.Reason)
		}
		return err
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"slug": ev.Slug, "taken_down": ev.TakenDown(), "reason": ev.TakenDownReason})
	}
	return err
}
