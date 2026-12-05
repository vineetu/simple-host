package core

import (
	"cmp"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"slices"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/db"
)

//go:embed upgrades/002/schema.sql
var formerTeammatesSQL string

// FormerTeammates moves grants left behind by previous versions to the judged roster.
var FormerTeammates = app.ProductStep{SQL: formerTeammatesSQL, After: migrateFormerTeammates}

func migrateFormerTeammates(ctx context.Context, a *app.App, tx *sql.Tx) error {
	all, err := teams(ctx, tx, "true")
	if err != nil {
		return err
	}
	for _, team := range all {
		members, err := access.MembersJoined(ctx, tx, team.ID)
		if err != nil {
			return err
		}
		for _, person := range members {
			m, err := MemberOf(ctx, tx, team.EventID, person.ID)
			if err != nil && !errors.Is(err, ErrNotMember) {
				return err
			}
			if m.Role == Participant && m.In() {
				continue
			}
			ev, err := EventByID(ctx, tx, team.EventID)
			if err != nil {
				return err
			}
			if err := retireTeammate(ctx, a, tx, ev, team, person); err != nil {
				return err
			}
		}
	}
	return nil
}

// KeepJudgedTeammate keeps their original place on the roster and revokes the
// platform membership that grants authority on every origin, in the same transaction.
func KeepJudgedTeammate(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, team Team, personID string) error {
	members, err := access.MembersJoined(ctx, tx, team.ID)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.ID == personID {
			return retireTeammate(ctx, a, tx, ev, team, m)
		}
	}
	return nil
}

func retireTeammate(ctx context.Context, a *app.App, tx *sql.Tx, ev Event, team Team, m access.Member) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO hack_former_teammates(team_id,person_id,joined_at)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, team.ID, m.ID, m.Joined)
	if err != nil {
		return err
	}
	return revokeTeamMembership(ctx, a, tx, TeamPerson{Event: ev, Team: team, PersonID: m.ID})
}

// JudgedRoster includes former teammates for display, in original join order.
func JudgedRoster(ctx context.Context, q db.Q, teamID string) ([]string, error) {
	members, err := access.MembersJoined(ctx, q, teamID)
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT person_id, joined_at FROM hack_former_teammates WHERE team_id=$1`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m access.Member
		if err := rows.Scan(&m.ID, &m.Joined); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	slices.SortFunc(members, func(a, b access.Member) int {
		return cmp.Or(a.Joined.Compare(b.Joined), cmp.Compare(a.ID, b.ID))
	})
	var ids []string
	seen := map[string]bool{}
	for _, m := range members {
		if !seen[m.ID] {
			ids = append(ids, m.ID)
			seen[m.ID] = true
		}
	}
	return ids, rows.Err()
}
