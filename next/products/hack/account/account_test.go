package account_test

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"testing"

	"simplehost/access/teams"
	"simplehost/core/testkit"
	"simplehost/ops/export"
	"simplehost/ops/idle"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// Card 21: deleting the account is refused while the person is the only
// organiser of an event that has not ended. Once it has ended the account
// goes, and the event stays.
func TestDeleteAccountRefusal(t *testing.T) {
	k := hacktest.Start(t)
	live := k.Event(t, "live", core.Building)
	if r := k.Call(t, live.Organiser, "DELETE", "/v1/me", nil); r.Status != 409 || !strings.Contains(r.Body, `"code":"only_organiser"`) {
		t.Fatalf("only organiser of a live event: %d %s", r.Status, r.Body)
	}
	if r := k.Call(t, live.Organiser, "GET", "/v1/me", nil); r.Status != 200 {
		t.Fatalf("the refused account is gone: %d", r.Status)
	}

	done := k.Event(t, "done", core.Ended)
	if r := k.Call(t, done.Organiser, "DELETE", "/v1/me", nil); r.Status != 200 || !strings.Contains(r.Body, `"deleted":true`) {
		t.Fatalf("only organiser of an ended event: %d %s", r.Status, r.Body)
	}
	if r := k.Call(t, done.Organiser, "GET", "/v1/me", nil); r.Status != 401 {
		t.Errorf("signed in after deleting the account: %d", r.Status)
	}
	if _, err := core.EventBySlug(context.Background(), k.App.DB, "done"); err != nil {
		t.Errorf("the ended event went with its organiser: %v", err)
	}
}

// Card 16: email updates are on until the person turns them off, and the
// fact the mail senders read follows the switch.
func TestEmailUpdates(t *testing.T) {
	k := hacktest.Start(t)
	ann := k.Person(t, "ann")
	if r := k.Call(t, ann, "GET", "/v1/hack/preferences", nil); r.Status != 200 || r.Body != `{"email_updates":true}`+"\n" {
		t.Fatalf("default: %d %q", r.Status, r.Body)
	}
	if r := k.Call(t, ann, "PATCH", "/v1/hack/preferences", map[string]any{"email_updates": false}); r.Status != 200 || !strings.Contains(r.Body, `false`) {
		t.Fatalf("turn off: %d %s", r.Status, r.Body)
	}
	if recipients, err := core.EmailRecipients.Get(context.Background(), k.App, k.App.DB, []string{ann.ID}); err != nil || len(recipients) != 0 {
		t.Errorf("recipients after turning off: %v %v", recipients, err)
	}
}

