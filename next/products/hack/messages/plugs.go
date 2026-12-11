package messages

import (
	"context"
	"database/sql"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// messages' plugs: the announcements (the public page and the event home
// read them), each person's unread count, the decision email, and the
// "judging is open" email to judges.
func init() {
	core.AnnouncementEmailCount.Provide("messages", func(ctx context.Context, a *app.App, q db.Q, eventID string) (int, error) {
		people, err := everyone(ctx, q, eventID)
		if err != nil {
			return 0, err
		}
		recipients, err := core.EmailRecipients.Get(ctx, a, q, people)
		return len(recipients), err
	})
	core.Announcements.Provide("messages", func(ctx context.Context, a *app.App, q db.Q, eventID string) ([]core.Announcement, error) {
		xs, err := list(ctx, q, eventID, "")
		out := make([]core.Announcement, 0, len(xs))
		for _, x := range xs {
			out = append(out, core.Announcement{ID: x.ID, Title: x.Title, Text: x.Body, Pinned: x.Pinned, At: x.CreatedAt})
		}
		return out, err
	})
	core.Unread.Provide("messages", func(ctx context.Context, a *app.App, q db.Q, k core.EventPerson) (int, error) {
		news, err := core.Unseen(ctx, q, k.EventID, k.PersonID)
		n := 0
		for _, x := range news {
			if x.Kind == "announcement" || x.Kind == "team_message" {
				n++
			}
		}
		return n, err
	})
	core.ApplicationDecided.On("messages", func(ctx context.Context, a *app.App, tx *sql.Tx, d core.Decision) error {
		_, err := queue(ctx, a, tx, d.Event, []string{d.PersonID}, decisionMail(a, d.Event, d.Approved))
		return err
	})
	core.StageChanged.On("messages", func(ctx context.Context, a *app.App, tx *sql.Tx, m core.StageMove) error {
		if m.To != core.Judging || m.From != core.Building {
			return nil
		}
		judges, err := core.Members(ctx, tx, m.Event.ID, core.Judge)
		if err != nil {
			return err
		}
		var in []string
		for _, j := range judges {
			if j.In() {
				in = append(in, j.PersonID)
			}
		}
		_, err = queue(ctx, a, tx, m.Event, in, judgingOpenMail(a, m.Event))
		return err
	})
}
