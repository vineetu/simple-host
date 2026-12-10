package assistant

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// The caps: a person's questions per UTC day, and all events’ combined spend
// per calendar month. A question reserves its worst cost first (a prompt of
// its size, the longest answer), and the reservation is settled to what
// the provider reports once the answer is in, or handed back when the
// provider gave nothing. Each step holds one lock, so the daily count and
// the month's spend never race.

const (
	memberDaily    = 10         // participants and judges
	maxTokens      = 800        // the longest answer
	typicalPrompt  = 64 << 10   // bytes: the reservation Status keeps room for
	lockKey        = 7394202601 // pg_advisory_xact_lock
	bytesPerToken  = 3          // a worst-case estimate
	microPerDollar = 1_000_000
)

// day is t's UTC day, as the date column holds it (a string, so the
// database's own time zone never shifts it).
func day(t time.Time) string { return t.UTC().Format("2006-01-02") }

func month(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func nextMonth(t time.Time) time.Time { return month(t).AddDate(0, 1, 0) }

// cost is the price of a question in micro dollars.
func cost(in, out int) int64 {
	c := core.Conf().Assistant
	return int64(math.Round(float64(in)*c.PriceIn + float64(out)*c.PriceOut))
}

func budget() int64 { return int64(math.Round(core.Conf().Assistant.BudgetUSD * microPerDollar)) }

func usedToday(ctx context.Context, q db.Q, person, d string) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT questions FROM hack_assistant_use WHERE person_id = $1 AND day = $2`, person, d).Scan(&n)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return n, err
}

func spent(ctx context.Context, q db.Q, m time.Time) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(cost_micro), 0) FROM hack_assistant_use WHERE day >= $1 AND day < $2`, m.Format("2006-01-02"), m.AddDate(0, 1, 0).Format("2006-01-02")).Scan(&n)
	return n, err
}

// Event members share the configured budget. Participants and judges can ask
// up to ten questions per day, or fewer when the configured limit is lower.
func dailyLimit(x core.Access) int {
	daily := core.Conf().Assistant.Daily
	if x.Organiser() {
		return daily
	}
	return min(memberDaily, daily)
}

func status(ctx context.Context, a *app.App, x core.Access) (map[string]any, error) {
	now := core.Now()
	used, err := usedToday(ctx, a.DB, x.PersonID, day(now))
	if err != nil {
		return nil, err
	}
	s, err := spent(ctx, a.DB, month(now))
	if err != nil {
		return nil, err
	}
	daily := dailyLimit(x)
	reached := budget()-s < cost(typicalPrompt/bytesPerToken, maxTokens)
	out := map[string]any{"enabled": true, "daily_limit": daily, "used_today": used, "remaining_today": max(daily-used, 0), "budget_reached": reached}
	if reached {
		out["resets"] = nextMonth(now).Format("2006-01-02")
	}
	return out, nil
}

// refusal is every way a question is refused; RemainingToday goes with
// daily_limit, Resets with monthly_budget.
type refusal struct {
	Code, Message  string
	RemainingToday int
	Resets         string
}

func (r *refusal) Error() string { return r.Message }

var providerFailed = &refusal{Code: "provider_error", Message: "The assistant couldn't answer. Try again."}

func locked(ctx context.Context, a *app.App, fn func(*sql.Tx) error) error {
	return core.InTx(ctx, a, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(lockKey)); err != nil {
			return err
		}
		return fn(tx)
	})
}

// reserve counts one question of person today and reserves its worst cost
// in this month's spend, or refuses at either cap.
func reserve(ctx context.Context, a *app.App, x core.Access, now time.Time, micro int64) error {
	return locked(ctx, a, func(tx *sql.Tx) error {
		used, err := usedToday(ctx, tx, x.PersonID, day(now))
		if err != nil {
			return err
		}
		if daily := dailyLimit(x); used >= daily {
			return &refusal{Code: "daily_limit", Message: fmt.Sprintf("You've asked %d questions today. The limit resets at midnight UTC.", daily)}
		}
		s, err := spent(ctx, tx, month(now))
		if err != nil {
			return err
		}
		if s+micro > budget() {
			next := nextMonth(now)
			return &refusal{Code: "monthly_budget", Message: "The assistant has used this month's budget. It's back on " + next.Format("2 January") + ".",
				Resets: next.Format("2006-01-02")}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO hack_assistant_use (person_id, day, questions, cost_micro) VALUES ($1, $2, 1, $3)
			ON CONFLICT (person_id, day) DO UPDATE SET questions = hack_assistant_use.questions + 1,
			cost_micro = hack_assistant_use.cost_micro + EXCLUDED.cost_micro`, x.PersonID, day(now), micro)
		return err
	})
}

// settle moves the reservation to the real cost (delta, never below zero).
func settle(ctx context.Context, a *app.App, person string, now time.Time, delta int64) error {
	if delta == 0 {
		return nil
	}
	return locked(ctx, a, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE hack_assistant_use SET cost_micro = GREATEST(0, cost_micro + $3) WHERE person_id = $1 AND day = $2`,
			person, day(now), delta)
		return err
	})
}

// refund hands a whole reservation back: the question and its cost.
func refund(ctx context.Context, a *app.App, person string, now time.Time, micro int64) error {
	return locked(ctx, a, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE hack_assistant_use SET questions = GREATEST(0, questions - 1),
			cost_micro = GREATEST(0, cost_micro - $3) WHERE person_id = $1 AND day = $2`, person, day(now), micro)
		return err
	})
}
