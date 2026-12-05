package core

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/hackteams"
)

// Team is one Hack team (hack_teams). Its id is its platform team's id, its
// participants are that team's members (TeamMembers), and its site is the
// platform site that team owns, named Slug, at <slug>--<event>.
type Team struct {
	ID, EventID, Slug, Name string
	Note, Track             string
	Locked                  bool
	OwnDeadline             sql.NullTime // extra time for this team
	LinkCode                string
	SiteTakenDownAt         sql.NullTime
	SiteTakenDownReason     string
	CreatedAt               time.Time
}

// Deadline is the team's deadline: its own when an organiser set one, else
// the event's (none while neither is set).
func (t Team) Deadline(ev Event) sql.NullTime {
	if t.OwnDeadline.Valid {
		return t.OwnDeadline
	}
	return ev.Deadline
}

// Closed: the team's site and entry take no more changes. Before Building
// nothing is open yet; from Judging on every team is closed, extra time
// included (R2); in Building the team's deadline decides.
func (t Team) Closed(ev Event, now time.Time) bool {
	switch {
	case ev.Stage == Draft || ev.Stage == Open || hackevents.SubmissionsClosedStage(ev.Stage):
		return true
	}
	d := t.Deadline(ev)
	return d.Valid && !now.Before(d.Time)
}

// PastDeadline: the team's deadline has passed, or the stage closed every
// team (Judging and later). Membership freezes for teammates then, and a
// team left empty is kept.
func (t Team) PastDeadline(ev Event, now time.Time) bool {
	if hackevents.SubmissionsClosedStage(ev.Stage) {
		return true
	}
	d := t.Deadline(ev)
	return d.Valid && !now.Before(d.Time)
}

const teamFields = `id, event_id, slug, name, note, track, locked, deadline, link_code, site_taken_down_at, site_taken_down_reason, created_at`

func scanTeam(row interface{ Scan(...any) error }) (Team, error) {
	var t Team
	err := row.Scan(&t.ID, &t.EventID, &t.Slug, &t.Name, &t.Note, &t.Track, &t.Locked, &t.OwnDeadline, &t.LinkCode,
		&t.SiteTakenDownAt, &t.SiteTakenDownReason, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return t, ErrTeamNotFound
	}
	return t, err
}

func teams(ctx context.Context, q db.Q, where string, args ...any) ([]Team, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+teamFields+` FROM hack_teams WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Team
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TeamBySlug is the event's team with that slug.
func TeamBySlug(ctx context.Context, q db.Q, eventID, slug string) (Team, error) {
	return scanTeam(q.QueryRowContext(ctx, `SELECT `+teamFields+` FROM hack_teams WHERE event_id = $1 AND slug = $2`, eventID, strings.ToLower(slug)))
}

// TeamByID is a team by id.
func TeamByID(ctx context.Context, q db.Q, id string) (Team, error) {
	return scanTeam(q.QueryRowContext(ctx, `SELECT `+teamFields+` FROM hack_teams WHERE id::text = $1`, id))
}

// TeamByCode is the team its team link's code opens.
func TeamByCode(ctx context.Context, q db.Q, code string) (Team, error) {
	return scanTeam(q.QueryRowContext(ctx, `SELECT `+teamFields+` FROM hack_teams WHERE link_code = $1`, hackevents.NormalizeCode(code)))
}

// Teams is every team of the event, oldest first.
func Teams(ctx context.Context, q db.Q, eventID string) ([]Team, error) {
	return teams(ctx, q, `event_id = $1 ORDER BY created_at, slug`, eventID)
}

// TeamOf is the person's team in the event; ErrTeamNotFound when none.
func TeamOf(ctx context.Context, q db.Q, eventID, personID string) (Team, error) {
	in, err := access.TeamsOf(ctx, q, personID)
	if err != nil {
		return Team{}, err
	}
	return scanTeam(q.QueryRowContext(ctx, `SELECT `+teamFields+` FROM hack_teams WHERE event_id = $1 AND id = ANY($2::uuid[])`, eventID, pq.Array(in)))
}

// TeamMembers is the ids of the team's participants, first joined first.
func TeamMembers(ctx context.Context, q db.Q, teamID string) ([]string, error) {
	return access.Members(ctx, q, teamID)
}

// NewLinkCode is a fresh team or sign-up link code.
func NewLinkCode() string {
	c, err := hackevents.RandomCode(10)
	if err != nil {
		panic(err) // the system's randomness failed
	}
	return c
}

// NewTeam is what a team starts with. CreatorID "" makes an empty team (an
// organiser's); otherwise the creator joins it at once, as JoinTeam.
type NewTeam struct {
	Slug, Name, Note, CreatorID string
}

var errTeamSlug = web.Refuse(http.StatusBadRequest, "bad_team_name", "Use a team name of letters and digits; its address name must be free in this event.")

// CreateTeam makes the team in tx: its platform team, its row with a fresh
// link code, and (with a creator) its first member.
func CreateTeam(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, n NewTeam) (Team, error) {
	n.Slug = strings.ToLower(strings.TrimSpace(n.Slug))
	if n.Slug == "" {
		n.Slug = hackteams.DeriveTeamSlug(n.Name, hackteams.MaxTeamSlugLen(ev.Slug))
	}
	if !hackteams.ValidSlug(n.Slug, hackteams.MaxTeamSlugLen(ev.Slug)) || hackevents.ReservedTeam(n.Slug) || strings.TrimSpace(n.Name) == "" {
		return Team{}, errTeamSlug
	}
	if _, err := TeamBySlug(ctx, tx, ev.ID, n.Slug); err == nil {
		return Team{}, web.Refuse(http.StatusConflict, "team_name_taken", "Another team in this event has that name. Pick another one.")
	} else if !errors.Is(err, ErrTeamNotFound) {
		return Team{}, err
	}
	id, err := access.NewTeam(ctx, tx, n.Name)
	if err != nil {
		return Team{}, err
	}
	t, err := scanTeam(tx.QueryRowContext(ctx, `INSERT INTO hack_teams (id, event_id, slug, name, note, link_code)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+teamFields, id, ev.ID, n.Slug, strings.TrimSpace(n.Name), strings.TrimSpace(n.Note), NewLinkCode()))
	if err != nil || n.CreatorID == "" {
		return t, err
	}
	return t, JoinTeam(ctx, a, tx, t, n.CreatorID, false)
}

