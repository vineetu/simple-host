package access

import (
	"context"
	"errors"
	"time"

	"simplehost/core/db"
)

// Team membership for Go callers: a product that keeps its own teams (no
// invitations, no handle) changes and reads team_members only through these,
// inside its own transaction. team_members stays the one record of who is in
// a team.

// ErrNotTeam: AddMember was given an id that is not a team's.
var ErrNotTeam = errors.New("not a team")

// ErrLastMember: RemoveMember would leave the team with nobody in it. The
// product decides what happens to the team instead.
var ErrLastMember = errors.New("the last member of a team")

// AddMember puts person in team (nothing when they are in it already). The
// team must be a team: a member acts for it (ActsFor).
func AddMember(ctx context.Context, q db.Q, teamID, personID string) error {
	res, err := q.ExecContext(ctx, `INSERT INTO team_members (team_id, person_id)
		SELECT id, $2 FROM people WHERE id = $1 AND is_team ON CONFLICT DO NOTHING`, teamID, personID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var team bool
		if err := q.QueryRowContext(ctx, `SELECT is_team FROM people WHERE id = $1`, teamID).Scan(&team); err != nil || !team {
			return ErrNotTeam
		}
	}
	return nil
}

// RemoveMember takes person out of team (nothing when they are not in it),
// never the last member.
func RemoveMember(ctx context.Context, q db.Q, teamID, personID string) error {
	res, err := q.ExecContext(ctx, `DELETE FROM team_members WHERE team_id = $1 AND person_id = $2
		AND EXISTS (SELECT 1 FROM team_members o WHERE o.team_id = $1 AND o.person_id <> $2)`, teamID, personID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var in bool
		if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM team_members WHERE team_id = $1 AND person_id = $2)`, teamID, personID).Scan(&in); err != nil {
			return err
		}
		if in {
			return ErrLastMember
		}
	}
	return nil
}

// RemoveMemberAllowEmpty is RemoveMember for a product that keeps a team, and
// its sites, after its last member leaves: it takes the last member too. The
// team stays with nobody in it until the product adds someone (AddMember) or
// removes it.
func RemoveMemberAllowEmpty(ctx context.Context, q db.Q, teamID, personID string) error {
	_, err := q.ExecContext(ctx, `DELETE FROM team_members WHERE team_id = $1 AND person_id = $2`, teamID, personID)
	return err
}

// Members is the ids of a team's members, first joined first.
func Members(ctx context.Context, q db.Q, teamID string) ([]string, error) {
	ms, err := MembersJoined(ctx, q, teamID)
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out, err
}

// Member is one member of a team and when they joined it.
type Member struct {
	ID     string
	Joined time.Time
}

// MembersJoined is Members with each member's join time.
func MembersJoined(ctx context.Context, q db.Q, teamID string) ([]Member, error) {
	rows, err := q.QueryContext(ctx, `SELECT person_id, joined_at FROM team_members WHERE team_id = $1 ORDER BY joined_at, person_id`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Joined); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// TeamsOf is the ids of the teams a person is in, first joined first.
func TeamsOf(ctx context.Context, q db.Q, personID string) ([]string, error) {
	return ids(ctx, q, `SELECT team_id FROM team_members WHERE person_id = $1 ORDER BY joined_at, team_id`, personID)
}

func ids(ctx context.Context, q db.Q, query, arg string) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
