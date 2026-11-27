package access

import (
	"context"

	"simplehost/core/db"
)

// Team membership for Go callers: a product that keeps its own teams (no
// invitations, no handle) changes and reads team_members only through these,
// inside its own transaction. team_members stays the one record of who is in
// a team.

// AddMember puts person in team (nothing when they are in it already).
func AddMember(ctx context.Context, q db.Q, teamID, personID string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO team_members (team_id, person_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, teamID, personID)
	return err
}

// RemoveMember takes person out of team (nothing when they are not in it).
func RemoveMember(ctx context.Context, q db.Q, teamID, personID string) error {
	_, err := q.ExecContext(ctx, `DELETE FROM team_members WHERE team_id = $1 AND person_id = $2`, teamID, personID)
	return err
}

// Members is the ids of a team's members, first joined first.
func Members(ctx context.Context, q db.Q, teamID string) ([]string, error) {
	return ids(ctx, q, `SELECT person_id FROM team_members WHERE team_id = $1 ORDER BY joined_at, person_id`, teamID)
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