// The mail-text check (SPEC e), for every mail this tree can send: the
// sign-in code, a co-organiser invitation, the download-my-data link, the
// idle-site warning, and Hack's own mails (application decision,
// announcement, team messages, reminders, judging) as far as their
// packages are built. Each is sent by Simple Hack, says nothing of Simple
// Host, links only to simple-hack.app or an event's or team's address, and
// every link answers on the test server; Hack's own carry the stop link,
// and none is sent to a person who turned email updates off.
func TestMailText(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	org, ann := f.Organiser, f.Participant
	E := "/v1/hack/events/night"
	built := func(what string, r testkit.Res) {
		if r.Status >= 300 {
			t.Errorf("%s: %d %s", what, r.Status, r.Body)
		}
	}
	built("co-organiser invitation", k.Call(t, org, "POST", E+"/organisers", map[string]string{"email": "cara@example.com"}))
	if len(k.Mail.To("cara@example.com")) == 0 { // the platform's invitation, as people sends it
		if _, err := teams.Invite(ctx, k.App, f.Event.ID, f.Event.Name, org.ID, org.Email, "cara@example.com", core.EventsURL(k.App)); err != nil {
			t.Fatal(err)
		}
	}
	built("announcement", k.Call(t, org, "POST", E+"/announcements", map[string]any{"title": "Hello", "body": "Welcome to night.", "email_participants": true}))
	built("message to a team", k.Call(t, org, "POST", E+"/team-messages", map[string]any{"team_ids": []string{f.Team.ID}, "text": "How is it going?"}))
	built("message to the organisers", k.Call(t, ann, "POST", E+"/team/messages", map[string]any{"text": "Going well."}))
	waiting := k.Person(t, "wes")
	k.Tx(t, func(tx *sql.Tx) error {
		return core.AddMember(ctx, tx, f.Event, waiting.ID, core.Participant, core.StatusWaiting)
	})
	built("application decision", k.Call(t, org, "POST", E+"/applications/"+waiting.ID+"/decision", map[string]string{"decision": "approved"}))
	if r := k.Call(t, ann, "PUT", "/v1/sites/team-ann?owner=night", map[string]any{"files": map[string]string{"index.html": "<h1>Ann</h1>"}}); r.Status != 200 {
		t.Fatalf("publish: %d %s", r.Status, r.Body)
	}
	built("judging opened", k.Call(t, org, "POST", E+"/stage", map[string]string{"stage": core.Judging}))
	k.Call(t, ann, "POST", "/v1/me/export", nil)
	if _, err := export.Next(ctx, k.App); err != nil {
		t.Fatal(err)
	}
	k.Exec(t, `UPDATE sites SET changed_at = now() - interval '200 days', last_visit_at = NULL, created_at = now() - interval '200 days'`)
	if err := idle.Sweep(ctx, k.App); err != nil {
		t.Fatal(err)
	}

	link := regexp.MustCompile(`https?://[^\s<>"')]+`)
	ours := regexp.MustCompile(`^https://([a-z0-9-]+\.)?simple-hack\.app(/|$)`)
	leak := regexp.MustCompile(`(?i)simple[ -]?host|simple-host\.(app|site)|/dashboard`)
	nobody := k.Browser()
	kinds := map[string]bool{}
	for _, m := range k.Mail.All() {
		for kind, word := range map[string]string{"code": "code", "invitation": "invited", "idle": "removed in 30 days", "download": "data is ready"} {
			kinds[kind] = kinds[kind] || strings.Contains(strings.ToLower(m.Subject), word)
		}
		what := m.To + ": " + m.Subject
		switch {
		case !strings.Contains(m.From, "Simple Hack"):
			t.Errorf("%s: not sent as Simple Hack (from %q)", what, m.From)
		case strings.Contains(m.Subject, "Simple Hack"):
		case m.Headers["List-Unsubscribe"] != "":
			t.Errorf("%s: a Hack mail whose subject does not say Simple Hack", what)
		default: // the platform's own wording, which Hack does not change
			t.Logf("%s: the subject does not say Simple Hack (the platform's mail)", what)
		}
		if leak.MatchString(m.Subject + m.Text + m.HTML) {
			t.Errorf("%s names Simple Host: %s", what, m.Text)
		}
		for _, u := range link.FindAllString(m.Text, -1) {
			u = strings.TrimRight(u, ".,")
			if !ours.MatchString(u) {
				t.Errorf("%s links outside Simple Hack: %s", what, u)
				continue
			}
			if r := testkit.Call(t, nobody, "GET", u, nil); r.Status == 404 || r.Status >= 500 {
				t.Errorf("%s: %s answers %d", what, u, r.Status)
			}
		}
		if m.Headers["List-Unsubscribe"] != "" && !strings.Contains(m.Text, core.StopURL(k.App)) {
			t.Errorf("%s: a Hack mail without its stop link", what)
		}
	}

	if len(kinds) != 4 || !kinds["code"] || !kinds["invitation"] || !kinds["idle"] || !kinds["download"] {
		t.Errorf("the platform's mails: %v", kinds)
	}

	// Email updates off: Hack's mail is not sent.
	k.Call(t, ann, "PATCH", "/v1/hack/preferences", map[string]any{"email_updates": false})
	before := len(k.Mail.To(ann.Email))
	if err := core.SendMail(ctx, k.App, ann.ID, "test", "Simple Hack: a test", "Hello."); err != nil {
		t.Fatal(err)
	}
	if len(k.Mail.To(ann.Email)) != before {
		t.Errorf("a mail was sent with email updates off")
	}
}
