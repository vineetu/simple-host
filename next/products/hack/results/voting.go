package results

// People's choice (card 12): its own award beside the judges' ranking.
// Voting is open during Judging, for anyone signed in, one vote each and
// never for one's own team; the count stays hidden until results are
// published. The stage is the window: no times, no voter groups.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

var (
	errVotingOff  = web.Refuse(http.StatusConflict, "voting_off", "People's choice is off for this event.")
	errVoteClosed = web.Refuse(http.StatusConflict, "voting_closed", "Voting is open during Judging only.")
	errOwnTeam    = web.Refuse(http.StatusForbidden, "own_team_vote", "Vote for another team. Nobody votes for their own.")
	errNotOnVote  = web.Refuse(http.StatusNotFound, "team_not_on_ballot", "Choose one of the teams on the ballot.")
	errVoteBody   = web.Refuse(http.StatusBadRequest, "bad_vote", `Send {"team": "<the team's name in its address>"}.`)
	errSwitch     = web.Refuse(http.StatusBadRequest, "bad_voting", `Send {"enabled": true} or {"enabled": false}.`)
)

// status is where people's choice stands: disabled, upcoming (before
// Judging), open (Judging) or closed (Results on).
func status(ev core.Event, on bool) string {
	switch {
	case !on:
		return "disabled"
	case ev.Stage == core.Judging:
		return "open"
	case ev.Stage == core.Results || ev.Stage == core.Ended:
		return "closed"
	}
	return "upcoming"
}

// ballotTeams is the teams one may vote for: the teams judged (past their
// deadline, not excluded).
func ballotTeams(ctx context.Context, a *app.App, q db.Q, ev core.Event) ([]core.Team, error) {
	ids, err := core.Judgeable.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	teams, err := core.Teams(ctx, q, ev.ID)
	out := []core.Team{}
	for _, t := range teams {
		if slices.Contains(ids, t.ID) {
			out = append(out, t)
		}
	}
	return out, err
}

// publicEvent is the event a public route names; a taken-down one is gone.
func (h *handler) publicEvent(r *http.Request) (core.Event, error) {
	ev, err := core.EventBySlug(r.Context(), h.a.DB, r.PathValue("slug"))
	if err == nil && ev.TakenDown() {
		err = core.ErrTakenDown
	}
	return ev, err
}

// signedIn is the signed-in person (not a site visitor), or ErrSignIn.
func signedIn(r *http.Request) (string, error) {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return "", core.ErrSignIn
	}
	return c.ID, nil
}

// teamOf is the person's team slug in the event ("" for none).
func teamOf(ctx context.Context, q db.Q, ev core.Event, personID string) (string, error) {
	t, err := core.TeamOf(ctx, q, ev.ID, personID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return "", nil
	}
	return t.Slug, err
}

// GET E/voting: the organiser reads the people's choice switch.
func (h *handler) voting(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return err
	}
	s, err := setupOf(r.Context(), h.a.DB, x.Event.ID)
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"enabled": s.Voting, "status": status(x.Event, s.Voting)})
	}
	return err
}

// PUT E/voting: the organiser turns people's choice on or off. Votes are
// kept when it goes off, and count again when it comes back.
func (h *handler) setVoting(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err != nil {
		return err
	}
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if web.Read(r, &in) != nil || in.Enabled == nil {
		return errSwitch
	}
	ctx := r.Context()
	var ev core.Event
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if ev, err = core.LockEvent(ctx, tx, x.Event.ID); err != nil {
			return err
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		return setVoting(ctx, tx, ev.ID, *in.Enabled)
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"enabled": *in.Enabled, "status": status(ev, *in.Enabled)})
	}
	return err
}

// GET E/vote: the ballot, public: the teams' names and site links only
// (DESIGN-GATE 4.7), open or closed, and once results are published the
// count. A signed-in person also gets their vote and their own team.
func (h *handler) ballot(w http.ResponseWriter, r *http.Request) error {
	ev, err := h.publicEvent(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	s, err := setupOf(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	st := status(ev, s.Voting)
	out := map[string]any{"title": ev.Name, "status": st, "time_zone": ev.TimeZone, "options": []any{}}
	if st == "open" || st == "closed" {
		teams, err := ballotTeams(ctx, h.a, h.a.DB, ev)
		if err != nil {
			return err
		}
		var options []map[string]string
		for _, t := range teams {
			site, err := core.TeamSiteState.Get(ctx, h.a, h.a.DB, t.ID)
			if err != nil {
				return err
			}
			url := ""
			if site.Exists && site.LiveVersion > 0 && !site.TakenDown {
				url = site.Address
			}
			options = append(options, map[string]string{"team": t.Slug, "title": t.Name, "team_name": t.Name, "url": url}) // R4: names and site links only (the screen heads each with title)
		}
		out["options"] = nonNil(options)
	}
	if st == "closed" && s.published() && s.Snapshot.PeoplesChoice != nil {
		out["ranking"] = s.Snapshot.PeoplesChoice
	}
	if id, err := signedIn(r); err == nil {
		mine, err := h.myVoteOf(ctx, ev, id)
		if err != nil {
			return err
		}
		out["my_vote"], out["own_team"] = mine["team"], mine["own_team"]
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// myVoteOf is the person's vote (a team's slug, "" for none), whether they
// may vote (anyone signed in), and their own team's slug.
func (h *handler) myVoteOf(ctx context.Context, ev core.Event, personID string) (map[string]any, error) {
	teamID, err := voteOf(ctx, h.a.DB, ev.ID, personID)
	if err != nil {
		return nil, err
	}
	voted := ""
	if teamID != "" {
		t, err := core.TeamByID(ctx, h.a.DB, teamID)
		if err != nil {
			return nil, err
		}
		voted = t.Slug
	}
	own, err := teamOf(ctx, h.a.DB, ev, personID)
	return map[string]any{"team": voted, "eligible": true, "own_team": own}, err
}

// GET E/my-vote: the signed-in person's vote and whether they may vote.
func (h *handler) myVote(w http.ResponseWriter, r *http.Request) error {
	id, err := signedIn(r)
	if err != nil {
		return err
	}
	ev, err := h.publicEvent(r)
	if err != nil {
		return err
	}
	out, err := h.myVoteOf(r.Context(), ev, id)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// PUT E/vote: vote for one team on the ballot, or change the vote.
func (h *handler) vote(w http.ResponseWriter, r *http.Request) error {
	id, err := signedIn(r)
	if err != nil {
		return err
	}
	ev, err := h.publicEvent(r)
	if err != nil {
		return err
	}
	var in struct {
		Team string `json:"team"`
	}
	if web.Read(r, &in) != nil || in.Team == "" {
		return errVoteBody
	}
	ctx := r.Context()
	var changed bool
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		s, err := setupOf(ctx, tx, ev.ID)
		switch {
		case err != nil:
			return err
		case !s.Voting:
			return errVotingOff
		case ev.Stage != core.Judging:
			return errVoteClosed
		}
		t, err := core.TeamBySlug(ctx, tx, ev.ID, in.Team)
		if errors.Is(err, core.ErrTeamNotFound) {
			return errNotOnVote
		}
		if err != nil {
			return err
		}
		ballot, err := ballotTeams(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(ballot, func(b core.Team) bool { return b.ID == t.ID }) {
			return errNotOnVote
		}
		own, err := teamOf(ctx, tx, ev, id)
		if err != nil {
			return err
		}
		if own == t.Slug {
			return errOwnTeam
		}
		changed, err = castVote(ctx, tx, ev.ID, id, t.ID)
		return err
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"team": in.Team, "changed": changed})
	}
	return err
}
