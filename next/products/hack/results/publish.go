package results

// Results and publishing them (card 13): the organiser's live standings
// with their tie groups, what the public sees, publishing (and publishing
// again), and each team's own result with the judges' comments.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"simplehost/core/web"
	"simplehost/products/hack/core"
)

var (
	errNotResults = web.Refuse(http.StatusConflict, "not_results_stage", "Move the event to Results first. Results are published from there.")
	errNoTeam     = web.Refuse(http.StatusNotFound, "no_team", "Join or start a team first. Your team's result comes with it.")
	errBadView    = web.Refuse(http.StatusBadRequest, "bad_view", "Send any of full_ranking, show_totals and entries_public, each true or false.")
	errBadPublish = web.Refuse(http.StatusBadRequest, "bad_json", `Send {} or {"rank_overrides": [{"team_id": "...", "rank": 3}, ...]} for the tie groups you order.`)
)

func at(t sql.NullTime) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC().Format(time.RFC3339)
}

// GET E/results: an organiser gets the live standings with their tie
// groups, the published rows (null before publishing) and the view;
// anyone else what the public sees, once published.
func (h *handler) results(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if x, err := core.Caller(h.a, r, r.PathValue("slug"), false); err == nil && x.Organiser() {
		s, err := setupOf(ctx, h.a.DB, x.Event.ID)
		if err != nil {
			return err
		}
		live, err := standings(ctx, h.a, h.a.DB, x.Event, nil)
		if err != nil {
			return err
		}
		var rows any
		if s.published() {
			rows = nonNil(s.Snapshot.Rows)
		}
		out := map[string]any{"published": s.published(), "published_at": at(s.PublishedAt), "results": rows,
			"standings": live, "ties": tieGroups(live), "full_ranking": s.FullRanking, "show_totals": s.ShowTotals,
			"entries_public": s.EntriesPublic, "voting": s.Voting}
		if s.published() && s.Snapshot.PeoplesChoice != nil {
			out["peoples_choice"] = s.Snapshot.PeoplesChoice
		}
		web.JSON(w, http.StatusOK, out)
		return nil
	}
	ev, err := h.publicEvent(r)
	if err != nil {
		return err
	}
	out, err := h.public(ctx, ev.ID)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// public is the event's published results as the public sees them.
func (h *handler) public(ctx context.Context, eventID string) (map[string]any, error) {
	s, err := setupOf(ctx, h.a.DB, eventID)
	if err != nil {
		return nil, err
	}
	prizes, err := core.OverallPrizes.Get(ctx, h.a.DB, eventID)
	return publicView(s, prizes), err
}

// PATCH E/results: the organiser chooses what the public sees: winners
// only or the full ranking, totals or not, entries public or not.
func (h *handler) setResultsView(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err != nil {
		return err
	}
	var v view
	if web.Read(r, &v) != nil || v.FullRanking == nil && v.ShowTotals == nil && v.EntriesPublic == nil {
		return errBadView
	}
	ctx := r.Context()
	var s setup
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		if err = setView(ctx, tx, ev.ID, v); err == nil {
			s, err = setupOf(ctx, tx, ev.ID)
		}
		return err
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"full_ranking": s.FullRanking, "show_totals": s.ShowTotals, "entries_public": s.EntriesPublic})
	}
	return err
}

// POST E/results/publish: publish (or publish again) in Results. A tie
// nobody ordered shares the place; rank_overrides orders only the tie
// groups it names, each of their teams with its own place.
func (h *handler) publish(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err != nil {
		return err
	}
	var in struct {
		RankOverrides []order `json:"rank_overrides"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(bytes.TrimSpace(body)) > 0 && json.Unmarshal(body, &in) != nil {
		return errBadPublish
	}
	ctx := r.Context()
	var snap snapshot
	now := core.Now()
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		switch {
		case err != nil:
			return err
		case ev.Ended():
			return core.ErrEnded
		case ev.Stage != core.Results:
			return errNotResults
		}
		s, err := setupOf(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		if snap.Rows, err = standings(ctx, h.a, tx, ev, in.RankOverrides); err != nil {
			return err
		}
		if s.Voting {
			if snap.PeoplesChoice, err = peoplesChoice(ctx, h.a, tx, ev); err != nil {
				return err
			}
		}
		comments, err := commentsOf(ctx, h.a, tx, ev.ID)
		if err != nil {
			return err
		}
		return setPublished(ctx, tx, ev.ID, snap, comments, now)
	})
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"published": true, "published_at": now.UTC().Format(time.RFC3339), "results": snap.Rows})
	}
	return err
}

// GET E/my-results: the published results; a team member also gets their
// team's place, its total if shown, the track it won, and the judges'
// comments, without names.
func (h *handler) myResults(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var team *core.Team
	if x.Role == core.Participant {
		t, err := core.TeamOf(ctx, h.a.DB, x.Event.ID, x.PersonID)
		if errors.Is(err, core.ErrTeamNotFound) {
			return errNoTeam
		}
		if err != nil {
			return err
		}
		team = &t
	}
	s, err := setupOf(ctx, h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	if !s.published() {
		web.JSON(w, http.StatusOK, map[string]any{"published": false})
		return nil
	}
	pub, err := h.public(ctx, x.Event.ID)
	if err != nil {
		return err
	}
	out := map[string]any{"published": true, "results": pub}
	if team != nil {
		if err := h.mine(ctx, s, *team, out); err != nil {
			return err
		}
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// mine adds the team's own result to out.
func (h *handler) mine(ctx context.Context, s setup, t core.Team, out map[string]any) error {
	ranked := 0
	var me *row
	for i, r := range s.Snapshot.Rows {
		if r.Rank != nil {
			ranked++
		}
		if r.TeamID == t.ID {
			me = &s.Snapshot.Rows[i]
		}
	}
	out["rank"], out["ranked_teams"], out["comments"] = nil, ranked, nonNil(s.Comments[t.ID])
	if me != nil {
		out["rank"], out["tied"], out["deciding_mode"], out["track"], out["track_rank"], out["track_winner"] =
			me.Rank, me.Tied, me.DecidingMode, me.Track, me.TrackRank, me.TrackWinner
		if s.ShowTotals {
			out["total"], out["raw_total"], out["normalised_total"] = me.Total, me.RawTotal, me.NormalisedTotal
		}
	}
	e, err := core.EntryOf.Get(ctx, h.a, h.a.DB, t.ID)
	if err != nil {
		return err
	}
	var tools []string
	json.Unmarshal([]byte(e.Fields["tools"]), &tools) // entries keeps them as a JSON list
	var track any
	if me != nil && me.Track != nil {
		track = map[string]string{"name": me.Track.Name}
	}
	out["shown_publicly"] = s.EntriesPublic && !e.Excluded
	out["entry"] = map[string]any{"title": e.Title, "tagline": e.OneLine, "problem": e.Fields["problem"], "audience": e.Fields["audience"],
		"tools": nonNil(tools), "maturity": e.Fields["maturity"], "site_url": e.Evidence["site"], "video_url": e.Evidence["video_url"],
		"code_url": e.Evidence["code_url"], "track": track}
	return nil
}
