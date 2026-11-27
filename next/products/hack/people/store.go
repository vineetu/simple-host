package people

// The two tables: hack_signup (an event's sign-up settings and codes) and
// hack_answers (a person's sign-up).

import (
	"context"
	"database/sql"
	"encoding/json"

	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/model"
)

// signup is the event's sign-up settings, made with fresh codes the first
// time they are read.
func signup(ctx context.Context, q db.Q, eventID string) (core.Signup, error) {
	s, err := loadSignup(ctx, q, eventID)
	if err != sql.ErrNoRows {
		return s, err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO hack_signup (event_id, join_code, judge_code) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		eventID, core.NewLinkCode(), core.NewLinkCode()); err != nil {
		return s, err
	}
	return loadSignup(ctx, q, eventID)
}

func loadSignup(ctx context.Context, q db.Q, eventID string) (core.Signup, error) {
	var s core.Signup
	var raw []byte
	err := q.QueryRowContext(ctx, `SELECT questions, approval_required, accept_new_people, listed, join_code, judge_code
		FROM hack_signup WHERE event_id = $1`, eventID).Scan(&raw, &s.Approval, &s.AcceptNewPeople, &s.Listed, &s.JoinCode, &s.JudgeCode)
	if err != nil {
		return s, err
	}
	s.Questions = []model.SignupQuestion{}
	return s, json.Unmarshal(raw, &s.Questions)
}

// The columns of hack_signup a change sets.
const (
	colQuestions = "questions"
	colApproval  = "approval_required"
	colAccept    = "accept_new_people"
	colListed    = "listed"
	colJoin      = "join_code"
	colJudge     = "judge_code"
)

// set stores one sign-up setting (column is one of the constants above).
func set(ctx context.Context, q db.Q, eventID, column string, v any) error {
	if _, err := signup(ctx, q, eventID); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, `UPDATE hack_signup SET `+column+` = $2 WHERE event_id = $1`, eventID, v)
	return err
}

// eventOfCode is the event a join or judge code (column colJoin or
// colJudge) opens: core.ErrEventNotFound when none.
func eventOfCode(ctx context.Context, q db.Q, column, code string) (core.Event, error) {
	var id string
	err := q.QueryRowContext(ctx, `SELECT event_id FROM hack_signup WHERE `+column+` = $1`, hackevents.NormalizeCode(code)).Scan(&id)
	if err == sql.ErrNoRows {
		return core.Event{}, core.ErrEventNotFound
	}
	if err != nil {
		return core.Event{}, err
	}
	return core.EventByID(ctx, q, id)
}

// listedEvents is the ids of the events whose organisers listed them.
func listedEvents(ctx context.Context, q db.Q) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT event_id FROM hack_signup WHERE listed`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// saveAnswers records the person's sign-up (their member row exists).
func saveAnswers(ctx context.Context, tx *sql.Tx, eventID, personID string, answers []model.SignupAnswer) error {
	raw, err := json.Marshal(answers)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO hack_answers (event_id, person_id, answers) VALUES ($1, $2, $3)
			ON CONFLICT (event_id, person_id) DO UPDATE SET answers = EXCLUDED.answers, accepted_at = now()`, eventID, personID, string(raw))
	}
	return err
}

// decided records who decided on the person.
func decided(ctx context.Context, tx *sql.Tx, eventID, personID, by string) error {
	_, err := tx.ExecContext(ctx, `UPDATE hack_answers SET decided_by = $3, decided_at = now() WHERE event_id = $1 AND person_id = $2`,
		eventID, personID, by)
	return err
}

// answersOf is every answer given in the event, by person.
func answersOf(ctx context.Context, q db.Q, eventID string) (map[string][]model.SignupAnswer, error) {
	rows, err := q.QueryContext(ctx, `SELECT person_id, answers FROM hack_answers WHERE event_id = $1`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]model.SignupAnswer{}
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var a []model.SignupAnswer
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, rows.Err()
}
