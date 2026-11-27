package teams

// Finding a team (card 4): a list, not a chat. A person on no team marks
// themselves looking and asks open teams; a team invites someone looking
// and accepts or declines requests. The opposite offer already waiting
// joins them at once. Joining any team clears the person's other rows
// (TeamJoined, plugs.go).

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// onNoTeam refuses a person who is on a team in the event already.
func onNoTeam(ctx context.Context, tx *sql.Tx, ev core.Event, personID string) error {
	if _, err := core.TeamOf(ctx, tx, ev.ID, personID); err == nil {
		return errOnTeam
	} else if !errors.Is(err, core.ErrTeamNotFound) {
		return err
	}
	return nil
}

// finding refuses when the organisers turned team finding off.
func finding(ctx context.Context, tx *sql.Tx, ev core.Event) error {
	r, err := rules(ctx, tx, ev.ID)
	if err == nil && !r.TeamFinding {
		err = errFindingOff
	}
	return err
}

// looking marks the caller looking for a team, with a one-line intro, or
// takes the mark away.
func (h *handler) looking(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Looking bool   `json:"looking"`
		Intro   string `json:"intro"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	intro, bad := hackevents.Line(in.Intro, "intro", 0, 120)
	if bad != nil {
		return refusal(bad)
	}
	ctx := r.Context()
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if x.Organiser() {
			return core.ErrNotYourRole
		}
		if in.Looking {
			if err := finding(ctx, tx, x.Event); err != nil {
				return err
			}
			if err := onNoTeam(ctx, tx, x.Event, x.PersonID); err != nil {
				return err
			}
		}
		return setLooking(ctx, tx, x.Event.ID, x.PersonID, in.Looking, intro)
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"looking": in.Looking, "intro": intro})
	return nil
}

// ask is the caller asking an open team to let them in.
func (h *handler) ask(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	if x.Organiser() {
		return core.ErrNotYourRole
	}
	ctx := r.Context()
	var out map[string]any
	err = h.tx(ctx, func(tx *sql.Tx) error {
		t, err := teamOf(ctx, tx, x, r)
		if err == nil {
			err = finding(ctx, tx, x.Event)
		}
		if err == nil {
			err = onNoTeam(ctx, tx, x.Event, x.PersonID)
		}
		if err == nil {
			err = takesPeople(ctx, tx, x.Event, t)
		}
		if err != nil {
			return err
		}
		out, err = h.offerOrJoin(ctx, tx, x.Event, t, x.PersonID, kindRequest, kindInvite)
		if err == nil && out["joined"] != true {
			err = notifyTeam(ctx, tx, t, "team_request", "Someone asks to join "+t.Name+".")
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// invite is a teammate inviting a person who is looking for a team.
func (h *handler) invite(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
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
	var out map[string]any
	err = h.tx(ctx, func(tx *sql.Tx) error {
		t, err := teamOf(ctx, tx, x, r)
		if err == nil {
			err = mayChange(ctx, tx, x, t)
		}
		if err == nil {
			err = finding(ctx, tx, x.Event)
		}
		if err == nil {
			err = takesPeople(ctx, tx, x.Event, t)
		}
		if err != nil {
			return err
		}
		if !h.isLooking(ctx, tx, x.Event.ID, in.UserID) {
			return web.Refuse(http.StatusConflict, "not_looking", "Invite only people who are looking for a team.")
		}
		out, err = h.offerOrJoin(ctx, tx, x.Event, t, in.UserID, kindInvite, kindRequest)
		if err == nil && out["joined"] != true {
			err = core.Notify(ctx, tx, x.Event.ID, in.UserID, "team_invite", t.Name+" invites you to join the team.")
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

func (h *handler) isLooking(ctx context.Context, tx *sql.Tx, eventID, personID string) bool {
	rows, err := requests(ctx, tx, eventID)
	for _, rq := range rows {
		if err == nil && rq.Kind == kindLooking && rq.PersonID == personID {
			return true
		}
	}
	return false
}

// offerOrJoin records kind between the team and the person, or, when the
// opposite offer waits, joins them at once.
func (h *handler) offerOrJoin(ctx context.Context, tx *sql.Tx, ev core.Event, t core.Team, personID, kind, opposite string) (map[string]any, error) {
	if _, ok, err := offer(ctx, tx, t.ID, personID, opposite); err != nil || ok {
		if err == nil {
			err = core.JoinTeam(ctx, h.a, tx, t, personID, false)
		}
		return map[string]any{"joined": true, "team": t.Slug}, err
	}
	rq, err := addOffer(ctx, tx, ev, t.ID, personID, kind)
	if err != nil {
		return nil, err
	}
	v, err := h.requestView(ctx, tx, rq, "")
	return map[string]any{"joined": false, "request": v}, err
}

// answerer is who may accept or decline a row: the team (a teammate or an
// organiser) answers a request; the invited person answers an invite.
func (h *handler) answerer(ctx context.Context, tx *sql.Tx, x core.Access, rq request, team core.Team) error {
	if rq.Kind == kindInvite {
		if rq.PersonID != x.PersonID {
			return errNotTeammate
		}
		return nil
	}
	return mayChange(ctx, tx, x, team)
}

// answered loads the row of the path and its team, for an answer.
func (h *handler) answered(ctx context.Context, tx *sql.Tx, x core.Access, r *http.Request) (request, core.Team, error) {
	rq, err := lockRequest(ctx, tx, x.Event.ID, r.PathValue("id"))
	if err != nil {
		return rq, core.Team{}, err
	}
	t, err := core.TeamByID(ctx, tx, rq.TeamID)
	return rq, t, err
}

// accept joins the person to the team (core.JoinTeam's checks apply).
func (h *handler) accept(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var t core.Team
	err = h.tx(ctx, func(tx *sql.Tx) error {
		rq, team, err := h.answered(ctx, tx, x, r)
		t = team
		if err == nil {
			err = h.answerer(ctx, tx, x, rq, t)
		}
		if err == nil {
			err = core.JoinTeam(ctx, h.a, tx, t, rq.PersonID, false)
		}
		if err == nil && rq.Kind == kindRequest {
			err = core.Notify(ctx, tx, x.Event.ID, rq.PersonID, "team_joined", t.Name+" let you in.")
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"joined": true, "team": t.Slug})
	return nil
}

// decline turns a request or an invite down.
func (h *handler) decline(w http.ResponseWriter, r *http.Request) error {
	return h.drop(w, r, h.answerer, "declined")
}

// withdraw takes back one's own offer: a person their request, a teammate
// (or an organiser) the team's invite.
func (h *handler) withdraw(w http.ResponseWriter, r *http.Request) error {
	return h.drop(w, r, func(ctx context.Context, tx *sql.Tx, x core.Access, rq request, t core.Team) error {
		if rq.Kind == kindRequest {
			if rq.PersonID != x.PersonID {
				return errNotTeammate
			}
			return nil
		}
		return mayChange(ctx, tx, x, t)
	}, "withdrawn")
}

func (h *handler) drop(w http.ResponseWriter, r *http.Request, may func(context.Context, *sql.Tx, core.Access, request, core.Team) error, done string) error {
	x, err := h.caller(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = h.tx(ctx, func(tx *sql.Tx) error {
		rq, t, err := h.answered(ctx, tx, x, r)
		if err == nil {
			err = may(ctx, tx, x, rq, t)
		}
		if err == nil {
			err = deleteRequest(ctx, tx, rq.ID)
		}
		if err == nil && done == "declined" && rq.Kind == kindRequest {
			err = core.Notify(ctx, tx, x.Event.ID, rq.PersonID, "team_declined", t.Name+" did not take your request.")
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]string{"request": done})
	return nil
}
