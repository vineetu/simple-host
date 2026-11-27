package core

import (
	"errors"
	"net/http"
	"slices"

	"simplehost/app"
	"simplehost/core/web"
)

// Access is who the caller is in one event: the event, their role, and
// their member row (participants and judges).
type Access struct {
	Event    Event
	PersonID string
	Email    string
	Role     string
	Member   Member
	Operator bool // the operator, who counts as an organiser on every event
}

// Organiser: the caller runs the event (or is the operator).
func (x Access) Organiser() bool { return x.Role == Organiser }

// Caller is the signed-in caller (platform session, key or AI app) in the
// event slug names. Organisers are the event team's members, and the
// operator counts as one on every event; judges and participants come from
// hack_members. Nobody signed in: ErrSignIn. Not in the event (or in none of
// roles, when given): ErrEventNotFound, so a stranger learns nothing. A
// participant who is waiting or turned down may read only their own status:
// a write or a role check refuses them. A write to a taken-down event is
// refused, except the operator's; so is a write to an ended one.
func Caller(a *app.App, r *http.Request, slug string, write bool, roles ...string) (Access, error) {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return Access{}, ErrSignIn
	}
	ctx := r.Context()
	ev, err := EventBySlug(ctx, a.DB, slug)
	if err != nil {
		return Access{}, err
	}
	x := Access{Event: ev, PersonID: c.ID, Email: c.Email, Operator: c.Operator}
	org, err := IsOrganiser(ctx, a.DB, ev.ID, c.ID)
	switch {
	case err != nil:
		return x, err
	case org || c.Operator:
		x.Role = Organiser
	default:
		m, err := MemberOf(ctx, a.DB, ev.ID, c.ID)
		if errors.Is(err, ErrNotMember) {
			return x, ErrEventNotFound
		}
		if err != nil {
			return x, err
		}
		x.Role, x.Member = m.Role, m
		if (write || len(roles) > 0) && !m.In() {
			if m.Status == StatusWaiting {
				return x, ErrWaiting
			}
			return x, ErrTurnedDown
		}
	}
	if len(roles) > 0 && !slices.Contains(roles, x.Role) {
		return x, ErrEventNotFound
	}
	if write && ev.TakenDown() && !c.Operator {
		return x, ErrTakenDown
	}
	return x, nil
}