// TeamChange is the team fields a change may set (nil: unchanged). The
// team's own deadline has its own function, SetTeamDeadline.
type TeamChange struct {
	Name, Note, Track, LinkCode *string
	Locked                      *bool
}

// UpdateTeam sets ch on the team and answers it as it is after.
func UpdateTeam(ctx context.Context, tx *sql.Tx, t Team, ch TeamChange) (Team, error) {
	if ch.Name != nil && strings.TrimSpace(*ch.Name) == "" {
		return t, web.Refuse(http.StatusBadRequest, "bad_team_name", "Give the team a name.")
	}
	return scanTeam(tx.QueryRowContext(ctx, `UPDATE hack_teams SET name = COALESCE($2, name), note = COALESCE($3, note),
		track = COALESCE($4, track), link_code = COALESCE($5, link_code), locked = COALESCE($6, locked)
		WHERE id = $1 RETURNING `+teamFields, t.ID, trimmed(ch.Name), trimmed(ch.Note), ch.Track, ch.LinkCode, ch.Locked))
}

func trimmed(s *string) any {
	if s == nil {
		return nil
	}
	return strings.TrimSpace(*s)
}

// SetTeamDeadline gives one team its own deadline (extra time; invalid: the
// event's again) and emits DeadlineMoved for that team.
func SetTeamDeadline(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, t Team, at sql.NullTime) (Team, error) {
	if ev.Ended() {
		return t, ErrEnded
	}
	after, err := scanTeam(tx.QueryRowContext(ctx, `UPDATE hack_teams SET deadline = $2 WHERE id = $1 RETURNING `+teamFields, t.ID, at))
	if err != nil {
		return t, err
	}
	return after, DeadlineMoved.Emit(ctx, a, tx, DeadlineMove{Event: ev, Team: &after, Before: t.Deadline(ev)})
}

// The ways into a team that are refused.
var (
	errJoinStage = web.Refuse(http.StatusConflict, "teams_closed", "Teams form while sign-up is open and during Building, before the deadline.")
	errLocked    = web.Refuse(http.StatusConflict, "team_locked", "This team is locked. Ask a teammate to unlock it.")
	errFull      = web.Refuse(http.StatusConflict, "team_full", "This team is full. Ask an organiser, or join another team.")
	errOtherTeam = web.Refuse(http.StatusConflict, "already_in_team", "You are on another team in this event. Leave it first.")
	errNotIn     = web.Refuse(http.StatusForbidden, "not_participant", "Only participants the organisers let in can be on a team.")
)

