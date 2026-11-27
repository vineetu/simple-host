package results

// This package's tables: hack_results (the switch, the view, the snapshot)
// and hack_votes. Other packages read them only through results' facts.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"simplehost/core/db"
)

// setup is the event's hack_results row (defaults when there is none).
type setup struct {
	Voting                                 bool
	FullRanking, ShowTotals, EntriesPublic bool
	Snapshot                               snapshot
	Comments                               map[string][]string // team id: the judges' comments
	PublishedAt                            sql.NullTime
}

func (s setup) published() bool { return s.PublishedAt.Valid }

func setupOf(ctx context.Context, q db.Q, eventID string) (setup, error) {
	var s setup
	var snap, comments []byte
	err := q.QueryRowContext(ctx, `SELECT voting, full_ranking, show_totals, entries_public, snapshot, comments, published_at
		FROM hack_results WHERE event_id = $1`, eventID).Scan(&s.Voting, &s.FullRanking, &s.ShowTotals, &s.EntriesPublic,
		&snap, &comments, &s.PublishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, nil
	}
	if err == nil && snap != nil {
		err = json.Unmarshal(snap, &s.Snapshot)
	}
	if err == nil && comments != nil {
		err = json.Unmarshal(comments, &s.Comments)
	}
	return s, err
}

// ensure makes the event's row with its defaults, when it has none.
func ensure(ctx context.Context, tx *sql.Tx, eventID string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO hack_results (event_id) VALUES ($1) ON CONFLICT DO NOTHING`, eventID)
	return err
}

func setVoting(ctx context.Context, tx *sql.Tx, eventID string, on bool) error {
	err := ensure(ctx, tx, eventID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE hack_results SET voting = $2 WHERE event_id = $1`, eventID, on)
	}
	return err
}

// view is what the public sees; a nil field stays as it is.
type view struct {
	FullRanking   *bool `json:"full_ranking"`
	ShowTotals    *bool `json:"show_totals"`
	EntriesPublic *bool `json:"entries_public"`
}

func setView(ctx context.Context, tx *sql.Tx, eventID string, v view) error {
	err := ensure(ctx, tx, eventID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE hack_results SET full_ranking = COALESCE($2, full_ranking),
			show_totals = COALESCE($3, show_totals), entries_public = COALESCE($4, entries_public) WHERE event_id = $1`,
			eventID, v.FullRanking, v.ShowTotals, v.EntriesPublic)
	}
	return err
}

// setPublished saves the snapshot and the comments, published at.
func setPublished(ctx context.Context, tx *sql.Tx, eventID string, snap snapshot, comments map[string][]string, at time.Time) error {
	s, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	c, err := json.Marshal(comments)
	if err != nil {
		return err
	}
	if err = ensure(ctx, tx, eventID); err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE hack_results SET snapshot = $2, comments = $3, published_at = $4 WHERE event_id = $1`,
			eventID, s, c, at)
	}
	return err
}

// castVote records (or replaces) the person's vote; changed when they had
// voted for another team before.
func castVote(ctx context.Context, tx *sql.Tx, eventID, personID, teamID string) (bool, error) {
	before, err := voteOf(ctx, tx, eventID, personID)
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO hack_votes (event_id, person_id, team_id) VALUES ($1, $2, $3)
		ON CONFLICT (event_id, person_id) DO UPDATE SET team_id = EXCLUDED.team_id, voted_at = now()`, eventID, personID, teamID)
	return before != "" && before != teamID, err
}

// voteOf is the team id the person voted for ("" for none).
func voteOf(ctx context.Context, q db.Q, eventID, personID string) (string, error) {
	var team string
	err := q.QueryRowContext(ctx, `SELECT team_id FROM hack_votes WHERE event_id = $1 AND person_id = $2`, eventID, personID).Scan(&team)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return team, err
}

// voteCounts is each team's number of votes, by team id.
func voteCounts(ctx context.Context, q db.Q, eventID string) (map[string]int, error) {
	rows, err := q.QueryContext(ctx, `SELECT team_id, count(*) FROM hack_votes WHERE event_id = $1 GROUP BY team_id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var team string
		var n int
		if err := rows.Scan(&team, &n); err != nil {
			return nil, err
		}
		out[team] = n
	}
	return out, rows.Err()
}
