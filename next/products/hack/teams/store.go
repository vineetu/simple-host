package teams

// The two tables: hack_team_rules and hack_team_requests.

import (
	"context"
	"database/sql"
	"time"

	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// rules is the event's team settings (20 and on when never set).
func rules(ctx context.Context, q db.Q, eventID string) (core.TeamRule, error) {
	r := core.TeamRule{MaxTeamSize: 20, TeamFinding: true}
	err := q.QueryRowContext(ctx, `SELECT team_size_max, team_finding FROM hack_team_rules WHERE event_id = $1`, eventID).Scan(&r.MaxTeamSize, &r.TeamFinding)
	if err == sql.ErrNoRows {
		err = nil
	}
	return r, err
}

// The columns of hack_team_rules a setting stores.
const (
	colSize    = "team_size_max"
	colFinding = "team_finding"
)

func setRule(ctx context.Context, q db.Q, eventID, column string, v any) error {
	_, err := q.ExecContext(ctx, `INSERT INTO hack_team_rules (event_id, `+column+`) VALUES ($1, $2)
		ON CONFLICT (event_id) DO UPDATE SET `+column+` = EXCLUDED.`+column, eventID, v)
	return err
}

// The kinds of row in hack_team_requests.
const (
	kindLooking = "looking"
	kindRequest = "request"
	kindInvite  = "invite"
)

// request is one hack_team_requests row (TeamID "" for a looking mark).
type request struct {
	ID, EventID, PersonID, TeamID, Kind, Intro string
	CreatedAt                                  time.Time
}

const requestFields = `id, event_id, person_id, COALESCE(team_id::text, ''), kind, intro, created_at`

func scanRequests(rows *sql.Rows, err error) ([]request, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []request{}
	for rows.Next() {
		var v request
		if err := rows.Scan(&v.ID, &v.EventID, &v.PersonID, &v.TeamID, &v.Kind, &v.Intro, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// requests is every row of the event, oldest first.
func requests(ctx context.Context, q db.Q, eventID string) ([]request, error) {
	return scanRequests(q.QueryContext(ctx, `SELECT `+requestFields+` FROM hack_team_requests WHERE event_id = $1 ORDER BY created_at, id`, eventID))
}

// lockRequest is the event's row id, held for an answer.
func lockRequest(ctx context.Context, tx *sql.Tx, eventID, id string) (request, error) {
	rs, err := scanRequests(tx.QueryContext(ctx, `SELECT `+requestFields+` FROM hack_team_requests
		WHERE event_id = $1 AND id::text = $2 AND team_id IS NOT NULL FOR UPDATE`, eventID, id))
	if err == nil && len(rs) == 0 {
		err = errRequestGone
	}
	if err != nil {
		return request{}, err
	}
	return rs[0], nil
}

// offer is the waiting row of kind between the team and the person, if any.
func offer(ctx context.Context, q db.Q, teamID, personID, kind string) (request, bool, error) {
	rs, err := scanRequests(q.QueryContext(ctx, `SELECT `+requestFields+` FROM hack_team_requests
		WHERE team_id = $1 AND person_id = $2 AND kind = $3`, teamID, personID, kind))
	if err != nil || len(rs) == 0 {
		return request{}, false, err
	}
	return rs[0], true, nil
}

// addOffer records a request or an invite (the same one twice is one row).
func addOffer(ctx context.Context, tx *sql.Tx, ev core.Event, teamID, personID, kind string) (request, error) {
	if _, err := tx.ExecContext(ctx, `INSERT INTO hack_team_requests (event_id, person_id, team_id, kind) VALUES ($1, $2, $3, $4)
		ON CONFLICT (team_id, person_id) WHERE team_id IS NOT NULL DO NOTHING`, ev.ID, personID, teamID, kind); err != nil {
		return request{}, err
	}
	rs, err := scanRequests(tx.QueryContext(ctx, `SELECT `+requestFields+` FROM hack_team_requests WHERE team_id = $1 AND person_id = $2`, teamID, personID))
	if err == nil && len(rs) == 0 {
		err = errRequestGone
	}
	if err != nil {
		return request{}, err
	}
	return rs[0], nil
}

func deleteRequest(ctx context.Context, q db.Q, id string) error {
	_, err := q.ExecContext(ctx, `DELETE FROM hack_team_requests WHERE id::text = $1`, id)
	return err
}

// clearPerson removes the person's looking mark, requests and invites in
// the event (they joined a team).
func clearPerson(ctx context.Context, q db.Q, eventID, personID string) error {
	_, err := q.ExecContext(ctx, `DELETE FROM hack_team_requests WHERE event_id = $1 AND person_id = $2`, eventID, personID)
	return err
}

// setLooking marks the person looking with intro ("" stops: removes it).
func setLooking(ctx context.Context, q db.Q, eventID, personID string, on bool, intro string) error {
	if !on {
		_, err := q.ExecContext(ctx, `DELETE FROM hack_team_requests WHERE event_id = $1 AND person_id = $2 AND team_id IS NULL`, eventID, personID)
		return err
	}
	_, err := q.ExecContext(ctx, `INSERT INTO hack_team_requests (event_id, person_id, kind, intro) VALUES ($1, $2, 'looking', $3)
		ON CONFLICT (event_id, person_id) WHERE team_id IS NULL DO UPDATE SET intro = EXCLUDED.intro`, eventID, personID, intro)
	return err
}
