package core

import (
	"context"
	"errors"

	"simplehost/app"
	"simplehost/core/mail"
)

// SendMail sends one of Simple Hack's own emails to a person (card 16): plain
// text, from the brand's sender, with a stop link (List-Unsubscribe and the
// last line), and only while their email updates are on. kind names the
// mail for the send log. An account with no real email (.invalid) is
// skipped. Only messages calls it; its texts live there.
func SendMail(ctx context.Context, a *app.App, personID, kind, subject, text string) error {
	recipients, err := EmailRecipients.Get(ctx, a, a.DB, []string{personID})
	if err != nil || len(recipients) == 0 {
		return err
	}
	p, err := a.People.Get(ctx, personID)
	if err != nil {
		return err
	}
	stop := StopURL(a)
	err = a.Mail.Deliver(ctx, mail.Message{To: p.Email, ReplyTo: conf.ReplyTo, Subject: subject, Unsubscribe: stop,
		Text: text + "\n\nTo stop these emails, turn email updates off at " + stop})
	if errors.Is(err, mail.ErrNotSent) {
		return nil
	}
	return err
}
