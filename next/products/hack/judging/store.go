package judging

// This package's tables: the settings row, the rubric, the scores, the
// assignments, the panels and the conflicts. Other packages read them only
// through judging's facts.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"

	"simplehost/core/db"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

// The two modes (card 10) and the two ways to combine judges (card 9).
const (
	modeEvery    = "every"
	modeAssigned = "assigned"
	scoreRaw     = "raw"
	scoreEvenOut = "normalised"
)

func key(judgeID, teamID string) string { return hackentries.JudgeTeamKey(judgeID, teamID) }

// setup is the event's hack_judging row.
type setup struct {
	Mode            string
	JudgesPerTeam   int
	ScoreMode       string
	TieCriterionID  string
	OrganiserJudges []string
	ClosesAt        sql.NullTime
}

// settingsOf is the event's row, made with the default rubric the first
// time anyone reads or sets the event's judging.
func settingsOf(ctx context.Context, q db.Q, eventID string) (setup, error) {
	var s setup
	var tie sql.NullString
	read := func() error {
		return q.QueryRowContext(ctx, `SELECT mode, judges_per_team, score_mode, tie_criterion_id, organiser_judges, closes_at
			FROM hack_judging WHERE event_id = $1`, eventID).Scan(&s.Mode, &s.JudgesPerTeam, &s.ScoreMode, &tie,
			pq.Array(&s.OrganiserJudges), &s.ClosesAt)
	}
	err := read()
	if errors.Is(err, sql.ErrNoRows) {
		if err = ensure(ctx, q, eventID); err == nil {
			err = read()
		}
	}
	s.TieCriterionID = tie.String
	if s.OrganiserJudges == nil {
		s.OrganiserJudges = []string{}
	}
	return s, err
}

// ensure makes the event's row and, with it, the default rubric (one
// statement, so a second caller finds both or neither).
func ensure(ctx context.Context, q db.Q, eventID string) error {
	var names, descs []string
	var weights, maxes []int64
	for _, c := range hackentries.DefaultEventRubric() {
		names, descs = append(names, c.Name), append(descs, c.Description)
		weights, maxes = append(weights, int64(c.Weight)), append(maxes, int64(c.MaxPoints))
	}
	_, err := q.ExecContext(ctx, `WITH made AS (INSERT INTO hack_judging (event_id) VALUES ($1) ON CONFLICT DO NOTHING RETURNING event_id)
		INSERT INTO hack_criteria (event_id, position, name, description, weight, max_points)
		SELECT made.event_id, d.n - 1, d.name, d.description, d.weight, d.max_points
		  FROM made, unnest($2::text[], $3::text[], $4::int[], $5::int[]) WITH ORDINALITY AS d(name, description, weight, max_points, n)`,
		eventID, pq.Array(names), pq.Array(descs), pq.Array(weights), pq.Array(maxes))
	return err
}

// saveSetup writes the row as s.
func saveSetup(ctx context.Context, q db.Q, eventID string, s setup) error {
	_, err := q.ExecContext(ctx, `UPDATE hack_judging SET mode = $2, judges_per_team = $3, score_mode = $4,
		tie_criterion_id = NULLIF($5, '')::uuid, organiser_judges = COALESCE($6::uuid[], '{}'), closes_at = $7 WHERE event_id = $1`,
		eventID, s.Mode, s.JudgesPerTeam, s.ScoreMode, s.TieCriterionID, pq.Array(s.OrganiserJudges), s.ClosesAt)
	return err
}

