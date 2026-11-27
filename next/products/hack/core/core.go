// Package core is what every Simple Hack package shares (HK3 SPEC b1 core):
// the event, its people and teams, news, the event names ever used, who a
// caller is in an event, the stage model, the addresses and their three
// platform hooks, the team sites' publishing lock, Hack's mail, its
// configuration, the route registry and the plugs between packages.
//
// A Hack package imports core (with core/rules) and the platform, never a
// sibling. Everything one package needs from another is a plug declared in
// plugs.go (plug.go is the mechanism).
//
// An event and a Hack team are each a platform team (access.NewTeam, no
// handle, no invitation): the event team's members are its organisers, a Hack
// team's members its participants. Membership changes only here, inside the
// caller's transaction.
package core

import (
	"context"
	"database/sql"
	_ "embed"
	"net/http"
	"strings"
	"time"

	"github.com/lib/pq"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
)

// Schema is the core tables, the first part of hack.Schema.
//
//go:embed schema.sql
var Schema string

// The refusals every package shares. Each is one plain sentence saying how
// to fix it (web.Refuse writes {code, fix}).
var (
	ErrSignIn        = web.Refuse(http.StatusUnauthorized, "sign_in", "Sign in first.")
	ErrEventNotFound = web.Refuse(http.StatusNotFound, "event_not_found", "Check the event's name, or ask its organisers for the link.")
	ErrTeamNotFound  = web.Refuse(http.StatusNotFound, "team_not_found", "Check the team's name, or ask the team for its link.")
	ErrNotMember     = web.Refuse(http.StatusNotFound, "not_in_event", "Join the event first, with its sign-up link.")
	ErrWaiting       = web.Refuse(http.StatusForbidden, "application_waiting", "Wait for the organisers to let you in.")
	ErrTurnedDown    = web.Refuse(http.StatusForbidden, "application_turned_down", "Ask the organisers if you think this is a mistake.")
	ErrNotYourRole   = web.Refuse(http.StatusForbidden, "not_your_role", "Ask an organiser to do this.")
	ErrTakenDown     = web.Refuse(http.StatusGone, "event_taken_down", "This event was taken down. Contact Simple Hack support if you think this is a mistake.")
	ErrEnded         = web.Refuse(http.StatusConflict, "event_ended", "This event has ended, so nothing can change.")
	ErrBadJSON       = web.Refuse(http.StatusBadRequest, "bad_json", "Send a JSON object with the fields this route takes.")
)

// Event is one hack_events row: the event's own facts. Every other setting
// of an event is kept by its owning package, keyed by Event.ID.
type Event struct {
	ID, Slug, Name, Stage string
	TimeZone              string
	StartsAt, EndsAt      sql.NullTime
	Deadline              sql.NullTime // the event's entry deadline (a team may have its own)
	StageChangedAt        time.Time
	TakenDownAt           sql.NullTime
	TakenDownReason       string
	CreatedAt             time.Time
}

// TakenDown: the operator took the whole event down.
func (e Event) TakenDown() bool { return e.TakenDownAt.Valid }

// Ended: the event is in its last stage, and nothing changes any more.
func (e Event) Ended() bool { return e.Stage == Ended }

const eventFields = `id, slug, name, stage, time_zone, starts_at, ends_at, deadline, stage_changed_at, taken_down_at, taken_down_reason, created_at`

func scanEvent(row interface{ Scan(...any) error }) (Event, error) {
	var e Event
	err := row.Scan(&e.ID, &e.Slug, &e.Name, &e.Stage, &e.TimeZone, &e.StartsAt, &e.EndsAt, &e.Deadline, &e.StageChangedAt,
		&e.TakenDownAt, &e.TakenDownReason, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return e, ErrEventNotFound
	}
	return e, err
}

func events(ctx context.Context, q db.Q, where string, args ...any) ([]Event, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+eventFields+` FROM hack_events WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// EventBySlug reads an event by its name in addresses (any case, trimmed).
func EventBySlug(ctx context.Context, q db.Q, slug string) (Event, error) {
	return scanEvent(q.QueryRowContext(ctx, `SELECT `+eventFields+` FROM hack_events WHERE slug = $1`, strings.ToLower(strings.TrimSpace(slug))))
}

// EventByID reads an event by id.
func EventByID(ctx context.Context, q db.Q, id string) (Event, error) {
	return scanEvent(q.QueryRowContext(ctx, `SELECT `+eventFields+` FROM hack_events WHERE id::text = $1`, id))
}

// LockEvent reads the event FOR UPDATE in tx: a change that depends on the
// stage or the deadline holds it.
func LockEvent(ctx context.Context, tx *sql.Tx, id string) (Event, error) {
	return scanEvent(tx.QueryRowContext(ctx, `SELECT `+eventFields+` FROM hack_events WHERE id = $1 FOR UPDATE`, id))
}

// AllEvents is every event, newest first (the operator's list, jobs).
func AllEvents(ctx context.Context, q db.Q) ([]Event, error) {
	return events(ctx, q, `true ORDER BY created_at DESC`)
}

// EventsOf is every event the person is in, in any role, newest first.
func EventsOf(ctx context.Context, a *app.App, q db.Q, personID string) ([]Event, error) {
	teams, err := teamsOfPerson(ctx, q, personID) // an event's team holds its organisers
	if err != nil {
		return nil, err
	}
	return events(ctx, q, `id IN (SELECT event_id FROM hack_members WHERE person_id = $1) OR id = ANY($2::uuid[]) ORDER BY created_at DESC`,
		personID, pq.Array(teams))
}

// InTx runs fn in one transaction and commits when it returns nil.
func InTx(ctx context.Context, a *app.App, fn func(tx *sql.Tx) error) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
