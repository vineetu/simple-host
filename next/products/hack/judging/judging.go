// Package judging is Simple Hack's judging (HK3 SPEC b1 judging, cards 9
// and 10): the rubric and the scores, how judges combine, and who judges
// what. Two modes: every judge sees every team, or Assigned, where Assign
// plans a grid (a track's panel is the pool for its teams) and the
// organiser edits it by hand. Scoring is open in Judging only; Results
// locks judging. A judge who leaves keeps their scores counting until an
// organiser deletes them (R5). Which teams are judgeable is entries' fact.
package judging

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

type handler struct{ a *app.App }

// Mount mounts the package's routes (SPEC b1 judging).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	r.Handle("judging", "GET /v1/hack/events/{slug}/rubric", h.rubric)
	r.Handle("judging", "PUT /v1/hack/events/{slug}/rubric", h.setRubric)
	r.Handle("judging", "GET /v1/hack/events/{slug}/judging/settings", h.settings)
	r.Handle("judging", "PATCH /v1/hack/events/{slug}/judging/settings", h.setSettings)
	r.Handle("judging", "GET /v1/hack/events/{slug}/judging/panels", h.panels)
	r.Handle("judging", "PUT /v1/hack/events/{slug}/judging/panels", h.setPanels)
	r.Handle("judging", "GET /v1/hack/events/{slug}/judging/dashboard", h.dashboard)
	r.Handle("judging", "GET /v1/hack/events/{slug}/assignments", h.assignments)
	r.Handle("judging", "PUT /v1/hack/events/{slug}/assignments", h.setAssignments)
	r.Handle("judging", "POST /v1/hack/events/{slug}/assignments/generate", h.generate)
	r.Handle("judging", "GET /v1/hack/events/{slug}/conflicts", h.conflicts)
	r.Handle("judging", "POST /v1/hack/events/{slug}/conflicts", h.declare)
	r.Handle("judging", "DELETE /v1/hack/events/{slug}/conflicts/{team}", h.undeclare)
	r.Handle("judging", "DELETE /v1/hack/events/{slug}/judging/former-judges/{user}", h.deleteFormer)
	r.Handle("judging", "GET /v1/hack/events/{slug}/judge/queue", h.queue)
	r.Handle("judging", "GET /v1/hack/events/{slug}/judge/scores/{team}", h.myScore)
	r.Handle("judging", "PUT /v1/hack/events/{slug}/judge/scores/{team}", h.score)
}

var (
	errLocked     = web.Refuse(http.StatusConflict, "judging_locked", "Results have started, so judging is locked. Move the event back to Judging to change it.")
	errNotOpen    = web.Refuse(http.StatusConflict, "scoring_closed", "Scoring is open during Judging only.")
	errNotJudge   = web.Refuse(http.StatusForbidden, "not_a_judge", "Only the event's judges do this. An organiser who judges ticks \"I judge\" in the judging settings first.")
	errNotOnList  = web.Refuse(http.StatusForbidden, "team_not_on_your_list", "This team is not on your judging list now. Open your list to see the teams you score.")
	errConflicted = web.Refuse(http.StatusConflict, "conflicted", "You have a conflict with this team, so you cannot judge it.")
	errAssignOff  = web.Refuse(http.StatusConflict, "assigned_mode_off", "Set judging to Assigned first, then assign judges.")
	errNotFormer  = web.Refuse(http.StatusNotFound, "not_a_former_judge", "This person still judges the event, or has no scores in it.")
	errTheirs     = web.Refuse(http.StatusForbidden, "organiser_conflict", "An organiser set this conflict. Ask an organiser to remove it.")
)

// stopping is the refusal to ask first: a change that stops n scores
// counting.
func stopping(n int) error {
	return web.Refuse(http.StatusConflict, "scores_would_stop_counting",
		plural(n, "score")+" would stop counting with this change. Send it again with confirm to go ahead.")
}

func plural(n int, word string) string {
	s := strconv.Itoa(n) + " " + word
	if n != 1 {
		s += "s"
	}
	return s
}

// organiser is the caller as an organiser of the event; write refuses an
// ended event, and setup (rubric, settings, grid, panels, conflicts) is
// locked from Results on.
func (h *handler) organiser(r *http.Request, write, setup bool) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, core.Organiser)
	return x, h.gate(x, err, write, setup)
}

func (h *handler) gate(x core.Access, err error, write, setup bool) error {
	switch {
	case err != nil:
		return err
	case write && x.Event.Ended():
		return core.ErrEnded
	case setup && (x.Event.Stage == core.Results || x.Event.Ended()):
		return errLocked
	}
	return nil
}

// judging is the caller as a judge or an organiser of the event, with the
// event's judging read in q. In a transaction (write), the event is held
// first, so a stage move waits.
func (h *handler) judging(r *http.Request, q db.Q, write, setup bool) (core.Access, *world, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, core.Judge, core.Organiser)
	if err = h.gate(x, err, write, setup); err != nil {
		return x, nil, err
	}
	if tx, ok := q.(*sql.Tx); ok {
		if x.Event, err = core.LockEvent(r.Context(), tx, x.Event.ID); err != nil {
			return x, nil, err
		}
	}
	w, err := load(r.Context(), h.a, q, x.Event)
	return x, w, err
}

// judge is the caller as someone who judges the event now (a judge who is
// in, or an organiser who ticked "I judge"), with the event's judging.
func (h *handler) judge(r *http.Request, q db.Q, write bool) (core.Access, *world, error) {
	x, w, err := h.judging(r, q, write, false)
	if err == nil && !w.isJudge[x.PersonID] {
		err = errNotJudge
	}
	return x, w, err
}

func (h *handler) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	return core.InTx(ctx, h.a, fn)
}

// teamIn is the event's team ref names: its id (as the web app sends) or
// its name in its address (as AI apps do).
func teamIn(w *world, ref string) (core.Team, error) {
	for _, t := range w.teams {
		if t.ID == ref || t.Slug == strings.ToLower(ref) {
			return t, nil
		}
	}
	return core.Team{}, core.ErrTeamNotFound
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

func bad(code, fix string) error { return web.Refuse(http.StatusBadRequest, code, fix) }
