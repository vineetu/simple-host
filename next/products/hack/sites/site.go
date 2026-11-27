package sites

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

var errNoTeam = web.Refuse(http.StatusNotFound, "no_team", "Join or start a team first. Your team's site comes with it.")

// state is a team's site as the team and other packages see it.
func state(ctx context.Context, a *app.App, ev core.Event, t core.Team) (core.SiteState, error) {
	st := core.SiteState{Name: t.Slug, Address: core.TeamSiteURL(a, ev.Slug, t.Slug), Frozen: t.Closed(ev, core.Now()),
		TakenDown: ev.TakenDown() || t.SiteTakenDownAt.Valid, Reason: t.SiteTakenDownReason}
	s, err := core.TeamSite(ctx, a, t)
	if err != nil || s == nil {
		return st, err
	}
	st.Exists, st.LiveVersion = true, s.LiveVersion
	return st, nil
}

// siteView is GET E/site's answer.
func siteView(ev core.Event, t core.Team, st core.SiteState) map[string]any {
	var deadline any
	if d := t.Deadline(ev); d.Valid {
		deadline = d.Time.UTC().Format(time.RFC3339)
	}
	return map[string]any{"site": map[string]any{"name": st.Name, "owner": ev.Slug, "url": st.Address, "exists": st.Exists, "ready": true,
		"live_version": st.LiveVersion, "frozen": st.Frozen, "deadline": deadline, "taken_down": st.TakenDown, "taken_down_reason": st.Reason}}
}

// site is GET E/site: the caller's team's site, its address, live version,
// deadline and whether it still takes changes (card 6).
func (h *handler) site(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Participant)
	if err != nil {
		return err
	}
	t, err := core.TeamOf(r.Context(), h.a.DB, x.Event.ID, x.PersonID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return errNoTeam
	}
	if err != nil {
		return err
	}
	st, err := state(r.Context(), h.a, x.Event, t)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, siteView(x.Event, t, st))
	return nil
}

// takeDown is an organiser taking a team's site down with a reason (bad
// content), or restoring it (card 6). Places then answers "taken down".
func (h *handler) takeDown(on bool) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
		if err != nil {
			return err
		}
		var in struct {
			Reason string `json:"reason"`
		}
		if on && r.ContentLength != 0 {
			if err := web.Read(r, &in); err != nil {
				return err
			}
		}
		ctx := r.Context()
		var t core.Team
		err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
			var err error
			if t, err = core.TeamBySlug(ctx, tx, x.Event.ID, r.PathValue("team")); err == nil {
				t, err = core.TakeDownTeamSite(ctx, h.a, tx, t, on, in.Reason)
			}
			return err
		})
		if err != nil {
			return err
		}
		web.JSON(w, http.StatusOK, map[string]any{"team": t.Slug, "taken_down": t.SiteTakenDownAt.Valid, "reason": t.SiteTakenDownReason})
		return nil
	}
}

// teamSiteState is the TeamSiteState fact: the team's site by team id.
func teamSiteState(ctx context.Context, a *app.App, q db.Q, teamID string) (core.SiteState, error) {
	t, err := core.TeamByID(ctx, q, teamID)
	if err != nil {
		return core.SiteState{}, err
	}
	ev, err := core.EventByID(ctx, q, t.EventID)
	if err != nil {
		return core.SiteState{}, err
	}
	return state(ctx, a, ev, t)
}
