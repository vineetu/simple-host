package people

// Co-organisers (card 3): an organiser invites one by email with the
// platform's invitation, which reaches only that email; they accept in
// Your events. All organisers are equal; the last one stays.

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"simplehost/access/teams"
	"simplehost/core/limits"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// invites is how many organiser invitations go out per hour, counted for
// the caller and for the event alike: each is a mail to any address.
var invites = limits.Limit{Name: "hack_organiser_invites", N: 20, Per: time.Hour,
	Fix: "You sent many invitations already. Wait an hour to send more."}

func (h *handler) inviteOrganiser(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Email string `json:"email"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := limits.Allow(r, invites, ""); err != nil {
		return err
	}
	if err := limits.Allow(r, invites, "event:"+x.Event.ID); err != nil {
		return err
	}
	id, err := teams.Invite(r.Context(), h.a, x.Event.ID, "to organise "+x.Event.Name, x.PersonID, x.Email, in.Email, core.EventsURL(h.a))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]string{"invited": in.Email, "id": id})
	return nil
}

func (h *handler) removeOrganiser(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		return core.RemoveOrganiser(ctx, h.a, tx, ev, r.PathValue("user"))
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"removed": true})
	return nil
}

// acceptOrganiser accepts the caller's own invitation to organise an event.
// Someone in it as a participant or judge stops being one.
func (h *handler) acceptOrganiser(w http.ResponseWriter, r *http.Request) error {
	c, err := signedIn(r)
	if err != nil {
		return err
	}
	ctx, id := r.Context(), r.PathValue("id")
	open, err := teams.Pending(ctx, h.a.DB, c.Email)
	if err != nil {
		return err
	}
	eventID := ""
	for _, v := range open {
		if v.ID == id {
			eventID = v.TeamID
		}
	}
	if eventID == "" {
		return web.Refuse(http.StatusNotFound, "invitation_not_found", "Check Your events for the invitation, or ask the organiser to invite this email again.")
	}
	var ev core.Event
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if ev, err = core.LockEvent(ctx, tx, eventID); err != nil {
			return err
		}
		if ev.TakenDown() {
			return core.ErrTakenDown
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		if _, err := teams.Accept(ctx, tx, id, c.ID, c.Email); err != nil {
			return err
		}
		return core.AddOrganiser(ctx, h.a, tx, ev, c.ID)
	})
	if errors.Is(err, core.ErrEventNotFound) {
		err = web.Refuse(http.StatusNotFound, "invitation_not_found", "Check Your events for the invitation, or ask the organiser to invite this email again.")
	}
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"event": h.brief(ev), "role": core.Organiser})
	return nil
}
