package teams

// Forming and running a team (card 5): start, join by link, change, take
// someone off, leave, a new link; organisers also place people and delete
// teams. One team per person per event (core.JoinTeam).

import (
	"database/sql"
	"errors"
	"net/http"

	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// writeTeam answers the team as the caller sees it after a change.
func (h *handler) writeTeam(w http.ResponseWriter, r *http.Request, x core.Access, t core.Team) error {
	v, err := h.view(r.Context(), h.a.DB, x.Event, t, true)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"team": v})
	return nil
}

// start makes a team: a participant on no team is its first member; an
// organiser's team starts empty.
func (h *handler) start(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Name string `json:"name"`
		Note string `json:"note"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	name, bad := hackevents.Line(in.Name, "name", 1, 60)
	if bad == nil {
		in.Note, bad = hackevents.Line(in.Note, "note", 0, 200)
	}
	if bad != nil {
		return refusal(bad)
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if !forming(ev) {
			return errStage
		}
		n := core.NewTeam{Name: name, Note: in.Note}
		if !x.Organiser() {
			if _, err := core.TeamOf(ctx, tx, ev.ID, x.PersonID); err == nil {
				return errOnTeam
			} else if !errors.Is(err, core.ErrTeamNotFound) {
				return err
			}
			n.CreatorID = x.PersonID
		}
		t, err = core.CreateTeam(ctx, h.a, tx, ev, n)
		return err
	})
	if err != nil {
		return err
	}
	return h.writeTeam(w, r, x, t)
}

// update changes the team's name, note, track or lock: any teammate until
// the team freezes, an organiser always. Its address stays as it is.
func (h *handler) update(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Name, Note, Track *string
		Locked            *bool
	}
	if err := read(r, &in); err != nil {
		return err
	}
	for _, f := range []struct {
		v        *string
		field    string
		min, max int
	}{{in.Name, "name", 1, 60}, {in.Note, "note", 0, 200}} {
		if f.v != nil {
			s, bad := hackevents.Line(*f.v, f.field, f.min, f.max)
			if bad != nil {
				return refusal(bad)
			}
			*f.v = s
		}
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if t, err = teamOf(ctx, tx, x, r); err != nil {
			return err
		}
		if err := mayChange(ctx, tx, x, t); err != nil {
			return err
		}
		if in.Track != nil && *in.Track != "" {
			tracks, err := core.Tracks.Get(ctx, h.a, tx, x.Event.ID)
			if err != nil {
				return err
			}
			known := false
			for _, tr := range tracks {
				known = known || tr.Slug == *in.Track
			}
			if !known {
				return web.Refuse(http.StatusBadRequest, "bad_track", "Pick one of the event's tracks.")
			}
		}
		t, err = core.UpdateTeam(ctx, tx, t, core.TeamChange{Name: in.Name, Note: in.Note, Track: in.Track, Locked: in.Locked})
		return err
	})
	if err != nil {
		return err
	}
	return h.writeTeam(w, r, x, t)
}

// delete is an organiser deleting a team with its entry and site.
func (h *handler) delete(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = h.tx(ctx, func(tx *sql.Tx) error {
		t, err := teamOf(ctx, tx, x, r)
		if err != nil {
			return err
		}
		return core.DeleteTeam(ctx, h.a, tx, t)
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
	return nil
}

// place is an organiser putting a participant on the team, moving them
// from their own team when they have one.
func (h *handler) place(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r)
	if err != nil {
		return err
	}
	var in struct {
		UserID string `json:"user_id"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if t, err = teamOf(ctx, tx, x, r); err != nil {
			return err
		}
		if have, err := core.TeamOf(ctx, tx, x.Event.ID, in.UserID); err == nil && have.ID != t.ID {
			if _, err := core.LeaveTeam(ctx, h.a, tx, have, in.UserID); err != nil {
				return err
			}
		} else if err != nil && !errors.Is(err, core.ErrTeamNotFound) {
			return err
		}
		return core.JoinTeam(ctx, h.a, tx, t, in.UserID, true)
	})
	if err != nil {
		return err
	}
	return h.writeTeam(w, r, x, t)
}

// removeMember takes a member off the team: a teammate until the team
// freezes, an organiser always. A team emptied before its deadline goes.
func (h *handler) removeMember(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	gone := false
	err = h.tx(ctx, func(tx *sql.Tx) error {
		t, err := teamOf(ctx, tx, x, r)
		if err == nil {
			err = mayChange(ctx, tx, x, t)
		}
		if err == nil {
			gone, err = core.LeaveTeam(ctx, h.a, tx, t, r.PathValue("user"))
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"removed": true, "team_deleted": gone})
	return nil
}

// newLink makes a new team link; the old one stops working.
func (h *handler) newLink(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if t, err = teamOf(ctx, tx, x, r); err != nil {
			return err
		}
		if err := mayChange(ctx, tx, x, t); err != nil {
			return err
		}
		code := core.NewLinkCode()
		t, err = core.UpdateTeam(ctx, tx, t, core.TeamChange{LinkCode: &code})
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]string{"code": t.LinkCode, "url": core.TeamLinkURL(h.a, t.LinkCode)})
	return nil
}

// join puts the caller on the team its link's code opens.
func (h *handler) join(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Code string `json:"code"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if t, err = core.TeamByCode(ctx, tx, in.Code); err != nil {
			return err
		}
		if t.EventID != x.Event.ID {
			return core.ErrTeamNotFound
		}
		return core.JoinTeam(ctx, h.a, tx, t, x.PersonID, false)
	})
	if err != nil {
		return err
	}
	return h.writeTeam(w, r, x, t)
}

// leave takes the caller off their team, until it freezes.
func (h *handler) leave(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	gone := false
	err = h.tx(ctx, func(tx *sql.Tx) error {
		t, err := core.TeamOf(ctx, tx, x.Event.ID, x.PersonID)
		if errors.Is(err, core.ErrTeamNotFound) {
			return errNoTeam
		}
		if err == nil && frozen(x.Event, t) {
			err = errFrozen
		}
		if err == nil {
			gone, err = core.LeaveTeam(ctx, h.a, tx, t, x.PersonID)
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"left": true, "team_deleted": gone})
	return nil
}
