package people

// Leaving an event (card 3): three cases, participant, judge and
// co-organiser. The last organiser cannot leave; they end or delete the
// event instead. A judge's scores keep counting after they go (R5).

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

var errLast = web.Refuse(http.StatusConflict, "last_organiser", "Add another organiser first, or end or delete the event.")

// leaving is what leaving does for the caller: the case, and for a
// participant on a team, that team and whether it goes with them.
type leaving struct {
	Case       string         `json:"case"`
	Rejoin     string         `json:"rejoin,omitempty"`
	CanLeave   bool           `json:"can_leave"`
	ScoresStay bool           `json:"scores_stay"`
	Team       map[string]any `json:"team"`
}

func (h *handler) leaving(ctx context.Context, q db.Q, x core.Access) (leaving, error) {
	others := 0
	if x.Organiser() {
		ids, err := core.Organisers(ctx, q, x.Event.ID)
		if err != nil {
			return leaving{}, err
		}
		for _, id := range ids {
			if id != x.PersonID {
				others++
			}
		}
	}
	l := leaving{Case: hackevents.LeaveCaseFor(x.Role, others)}
	l.CanLeave, l.ScoresStay = l.Case != "last_organiser", l.Case == "judge"
	if l.Case != "participant" {
		return l, nil
	}
	t, err := core.TeamOf(ctx, q, x.Event.ID, x.PersonID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	ids, err := core.TeamMembers(ctx, q, t.ID)
	l.Team = map[string]any{"slug": t.Slug, "name": t.Name, "deleted_on_leave": len(ids) == 1 && !t.PastDeadline(x.Event, core.Now())}
	return l, err
}

func (h *handler) leavePreview(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	l, err := h.leaving(r.Context(), h.a.DB, x)
	if err != nil {
		return err
	}
	if l.Case == "participant" {
		s, err := signup(r.Context(), h.a.DB, x.Event.ID)
		if err != nil {
			return err
		}
		if open(x.Event, s, byJoin) == nil {
			l.Rejoin = "join"
		}
	}
	web.JSON(w, http.StatusOK, l)
	return nil
}

// leave takes the caller out of the event, a waiting participant included.
func (h *handler) leave(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	switch {
	case err != nil:
		return err
	case x.Event.TakenDown():
		return core.ErrTakenDown
	case x.Event.Ended():
		return core.ErrEnded
	}
	ctx := r.Context()
	var l leaving
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		x.Event = ev
		if l, err = h.leaving(ctx, tx, x); err != nil {
			return err
		}
		switch l.Case {
		case "last_organiser":
			return errLast
		case "co_organiser":
			return core.RemoveOrganiser(ctx, h.a, tx, ev, x.PersonID)
		}
		return core.RemoveMember(ctx, h.a, tx, ev, x.PersonID)
	})
	if err != nil {
		return err
	}
	deleted := l.Team != nil && l.Team["deleted_on_leave"] == true
	web.JSON(w, http.StatusOK, map[string]any{"left": l.Case, "team_deleted": deleted})
	return nil
}