// JoinTeam puts a participant on the team in tx, after Hack's checks: the
// person is a participant who is in; they are on no other team of the event
// (their member row is held, so this holds under races); and, unless an
// organiser places them (byOrganiser), the stage is Sign-up open or
// Building before the team's deadline, the team is not locked and not full.
// The person's yes in Simple Hack is the consent, so no platform invitation
// is sent. TeamJoined follows (teams clears their other requests).
func JoinTeam(ctx context.Context, a *app.App, tx *sql.Tx, t Team, personID string, byOrganiser bool) error {
	ev, err := LockEvent(ctx, tx, t.EventID)
	if err != nil {
		return err
	}
	m, err := lockMember(ctx, tx, ev.ID, personID)
	if errors.Is(err, ErrNotMember) || err == nil && (m.Role != Participant || !m.In()) {
		return errNotIn
	}
	if err != nil {
		return err
	}
	if have, err := TeamOf(ctx, tx, ev.ID, personID); err == nil {
		if have.ID == t.ID {
			return nil
		}
		return errOtherTeam
	} else if !errors.Is(err, ErrTeamNotFound) {
		return err
	}
	if !byOrganiser {
		if ev.Stage != Open && ev.Stage != Building || t.PastDeadline(ev, Now()) {
			return errJoinStage
		}
		if t.Locked {
			return errLocked
		}
		rules, err := TeamRules.Get(ctx, a, tx, ev.ID)
		if err != nil {
			return err
		}
		members, err := TeamMembers(ctx, tx, t.ID)
		if err != nil {
			return err
		}
		if rules.MaxTeamSize > 0 && len(members) >= rules.MaxTeamSize {
			return errFull
		}
	}
	if err := access.AddMember(ctx, tx, t.ID, personID); err != nil {
		return err
	}
	return TeamJoined.Emit(ctx, a, tx, TeamPerson{Event: ev, Team: t, PersonID: personID})
}

// LeaveTeam takes the person off the team in tx, and answers whether the
// team was deleted. A team left empty before its deadline is deleted with
// its entry and site (DeleteTeam); after it the team is kept, with nobody on
// it, since it was judged (card 5). Who may take whom off is the caller's
// rule (teams: teammates until the deadline, organisers always).
func LeaveTeam(ctx context.Context, a *app.App, tx *sql.Tx, t Team, personID string) (bool, error) {
	ev, err := LockEvent(ctx, tx, t.EventID)
	if err != nil {
		return false, err
	}
	members, err := TeamMembers(ctx, tx, t.ID)
	if err != nil {
		return false, err
	}
	if !slices.Contains(members, personID) {
		return false, ErrNotMember
	}
	if err := revokeTeamMembership(ctx, a, tx, TeamPerson{Event: ev, Team: t, PersonID: personID}); err != nil {
		return false, err
	}
	if len(members) > 1 || t.PastDeadline(ev, Now()) {
		return false, nil
	}
	return true, DeleteTeam(ctx, a, tx, t)
}

// revokeTeamMembership removes the grant used by the platform and retires
// its dependent subscriptions, including when the roster is kept for history.
func revokeTeamMembership(ctx context.Context, a *app.App, tx *sql.Tx, m TeamPerson) error {
	if err := access.RemoveMemberAllowEmpty(ctx, tx, m.Team.ID, m.PersonID); err != nil {
		return err
	}
	return TeamLeft.Emit(ctx, a, tx, m)
}

// DeleteTeam removes the team: TeamDeleted first (sites bins the team's
// site), then its platform team, which takes its rows and membership.
func DeleteTeam(ctx context.Context, a *app.App, tx *sql.Tx, t Team) error {
	ev, err := EventByID(ctx, tx, t.EventID)
	if err != nil {
		return err
	}
	if err := TeamDeleted.Emit(ctx, a, tx, TeamGone{Event: ev, Team: t}); err != nil {
		return err
	}
	if err := access.Remove(ctx, tx, t.ID); err != nil {
		return err
	}
	a.Sites.Forget("")
	return nil
}

// TakeDownTeamSite takes the team's site down with a reason (an organiser,
// for bad content), or restores it (on false).
func TakeDownTeamSite(ctx context.Context, a *app.App, tx *sql.Tx, t Team, on bool, reason string) (Team, error) {
	var at any
	if on {
		at = Now()
	} else {
		reason = ""
	}
	after, err := scanTeam(tx.QueryRowContext(ctx, `UPDATE hack_teams SET site_taken_down_at = $2, site_taken_down_reason = $3
		WHERE id = $1 RETURNING `+teamFields, t.ID, at, strings.TrimSpace(reason)))
	if err == nil {
		a.Sites.Forget("")
	}
	return after, err
}
