package core

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/hackteams"
)

// The six stages (card 1). There is no "Entries closed" stage: the deadline
// is the one lock fact. Ended (archived) is final.
const (
	Draft    = "draft"
	Open     = "open" // Sign-up open
	Building = "building"
	Judging  = "judging"
	Results  = "results"
	Ended    = "archived"
)

// Stages is the six, in order.
var Stages = hackevents.Stages

// MaxSlug is the longest an event slug may be: room is left for a team's
// slug before "--" in the one 63-character label of a team site.
const MaxSlug = 40

var (
	errSlug      = web.Refuse(http.StatusBadRequest, "bad_name", "Use lower-case letters, digits and single hyphens (not --), at most 40 characters.")
	errNameTaken = web.Refuse(http.StatusConflict, "name_taken", "That name is taken. Try another one.")
	errStageMove = web.Refuse(http.StatusConflict, "stage_move", "Move the event one stage forward, or back one stage.")
	errNoStage   = web.Refuse(http.StatusBadRequest, "bad_stage", "Use one of draft, open, building, judging, results or archived.")
)

// NameFree: the slug is a valid event name nobody has used. The operator's
// demo names count as taken (only the operator makes them, CreateEvent).
func NameFree(ctx context.Context, q db.Q, slug string) error {
	if !hackteams.ValidSlug(slug, MaxSlug) || access.Reserved(slug) || hackevents.ReservedEvent(slug) {
		return errSlug
	}
	if hackevents.OperatorEvent(slug) {
		return errNameTaken
	}
	return unused(ctx, q, slug)
}

