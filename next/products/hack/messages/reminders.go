package messages

// The fixed reminders (card 16, decision 8): to a team 24 hours and 1 hour
// before its deadline while its entry misses something required, and to a
// judge 24 hours before judging closes while they have teams left. Each
// goes once per deadline; a moved deadline sends it again. The organiser
// can turn reminders off for the event; nobody chooses the times.

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// The two fixed reminders and their lead times.
var entryTimes = []struct {
	before      time.Duration
	kind, words string
}{{24 * time.Hour, "entry-24h", "24 hours"}, {time.Hour, "entry-1h", "1 hour"}}

// remindersOn: the event sends reminders (no row: on).
func remindersOn(ctx context.Context, q db.Q, eventID string) (bool, error) {
	var on bool
	err := q.QueryRowContext(ctx, `SELECT reminders FROM hack_messaging WHERE event_id = $1`, eventID).Scan(&on)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return on, err
}

// remind queues every reminder due at now.
func remind(ctx context.Context, a *app.App, now time.Time) error {
	evs, err := core.AllEvents(ctx, a.DB)
	if err != nil {
		return err
	}
	var errs []error
	for _, ev := range evs {
		if ev.TakenDown() {
			continue
		}
		on, err := remindersOn(ctx, a.DB, ev.ID)
		if err != nil || !on {
			errs = append(errs, err)
			continue
		}
		switch ev.Stage {
		case core.Open, core.Building:
			errs = append(errs, entryReminders(ctx, a, ev, now))
		case core.Judging:
			errs = append(errs, judgeReminders(ctx, a, ev, now))
		}
	}
	return errors.Join(errs...)
}

// entryReminders: each team whose entry is not Ready (or excluded), at the
// fixed reminder window before its deadline.
func entryReminders(ctx context.Context, a *app.App, ev core.Event, now time.Time) error {
	ts, err := core.Teams(ctx, a.DB, ev.ID)
	if err != nil || len(ts) == 0 {
		return err
	}
	statuses, err := core.EntryStatuses.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return err
	}
	for _, t := range ts {
		dl := t.Deadline(ev)
		if !dl.Valid {
			continue
		}
		if s := statuses[t.ID]; s == core.EntryReady || s == core.EntryExcluded {
			continue
		}
		for _, x := range entryTimes {
			if !reminderDue(dl.Time.Sub(now), x.before) {
				continue
			}
			err := core.InTx(ctx, a, func(tx *sql.Tx) error {
				if ok, err := claim(ctx, tx, ev.ID, x.kind, t.ID, dl.Time, now); err != nil || !ok {
					return err
				}
				members, err := core.TeamMembers(ctx, tx, t.ID)
				if err != nil {
					return err
				}
				_, err = queue(ctx, a, tx, ev, members, entryReminderMail(a, ev, t, x.words, dl.Time))
				return err
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func reminderDue(remaining, before time.Duration) bool {
	return before-time.Hour < remaining && remaining <= before
}

// judgeReminders: each judge with teams left, 24 hours before judging
// closes.
func judgeReminders(ctx context.Context, a *app.App, ev core.Event, now time.Time) error {
	closes, err := core.JudgingClosesAt.Get(ctx, a, a.DB, ev.ID)
	if err != nil || !closes.Valid || !reminderDue(closes.Time.Sub(now), 24*time.Hour) {
		return err
	}
	judges, err := core.Members(ctx, a.DB, ev.ID, core.Judge)
	if err != nil {
		return err
	}
	for _, j := range judges {
		if !j.In() {
			continue
		}
		work, err := core.JudgeWorkOf.Get(ctx, a, a.DB, core.EventPerson{EventID: ev.ID, PersonID: j.PersonID})
		if err != nil {
			return err
		}
		if work.Left == 0 {
			continue
		}
		err = core.InTx(ctx, a, func(tx *sql.Tx) error {
			if ok, err := claim(ctx, tx, ev.ID, "judge-24h", j.PersonID, closes.Time, now); err != nil || !ok {
				return err
			}
			_, err := queue(ctx, a, tx, ev, []string{j.PersonID}, judgeReminderMail(a, ev, work.Left, closes.Time))
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// claim records that the reminder kind goes to target for deadline; false
// when it already went for that deadline.
func claim(ctx context.Context, tx *sql.Tx, eventID, kind, target string, deadline, now time.Time) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, `INSERT INTO hack_reminders_sent (event_id, kind, target, deadline, sent_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (event_id, kind, target) DO UPDATE SET deadline = EXCLUDED.deadline, sent_at = EXCLUDED.sent_at
		WHERE hack_reminders_sent.deadline <> EXCLUDED.deadline RETURNING 1`, eventID, kind, target, deadline, now).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
