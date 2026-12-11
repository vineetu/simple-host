package messages

// Simple Hack's own emails: their words, the queue (hack_deliveries), the
// per-person cap, and the minute's sweep that sends what is due. Every email
// goes through core.SendMail (the platform's mail, Simple Hack's sender, a
// stop link), and only to people with email updates on.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// mailsPerHour is the per-person cap: past it, a person's emails wait.
const mailsPerHour = 10

// note is one email to queue: its kind (for the log), the announcement it
// belongs to ("" for none), subject and text.
type note struct {
	kind, ref, subject, text string
}

// emailRecipients filters the audience by each person's email preference.
func emailRecipients(ctx context.Context, a *app.App, q db.Q, people []string) ([]string, error) {
	var recipients []string
	for _, p := range people {
		on, err := core.EmailUpdates.Get(ctx, a, q, p)
		if err != nil {
			return nil, err
		}
		if on {
			recipients = append(recipients, p)
		}
	}
	return recipients, nil
}

// queue records one delivery per recipient and returns the people it queued.
func queue(ctx context.Context, a *app.App, tx *sql.Tx, ev core.Event, people []string, n note) ([]string, error) {
	recipients, err := emailRecipients(ctx, a, tx, people)
	if err != nil {
		return nil, err
	}
	for _, p := range recipients {
		if _, err := tx.ExecContext(ctx, `INSERT INTO hack_deliveries (event_id, person_id, kind, ref, subject, text, queued_at)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7)`, ev.ID, p, n.kind, n.ref, n.subject, n.text, core.Now()); err != nil {
			return nil, err
		}
	}
	return recipients, nil
}

// sweep is one run of the job: the reminders due now, then the mail.
func sweep(ctx context.Context, a *app.App) error {
	return errors.Join(remind(ctx, a, core.Now()), send(ctx, a))
}

// send sends the due emails, each in its own transaction, at most 200 a run.
func send(ctx context.Context, a *app.App) error {
	for i := 0; i < 200 && ctx.Err() == nil; i++ {
		more, err := sendOne(ctx, a)
		if err != nil || !more {
			return err
		}
	}
	return nil
}

// sendOne sends the oldest due email: never tried or tried a minute ago,
// queued in the last day, to a person under the cap.
func sendOne(ctx context.Context, a *app.App) (bool, error) {
	now := core.Now()
	more := false
	err := core.InTx(ctx, a, func(tx *sql.Tx) error {
		var id, person, kind, subject, text string
		err := tx.QueryRowContext(ctx, `SELECT d.id, d.person_id, d.kind, d.subject, d.text FROM hack_deliveries d
			WHERE d.sent_at IS NULL AND d.queued_at > $1::timestamptz - interval '1 day'
			  AND (d.attempted_at IS NULL OR d.attempted_at <= $1::timestamptz - interval '1 minute')
			  AND (SELECT count(*) FROM hack_deliveries s WHERE s.person_id = d.person_id AND s.sent_at > $1::timestamptz - interval '1 hour') < $2
			ORDER BY d.queued_at, d.id LIMIT 1 FOR UPDATE SKIP LOCKED`, now, mailsPerHour).Scan(&id, &person, &kind, &subject, &text)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		more = true
		col := "sent_at"
		if err := core.SendMail(ctx, a, person, kind, subject, text); err != nil {
			log.Printf("hack: %s mail: %v", kind, err)
			col = "attempted_at"
		}
		_, err = tx.ExecContext(ctx, `UPDATE hack_deliveries SET `+col+` = $2 WHERE id = $1`, id, now)
		return err
	})
	return more, err
}

// The words of each email. Links go only to simple-hack.app and the event's
// own address (core's links).

func brand(a *app.App) string { return a.Config.Brand.Name }

func decisionMail(a *app.App, ev core.Event, approved bool) note {
	if approved {
		return note{kind: "decision", subject: "You are in " + ev.Name + " on " + brand(a),
			text: "The organisers of " + ev.Name + " let you in.\n\nYour event is in Your events: " + core.EventsURL(a)}
	}
	return note{kind: "decision", subject: "Your sign-up for " + ev.Name + " on " + brand(a),
		text: "The organisers of " + ev.Name + " did not take your sign-up this time.\n\nIf you think this is a mistake, ask them. The event page: " + core.EventURL(a, ev.Slug)}
}

func announcementMail(a *app.App, ev core.Event, id, title, body string) note {
	return note{kind: "announcement", ref: id, subject: ev.Name + ": " + title + " (" + brand(a) + ")",
		text: title + "\n\n" + hackevents.AnnouncementText(body) + "\n\nThe event page: " + core.EventURL(a, ev.Slug)}
}

func toTeamMail(a *app.App, ev core.Event, t core.Team, text string) note {
	return note{kind: "team_message", subject: "The organisers of " + ev.Name + " wrote to " + t.Name + " (" + brand(a) + ")",
		text: text + "\n\nTo reply, open your team in Your events: " + core.EventsURL(a)}
}

func toOrganisersMail(a *app.App, ev core.Event, t core.Team, text string) note {
	return note{kind: "team_message", subject: t.Name + " wrote to the organisers of " + ev.Name + " (" + brand(a) + ")",
		text: text + "\n\nTo reply, open the team in " + ev.Name + ": " + core.ManageURL(a, ev.Slug, "teams")}
}

func entryReminderMail(a *app.App, ev core.Event, t core.Team, left string, deadline time.Time) note {
	return note{kind: "entry_reminder", subject: t.Name + "'s entry for " + ev.Name + " is due in " + left + " (" + brand(a) + ")",
		text: "Your team's entry for " + ev.Name + " is still missing something it needs. The deadline is " + when(ev, deadline) +
			".\n\nWhatever is there at the deadline is your entry. Finish it in Your events: " + core.EventsURL(a)}
}

func judgingOpenMail(a *app.App, ev core.Event) note {
	return note{kind: "judging_opened", subject: "Judging is open for " + ev.Name + " (" + brand(a) + ")",
		text: "Judging is open for " + ev.Name + ". Your teams to score are in Your events: " + core.EventsURL(a)}
}

func judgeReminderMail(a *app.App, ev core.Event, left int, closes time.Time) note {
	teams := "1 team"
	if left != 1 {
		teams = fmt.Sprintf("%d teams", left)
	}
	return note{kind: "judging_reminder", subject: "Judging for " + ev.Name + " closes in 24 hours (" + brand(a) + ")",
		text: "You have " + teams + " left to score in " + ev.Name + ". Judging closes " + when(ev, closes) +
			".\n\nScore them in Your events: " + core.EventsURL(a)}
}

// when is a time as the event's people read it, in its time zone.
func when(ev core.Event, t time.Time) string {
	loc, err := time.LoadLocation(ev.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	return t.In(loc).Format("Mon 2 Jan, 15:04 MST")
}