// unused: no event has had the name.
func unused(ctx context.Context, q db.Q, slug string) error {
	var used bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM hack_used_names WHERE slug = $1)`, slug).Scan(&used); err != nil {
		return err
	}
	if used {
		return errNameTaken
	}
	return nil
}

// NewEvent is what an event starts with.
type NewEvent struct {
	Slug, Name, TimeZone string
	StartsAt, EndsAt     sql.NullTime
	CreatorID            string
	Operator             bool // the creator is the operator, who may take the demo names
}

// CreateEvent makes the event in tx: its platform team with the creator as
// its first organiser, its row in Draft, and its slug retired for good.
// Every package's settings start at their defaults.
func CreateEvent(ctx context.Context, a *app.App, tx *sql.Tx, n NewEvent) (Event, error) {
	n.Slug = strings.ToLower(strings.TrimSpace(n.Slug))
	free := NameFree
	if n.Operator && hackevents.OperatorEvent(n.Slug) {
		free = unused
	}
	if err := free(ctx, tx, n.Slug); err != nil {
		return Event{}, err
	}
	name, err := eventTitle(n.Name)
	if err != nil {
		return Event{}, err
	}
	n.Name = name
	if n.TimeZone == "" {
		n.TimeZone = "UTC"
	}
	if _, err := time.LoadLocation(n.TimeZone); err != nil {
		return Event{}, web.Refuse(http.StatusBadRequest, "bad_time_zone", "Use a time zone such as Europe/London or Asia/Jakarta.")
	}
	id, err := access.NewTeam(ctx, tx, n.Name)
	if err == nil {
		err = access.AddMember(ctx, tx, id, n.CreatorID)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO hack_used_names (slug) VALUES ($1)`, n.Slug)
	}
	if err != nil {
		return Event{}, err
	}
	return scanEvent(tx.QueryRowContext(ctx, `INSERT INTO hack_events (id, slug, name, time_zone, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+eventFields, id, n.Slug, strings.TrimSpace(n.Name), n.TimeZone, n.StartsAt, n.EndsAt))
}

// MaxTitle is the longest event title, in characters.
const MaxTitle = 120

// eventTitle is the one check of an event's title: one line of visible
// text, no control characters, at most MaxTitle characters.
func eventTitle(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", web.Refuse(http.StatusBadRequest, "bad_title", "Give the event a name.")
	}
	t, verr := hackevents.Line(s, "title", 1, MaxTitle)
	if verr != nil {
		return "", web.Refuse(http.StatusBadRequest, "bad_title", "Give the event a name on one line, up to 120 characters.")
	}
	return t, nil
}

// EventChange is the event's own fields a change may set (nil: unchanged).
// The deadline has its own function, SetDeadline.
type EventChange struct {
	Name, TimeZone   *string
	StartsAt, EndsAt *sql.NullTime
}

// UpdateEvent sets ch on the event and answers it as it is after.
func UpdateEvent(ctx context.Context, tx *sql.Tx, ev Event, ch EventChange) (Event, error) {
	if ev.Ended() {
		return ev, ErrEnded
	}
	if ch.TimeZone != nil {
		if _, err := time.LoadLocation(*ch.TimeZone); err != nil || *ch.TimeZone == "" {
			return ev, web.Refuse(http.StatusBadRequest, "bad_time_zone", "Use a time zone such as Europe/London or Asia/Jakarta.")
		}
	}
	if ch.Name != nil {
		name, err := eventTitle(*ch.Name)
		if err != nil {
			return ev, err
		}
		ch.Name = &name
	}
	starts, ends := ev.StartsAt, ev.EndsAt
	if ch.StartsAt != nil {
		starts = *ch.StartsAt
	}
	if ch.EndsAt != nil {
		ends = *ch.EndsAt
	}
	if starts.Valid && ends.Valid && ends.Time.Before(starts.Time) {
		return ev, web.Refuse(http.StatusBadRequest, "bad_dates", "Make the event end after it starts.")
	}
	name, tz := ev.Name, ev.TimeZone
	if ch.Name != nil {
		name = strings.TrimSpace(*ch.Name)
	}
	if ch.TimeZone != nil {
		tz = *ch.TimeZone
	}
	return scanEvent(tx.QueryRowContext(ctx, `UPDATE hack_events SET name = $2, time_zone = $3, starts_at = $4, ends_at = $5
		WHERE id = $1 RETURNING `+eventFields, ev.ID, name, tz, starts, ends))
}

// SetDeadline sets the event's entry deadline (invalid: none; "Close entries
// now" is now) and emits DeadlineMoved, whose core subscriber moves every
// team site's publishing lock with it.
func SetDeadline(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, at sql.NullTime) (Event, error) {
	if ev.Ended() {
		return ev, ErrEnded
	}
	after, err := scanEvent(tx.QueryRowContext(ctx, `UPDATE hack_events SET deadline = $2 WHERE id = $1 RETURNING `+eventFields, ev.ID, at))
	if err != nil {
		return ev, err
	}
	return after, DeadlineMoved.Emit(ctx, a, tx, DeadlineMove{Event: after, Before: ev.Deadline})
}

// MoveStage moves the event one stage forward, or back one stage until it
// has Ended (Ended is final). Moving back never deletes scores or entries.
// The publishing lock follows (core's own StageChanged subscriber: moving
// into Judging closes every team, extra time included), and then every
// other subscriber runs in tx.
func MoveStage(ctx context.Context, a *app.App, tx *sql.Tx, eventID, to string) (Event, error) {
	ev, err := LockEvent(ctx, tx, eventID)
	if err != nil {
		return ev, err
	}
	from, at := hackevents.StageIndex(ev.Stage), hackevents.StageIndex(to)
	switch {
	case at < 0:
		return ev, errNoStage
	case ev.Ended():
		return ev, ErrEnded
	case at != from+1 && at != from-1:
		return ev, errStageMove
	}
	after, err := scanEvent(tx.QueryRowContext(ctx, `UPDATE hack_events SET stage = $2, stage_changed_at = now() WHERE id = $1 RETURNING `+eventFields, ev.ID, to))
	if err != nil {
		return ev, err
	}
	return after, StageChanged.Emit(ctx, a, tx, StageMove{Event: after, From: ev.Stage, To: to})
}

// TakeDownEvent takes the whole event down (the operator), with a reason, or
// restores it (on false): its page, links and team sites answer "taken
// down" while it is.
func TakeDownEvent(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, on bool, reason string) (Event, error) {
	var at any
	if on {
		at = Now()
	} else {
		reason = ""
	}
	after, err := scanEvent(tx.QueryRowContext(ctx, `UPDATE hack_events SET taken_down_at = $2, taken_down_reason = $3 WHERE id = $1 RETURNING `+eventFields,
		ev.ID, at, strings.TrimSpace(reason)))
	if err == nil {
		a.Sites.Forget("") // every cached address of the event and its teams
	}
	return after, err
}

// DeleteEvent removes the event with everything keyed to it (every Hack
// table cascades from hack_events or hack_teams), each team (TeamDeleted
// first, as DeleteTeam), and its platform team with the event's own site.
// Its slug stays retired.
func DeleteEvent(ctx context.Context, a *app.App, tx *sql.Tx, ev Event) error {
	if err := deleteEventTeams(ctx, a, tx, ev); err != nil {
		return err
	}
	if err := access.Remove(ctx, tx, ev.ID); err != nil {
		return err
	}
	a.Sites.Forget("")
	return nil
}

// ResetEvent clears an existing event's programme, entrants and teams in the
// caller's transaction. Its organiser account, event identity and permanent
// name reservation survive. The caller must hold the event lock.
func ResetEvent(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, title string) (Event, error) {
	name, err := eventTitle(title)
	if err != nil {
		return Event{}, err
	}
	if err := deleteEventTeams(ctx, a, tx, ev); err != nil {
		return Event{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM hack_events WHERE id = $1`, ev.ID); err != nil {
		return Event{}, err
	}
	return scanEvent(tx.QueryRowContext(ctx, `INSERT INTO hack_events (id, slug, name, created_at)
		VALUES ($1, $2, $3, $4) RETURNING `+eventFields, ev.ID, ev.Slug, name, ev.CreatedAt))
}

func deleteEventTeams(ctx context.Context, a *app.App, tx *sql.Tx, ev Event) error {
	ts, err := Teams(ctx, tx, ev.ID)
	if err != nil {
		return err
	}
	for _, t := range ts {
		if err := DeleteTeam(ctx, a, tx, t); err != nil {
			return err
		}
	}
	return nil
}

// teamsOfPerson is the platform teams the person is a member of.
func teamsOfPerson(ctx context.Context, q db.Q, personID string) ([]string, error) {
	return access.TeamsOf(ctx, q, personID)
}