// rubricOf is the event's criteria, by position.
func rubricOf(ctx context.Context, q db.Q, eventID string) ([]model.RubricCriterion, error) {
	if _, err := settingsOf(ctx, q, eventID); err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, position, name, description, weight, max_points FROM hack_criteria
		WHERE event_id = $1 ORDER BY position, id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.RubricCriterion{}
	for rows.Next() {
		var c model.RubricCriterion
		if err := rows.Scan(&c.ID, &c.Position, &c.Name, &c.Description, &c.Weight, &c.MaxPoints); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// replaceRubric writes items in order: an item with an id keeps that
// criterion (its points above the new top go), one without is new, and the
// criteria left out go, with their points.
func replaceRubric(ctx context.Context, tx *sql.Tx, eventID string, existing, items []model.RubricCriterion) error {
	kept := map[string]bool{}
	for i, c := range items {
		var err error
		if c.ID == "" {
			_, err = tx.ExecContext(ctx, `INSERT INTO hack_criteria (event_id, position, name, description, weight, max_points)
				VALUES ($1, $2, $3, $4, $5, $6)`, eventID, i, c.Name, c.Description, c.Weight, c.MaxPoints)
		} else {
			kept[c.ID] = true
			if _, err = tx.ExecContext(ctx, `UPDATE hack_scores SET points = points - $2::text, updated_at = now()
				WHERE event_id = $1 AND (points->>$2::text)::int > $3`, eventID, c.ID, c.MaxPoints); err == nil {
				_, err = tx.ExecContext(ctx, `UPDATE hack_criteria SET position = $3, name = $4, description = $5, weight = $6, max_points = $7
					WHERE event_id = $1 AND id = $2`, eventID, c.ID, i, c.Name, c.Description, c.Weight, c.MaxPoints)
			}
		}
		if err != nil {
			return err
		}
	}
	for _, c := range existing {
		if kept[c.ID] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE hack_scores SET points = points - $2::text, updated_at = now()
			WHERE event_id = $1 AND points ? $2::text`, eventID, c.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM hack_criteria WHERE event_id = $1 AND id = $2`, eventID, c.ID); err != nil {
			return err
		}
	}
	return nil
}

// score is one judge's score for one team.
type score struct {
	JudgeID, TeamID string
	Points          map[string]int // criterion id: whole points
	Comment         string
	UpdatedAt       time.Time
}

// scoresOf is the event's scores (judgeID "" for every judge's), oldest
// change first.
func scoresOf(ctx context.Context, q db.Q, eventID, judgeID string) ([]score, error) {
	rows, err := q.QueryContext(ctx, `SELECT judge_id, team_id, points, comment, updated_at FROM hack_scores
		WHERE event_id = $1 AND ($2 = '' OR judge_id::text = $2) ORDER BY updated_at, judge_id, team_id`, eventID, judgeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []score{}
	for rows.Next() {
		var s score
		var raw []byte
		if err := rows.Scan(&s.JudgeID, &s.TeamID, &raw, &s.Comment, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &s.Points); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// saveScore merges points into the judge's score for the team and, when
// comment is set, replaces its comment.
func saveScore(ctx context.Context, tx *sql.Tx, eventID, judgeID, teamID string, points map[string]int, comment *string) error {
	raw, err := json.Marshal(points)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO hack_scores (event_id, judge_id, team_id, points, comment) VALUES ($1, $2, $3, $4, COALESCE($5, ''))
		ON CONFLICT (judge_id, team_id) DO UPDATE SET points = hack_scores.points || EXCLUDED.points,
		comment = COALESCE($5, hack_scores.comment), updated_at = now()`, eventID, judgeID, teamID, raw, comment)
	return err
}

// pairs reads (a, b) rows.
func pairs(ctx context.Context, q db.Q, query string, args ...any) ([][2]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := [][2]string{}
	for rows.Next() {
		var p [2]string
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// assignmentsOf is the grid: (judge, team) pairs.
func assignmentsOf(ctx context.Context, q db.Q, eventID string) ([][2]string, error) {
	return pairs(ctx, q, `SELECT judge_id, team_id FROM hack_assignments WHERE event_id = $1 ORDER BY team_id, judge_id`, eventID)
}

// panelsOf is the panels: (track, judge) pairs.
func panelsOf(ctx context.Context, q db.Q, eventID string) ([][2]string, error) {
	return pairs(ctx, q, `SELECT track, judge_id FROM hack_panels WHERE event_id = $1 ORDER BY track, judge_id`, eventID)
}

// replacePairs replaces the event's rows of table (hack_assignments: judge,
// team; hack_panels: track, judge) with list.
func replacePairs(ctx context.Context, tx *sql.Tx, table, cols, eventID string, list [][2]string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE event_id = $1`, eventID); err != nil {
		return err
	}
	for _, p := range list {
		if _, err := tx.ExecContext(ctx, `INSERT INTO `+table+` (event_id, `+cols+`) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			eventID, p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}

// conflict is one hack_conflicts row.
type conflict struct {
	JudgeID, TeamID, DeclaredBy string
}

// conflictsOf is the event's conflicts, oldest first.
func conflictsOf(ctx context.Context, q db.Q, eventID string) ([]conflict, error) {
	rows, err := q.QueryContext(ctx, `SELECT judge_id, team_id, declared_by FROM hack_conflicts WHERE event_id = $1
		ORDER BY created_at, judge_id, team_id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []conflict{}
	for rows.Next() {
		var c conflict
		if err := rows.Scan(&c.JudgeID, &c.TeamID, &c.DeclaredBy); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// declare records the conflict and takes the pair off the grid: a
// conflicted judge is never assigned the team.
func declare(ctx context.Context, tx *sql.Tx, eventID, judgeID, teamID, by string) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO hack_conflicts (event_id, judge_id, team_id, declared_by) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, eventID, judgeID, teamID, by); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM hack_assignments WHERE event_id = $1 AND judge_id = $2 AND team_id = $3`, eventID, judgeID, teamID)
	return err
}

// undeclare removes the conflict.
func undeclare(ctx context.Context, tx *sql.Tx, eventID, judgeID, teamID string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM hack_conflicts WHERE event_id = $1 AND judge_id = $2 AND team_id = $3`, eventID, judgeID, teamID)
	return err
}
