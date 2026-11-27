package core

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"time"

	access "simplehost/access/core"
	invites "simplehost/access/teams"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
)

// Roles in an event. An organiser is a member of the event's platform team;
// participants and judges are rows of hack_members.
const (
	Organiser   = "organiser"
	Participant = "participant"
	Judge       = "judge"
)

// A member's status: waiting for an organiser, in, or turned down.
const (
	StatusWaiting    = "waiting"
	StatusIn         = "in"
	StatusTurnedDown = "turned_down"
)

// Member is a participant or judge of an event (one hack_members row).
type Member struct {
	EventID, PersonID, Role, Status string
	JoinedAt                        time.Time
}

// In: an organiser let them in, or they needed no approval.
func (m Member) In() bool { return m.Status == StatusIn }

const memberFields = `event_id, person_id, role, status, joined_at`

func scanMember(row interface{ Scan(...any) error }) (Member, error) {
	var m Member
	err := row.Scan(&m.EventID, &m.PersonID, &m.Role, &m.Status, &m.JoinedAt)
	if err == sql.ErrNoRows {
		return m, ErrNotMember
	}
	return m, err
}

// MemberOf is the person's row in the event; ErrNotMember when none.
func MemberOf(ctx context.Context, q db.Q, eventID, personID string) (Member, error) {
	return scanMember(q.QueryRowContext(ctx, `SELECT `+memberFields+` FROM hack_members WHERE event_id = $1 AND person_id = $2`, eventID, personID))
}

func lockMember(ctx context.Context, tx *sql.Tx, eventID, personID string) (Member, error) {
	return scanMember(tx.QueryRowContext(ctx, `SELECT `+memberFields+` FROM hack_members WHERE event_id = $1 AND person_id = $2 FOR UPDATE`, eventID, personID))
}

// Members is the event's participants and judges (role "" for both), first
// joined first.
func Members(ctx context.Context, q db.Q, eventID, role string) ([]Member, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+memberFields+` FROM hack_members WHERE event_id = $1 AND ($2 = '' OR role = $2)
		ORDER BY joined_at, person_id`, eventID, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddMember puts the person in the event as a participant or judge, with
// status (StatusIn or StatusWaiting). A person has one role in an event:
// an organiser, or someone already in it, is refused.
func AddMember(ctx context.Context, tx *sql.Tx, ev Event, personID, role, status string) error {
	if role != Participant && role != Judge || status != StatusIn && status != StatusWaiting {
		return errors.New("hack core: AddMember takes participant or judge, in or waiting")
	}
	if org, err := IsOrganiser(ctx, tx, ev.ID, personID); err != nil || org {
		if err == nil {
			err = web.Refuse(http.StatusConflict, "already_organiser", "You run this event already, so you cannot also join it.")
		}
		return err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO hack_members (event_id, person_id, role, status) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, ev.ID, personID, role, status)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return web.Refuse(http.StatusConflict, "already_in_event", "You are in this event already.")
	}
	return nil
}

// UpdateMember sets the status of the person's row (an organiser's
// decision on a waiting person).
func UpdateMember(ctx context.Context, tx *sql.Tx, eventID, personID, status string) error {
	res, err := tx.ExecContext(ctx, `UPDATE hack_members SET status = $3 WHERE event_id = $1 AND person_id = $2`, eventID, personID, status)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotMember
	}
	return nil
}

// RemoveMember takes the person out of the event as a participant or
// judge: MemberLeft first (teams takes them off their team, the rule for
// what becomes of it included), then their row. A judge's scores stay
// (they count as a former judge's).
func RemoveMember(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, personID string) error {
	m, err := lockMember(ctx, tx, ev.ID, personID)
	if err != nil {
		return err
	}
	if err := MemberLeft.Emit(ctx, a, tx, Leaving{Event: ev, PersonID: personID, Role: m.Role}); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM hack_members WHERE event_id = $1 AND person_id = $2`, ev.ID, personID)
	return err
}

// Organisers is the ids of the event's organisers, first joined first.
func Organisers(ctx context.Context, q db.Q, eventID string) ([]string, error) {
	return access.Members(ctx, q, eventID)
}

// IsOrganiser: the person runs the event (the operator is not, by this
// test: Caller lets the operator act as one).
func IsOrganiser(ctx context.Context, q db.Q, eventID, personID string) (bool, error) {
	ids, err := Organisers(ctx, q, eventID)
	return slices.Contains(ids, personID), err
}

// AddOrganiser makes the person an organiser (the platform invitation they
// accepted, card 3). Someone in the event as a participant or judge stops
// being one.
func AddOrganiser(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, personID string) error {
	if _, err := MemberOf(ctx, tx, ev.ID, personID); err == nil {
		if err := RemoveMember(ctx, a, tx, ev, personID); err != nil {
			return err
		}
	} else if !errors.Is(err, ErrNotMember) {
		return err
	}
	return access.AddMember(ctx, tx, ev.ID, personID)
}

// errLastOrganiser: the last organiser cannot leave; they end or delete the
// event instead (card 3).
var errLastOrganiser = web.Refuse(http.StatusConflict, "last_organiser", "Add another organiser first, or end or delete the event.")

// RemoveOrganiser takes the person off the event's organisers, MemberLeft
// first. The last organiser stays.
func RemoveOrganiser(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, personID string) error {
	ids, err := Organisers(ctx, tx, ev.ID)
	if err != nil {
		return err
	}
	if !slices.Contains(ids, personID) {
		return ErrNotMember
	}
	if len(ids) == 1 {
		return errLastOrganiser
	}
	if err := MemberLeft.Emit(ctx, a, tx, Leaving{Event: ev, PersonID: personID, Role: Organiser}); err != nil {
		return err
	}
	if err := endInvites(ctx, tx, ev, personID); err != nil {
		return err
	}
	return access.RemoveMember(ctx, tx, ev.ID, personID)
}

// endInvites cancels the open organiser invitations to the person and those
// they sent: a removed organiser does not come back through one.
func endInvites(ctx context.Context, tx *sql.Tx, ev Event, personID string) error {
	if err := invites.EndInvitesTo(ctx, tx, ev.ID, personID); err != nil {
		return err
	}
	return invites.EndInvitesBy(ctx, tx, ev.ID, personID)
}

// RemoveLastOrganiser takes the only organiser off an ended event, leaving
// it with none (MemberLeft first): the event, its page and results stay
// when that person deletes their account (card 21). Before Ended the last
// organiser stays (card 3).
func RemoveLastOrganiser(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, personID string) error {
	ids, err := Organisers(ctx, tx, ev.ID)
	switch {
	case err != nil:
		return err
	case len(ids) != 1 || ids[0] != personID:
		return ErrNotMember
	case !ev.Ended():
		return errLastOrganiser
	}
	if err := MemberLeft.Emit(ctx, a, tx, Leaving{Event: ev, PersonID: personID, Role: Organiser}); err != nil {
		return err
	}
	if err := endInvites(ctx, tx, ev, personID); err != nil {
		return err
	}
	return access.RemoveMemberAllowEmpty(ctx, tx, ev.ID, personID)
}
