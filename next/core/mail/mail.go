// Package mail sends the service's own emails through Resend (copied from the
// old host/email/resend.go and trimmed to the one send).
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
)

// Mail sends through a Resend-compatible endpoint. URL is
// https://api.resend.com/emails in production and the fake in tests. From
// is the program's sender (MAIL_FROM).
type Mail struct {
	URL, Key, From string
	Client         *http.Client
}

// Message is one email. From defaults to the program's sender; HTML, when
// empty, is Text escaped. Unsubscribe, when set, is the address of the
// List-Unsubscribe header.
type Message struct {
	From, ReplyTo, To, Subject, Text, HTML, Unsubscribe string
}

// ErrNotSent is Deliver's answer for an address under .invalid (an account
// with no real email): nothing was sent, on purpose. A caller that mails
// such accounts treats it as done.
var ErrNotSent = errors.New("not sent: the address is under .invalid")

// Send delivers a plain-text email to any address, as given. The HTML part
// is the same text, escaped.
func (m Mail) Send(ctx context.Context, to, subject, text string) error {
	return m.send(ctx, Message{To: to, Subject: subject, Text: text})
}

// Deliver sends one message. An address under .invalid is not sent to, and
// the answer says so (ErrNotSent). Each send logs one line, mail_send
// outcome=accepted id=<id> or outcome=failed reason=<why>; the upstream
// answer body is never logged or returned: it can echo the message.
func (m Mail) Deliver(ctx context.Context, msg Message) error {
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(msg.To)), ".invalid") {
		log.Printf("mail_send outcome=skipped reason=invalid_address")
		return ErrNotSent
	}
	return m.send(ctx, msg)
}

// reserved says an address is under a name set aside for examples and tests
// (example.com, example.net, example.org, and anything ending .test, .example
// or .localhost): nobody can receive mail there, and the mail service refuses
// such addresses (status 422).
func reserved(to string) bool {
	to = strings.ToLower(strings.TrimSpace(to))
	host := to[strings.LastIndex(to, "@")+1:]
	for _, name := range []string{"example.com", "example.net", "example.org"} {
		if host == name || strings.HasSuffix(host, "."+name) {
			return true
		}
	}
	for _, end := range []string{".test", ".example", ".localhost"} {
		if strings.HasSuffix(host, end) {
			return true
		}
	}
	return false
}

func (m Mail) send(ctx context.Context, msg Message) error {
	if m.Key == "" || m.URL == "" {
		log.Printf("mail_send outcome=failed reason=not_configured")
		return errors.New("mail is not configured (set RESEND_API_KEY)")
	}
	if msg.From == "" {
		msg.From = m.From
	}
	if msg.HTML == "" {
		msg.HTML = `<!DOCTYPE html><html><body style="font-family: -apple-system, system-ui, sans-serif; color: #1a1a1a; max-width: 520px; margin: 0 auto; padding: 24px; white-space: pre-wrap;">` +
			html.EscapeString(msg.Text) + `</body></html>`
	}
	out := map[string]any{"from": msg.From, "to": []string{msg.To}, "subject": msg.Subject, "text": msg.Text, "html": msg.HTML}
	if msg.ReplyTo != "" {
		out["reply_to"] = msg.ReplyTo
	}
	if msg.Unsubscribe != "" {
		out["headers"] = map[string]string{"List-Unsubscribe": "<" + msg.Unsubscribe + ">"}
	}
	body, err := json.Marshal(out)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.Key)
	req.Header.Set("Content-Type", "application/json")
	res, err := m.Client.Do(req)
	if err != nil {
		log.Printf("mail_send outcome=failed reason=unreachable")
		return err
	}
	defer res.Body.Close()
	var answer struct {
		ID string `json:"id"`
	}
	json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&answer)
	io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	if res.StatusCode >= 300 {
		if res.StatusCode == http.StatusUnprocessableEntity && reserved(msg.To) {
			// Nothing can be delivered to an example or test address, and the
			// mail service says so. What asked for the mail (an invitation, a
			// notice) goes ahead as if it had been sent.
			log.Printf("mail_send outcome=skipped reason=reserved_address")
			return nil
		}
		log.Printf("mail_send outcome=failed reason=status_%d", res.StatusCode)
		return fmt.Errorf("resend returned status %d", res.StatusCode)
	}
	log.Printf("mail_send outcome=accepted id=%s", answer.ID)
	return nil
}
