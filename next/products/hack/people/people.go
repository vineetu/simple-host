// Package people is Simple Hack's people (HK3 SPEC b1 "people", card 3 and
// the directory): the one sign-up form behind the join link, the judge link
// and a listed event's public sign-up; the organisers' sign-up settings,
// waiting people and decisions; co-organisers invited by email; and leaving.
//
// Who is in an event is core's (hack_members, the event's platform team);
// this package keeps the sign-up settings and each person's answers.
package people

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

type handler struct{ a *app.App }

// Mount mounts the package's routes (SPEC b1 people).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	r.Handle("people", "GET /v1/hack/join/{code}", h.previewJoin)
	r.Handle("people", "POST /v1/hack/join/{code}", h.acceptJoin)
	r.Handle("people", "GET /v1/hack/judge/{code}", h.previewJudge)
	r.Handle("people", "POST /v1/hack/judge/{code}", h.acceptJudge)
	r.Handle("people", "GET /v1/hack/events/{slug}/apply", h.previewApply)
	r.Handle("people", "POST /v1/hack/events/{slug}/apply", h.apply)
	r.Handle("people", "GET /v1/hack/events/{slug}/registration", h.registration)
	r.Handle("people", "PUT /v1/hack/events/{slug}/registration", h.setRegistration)
	r.Handle("people", "PATCH /v1/hack/events/{slug}/directory", h.setListed)
	r.Handle("people", "GET /v1/hack/directory", h.directory)
	r.Handle("people", "GET /v1/hack/events/{slug}/applications", h.applications)
	r.Handle("people", "POST /v1/hack/events/{slug}/applications/{user}/decision", h.decide)
	r.Handle("people", "GET /v1/hack/events/{slug}/people", h.people)
	r.Handle("people", "DELETE /v1/hack/events/{slug}/people/{user}", h.remove)
	r.Handle("people", "POST /v1/hack/events/{slug}/codes/{kind}", h.newCode)
	r.Handle("people", "GET /v1/hack/events/{slug}/leave", h.leavePreview)
	r.Handle("people", "POST /v1/hack/events/{slug}/leave", h.leave)
	r.Handle("people", "POST /v1/hack/events/{slug}/organisers", h.inviteOrganiser)
	r.Handle("people", "DELETE /v1/hack/events/{slug}/organisers/{user}", h.removeOrganiser)
	r.Handle("people", "POST /v1/hack/invites/{id}/accept", h.acceptOrganiser)
}

// organiser is the caller as the event's organiser; a change (write) to an
// ended event is refused.
func (h *handler) organiser(r *http.Request, write bool) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, core.Organiser)
	if err == nil && write && x.Event.Ended() {
		err = core.ErrEnded
	}
	return x, err
}

// signedIn is the signed-in caller on simple-hack.app (not a site visitor).
func signedIn(r *http.Request) (web.Caller, error) {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return c, core.ErrSignIn
	}
	return c, nil
}

// read decodes the JSON body into v; an empty body leaves v as it is.
func read(r *http.Request, v any) error {
	if r.Body == nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || strings.TrimSpace(string(b)) == "" {
		return nil
	}
	if json.Unmarshal(b, v) != nil {
		return core.ErrBadJSON
	}
	return nil
}

// refusal is a rule's validation error as a plain sentence.
func refusal(e *hackevents.ValidationError) error {
	m := []rune(strings.TrimSuffix(strings.ReplaceAll(e.Message, "_", " "), "."))
	if len(m) > 0 {
		m[0] = unicode.ToUpper(m[0])
	}
	return web.Refuse(http.StatusBadRequest, e.Code, string(m)+".")
}

func (h *handler) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	return core.InTx(ctx, h.a, fn)
}

// brief is an event as the sign-up screens and lists show it.
func (h *handler) brief(ev core.Event) map[string]any {
	return map[string]any{"slug": ev.Slug, "name": ev.Name, "stage": ev.Stage, "time_zone": ev.TimeZone,
		"starts_at": stamp(ev.StartsAt), "ends_at": stamp(ev.EndsAt), "url": core.EventURL(h.a, ev.Slug)}
}

func stamp(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// person is someone as the organisers' lists show them.
type person struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

func (h *handler) person(ctx context.Context, id string) (person, error) {
	p, err := h.a.People.Get(ctx, id)
	return person{UserID: id, Email: p.Email, Name: p.DisplayName}, err
}

// notifyOrganisers records news for every organiser of the event.
func notifyOrganisers(ctx context.Context, tx *sql.Tx, ev core.Event, kind, text string) error {
	ids, err := core.Organisers(ctx, tx, ev.ID)
	for _, id := range ids {
		if err == nil {
			err = core.Notify(ctx, tx, ev.ID, id, kind, text)
		}
	}
	return err
}
