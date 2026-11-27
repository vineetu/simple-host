// Package teams is Simple Hack's teams (HK3 SPEC b1 "teams", cards 4 and
// 5): finding a team (looking marks, requests, invites, fill teams) and
// forming and running one. All teammates are equal: any teammate, or an
// organiser, changes a team; after the team's deadline only organisers
// change its membership. The teams themselves are core's.
package teams

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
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

// Mount mounts the package's routes (SPEC b1 teams).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	r.Handle("teams", "GET /v1/hack/events/{slug}/teams", h.list)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams", h.start)
	r.Handle("teams", "PATCH /v1/hack/events/{slug}/teams/{team}", h.update)
	r.Handle("teams", "DELETE /v1/hack/events/{slug}/teams/{team}", h.delete)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/{team}/members", h.place)
	r.Handle("teams", "DELETE /v1/hack/events/{slug}/teams/{team}/members/{user}", h.removeMember)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/{team}/link", h.newLink)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/join", h.join)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/leave", h.leave)
	r.Handle("teams", "GET /v1/hack/team-links/{code}", h.teamLink)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/{team}/requests", h.ask)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/{team}/invites", h.invite)
	r.Handle("teams", "POST /v1/hack/events/{slug}/requests/{id}/accept", h.accept)
	r.Handle("teams", "POST /v1/hack/events/{slug}/requests/{id}/decline", h.decline)
	r.Handle("teams", "DELETE /v1/hack/events/{slug}/requests/{id}", h.withdraw)
	r.Handle("teams", "PUT /v1/hack/events/{slug}/me/looking", h.looking)
	r.Handle("teams", "POST /v1/hack/events/{slug}/teams/fill", h.fill)
}

var (
	errNotTeammate = web.Refuse(http.StatusForbidden, "not_teammate", "Only the team's members, or an organiser, can do this.")
	errFrozen      = web.Refuse(http.StatusConflict, "team_frozen", "The team's deadline has passed, so only an organiser can change it now.")
	errStage       = web.Refuse(http.StatusConflict, "teams_closed", "Teams form while sign-up is open and during Building.")
	errOnTeam      = web.Refuse(http.StatusConflict, "already_in_team", "You are on a team in this event already. Leave it first.")
	errNoTeam      = web.Refuse(http.StatusNotFound, "no_team", "You are on no team in this event. Start one, or join one by its link.")
	errFindingOff  = web.Refuse(http.StatusConflict, "team_finding_off", "The organisers turned team finding off. Join a team by its link, or ask them.")
	errRequestGone = web.Refuse(http.StatusNotFound, "request_not_found", "This request was answered or withdrawn already. Look at the team list again.")
	errLocked      = web.Refuse(http.StatusConflict, "team_locked", "This team is locked. Ask a teammate to unlock it.")
	errFull        = web.Refuse(http.StatusConflict, "team_full", "This team is full. Ask an organiser, or join another team.")
)

// caller is the caller as a participant who is in, or an organiser; a
// change (write) to an ended event is refused.
func (h *handler) caller(r *http.Request, write bool) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, core.Participant, core.Organiser)
	if err == nil && write && x.Event.Ended() {
		err = core.ErrEnded
	}
	return x, err
}

func (h *handler) organiser(r *http.Request) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err == nil && x.Event.Ended() {
		err = core.ErrEnded
	}
	return x, err
}

func (h *handler) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	return core.InTx(ctx, h.a, fn)
}

// forming: the stage in which teams form (Sign-up open and Building).
func forming(ev core.Event) bool { return ev.Stage == core.Open || ev.Stage == core.Building }

// frozen: the team's membership is closed to its teammates (outside the
// forming stages, or past its deadline). Organisers can still fix it.
func frozen(ev core.Event, t core.Team) bool { return !forming(ev) || t.PastDeadline(ev, core.Now()) }

// mayChange: the caller may change the team: an organiser always, a
// teammate until the team freezes.
func mayChange(ctx context.Context, tx *sql.Tx, x core.Access, t core.Team) error {
	if x.Organiser() {
		return nil
	}
	ids, err := core.TeamMembers(ctx, tx, t.ID)
	switch {
	case err != nil:
		return err
	case !slices.Contains(ids, x.PersonID):
		return errNotTeammate
	case frozen(x.Event, t):
		return errFrozen
	}
	return nil
}

// takesPeople: the team can take one more person by a teammate's or the
// person's own yes (JoinTeam checks the same as it joins).
func takesPeople(ctx context.Context, tx *sql.Tx, ev core.Event, t core.Team) error {
	if frozen(ev, t) {
		return errStage
	}
	if t.Locked {
		return errLocked
	}
	r, err := rules(ctx, tx, ev.ID)
	if err != nil {
		return err
	}
	ids, err := core.TeamMembers(ctx, tx, t.ID)
	if err == nil && len(ids) >= r.MaxTeamSize {
		err = errFull
	}
	return err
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

// notifyTeam records news for every member of the team.
func notifyTeam(ctx context.Context, tx *sql.Tx, t core.Team, kind, text string) error {
	ids, err := core.TeamMembers(ctx, tx, t.ID)
	for _, id := range ids {
		if err == nil {
			err = core.Notify(ctx, tx, t.EventID, id, kind, text)
		}
	}
	return err
}
