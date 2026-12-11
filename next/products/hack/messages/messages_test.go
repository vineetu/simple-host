package messages_test

import (
	"context"
	"database/sql"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"simplehost/core/db"
	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/messages"
)

type queryCount struct {
	db.Q
	reads int
}

func (q *queryCount) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	q.reads++
	return q.Q.QueryRowContext(ctx, query, args...)
}

func (q *queryCount) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q.reads++
	return q.Q.QueryContext(ctx, query, args...)
}

func turnEmailOff(t *testing.T, k *hacktest.Kit, p hacktest.Person) {
	t.Helper()
	if r := k.Call(t, p, "PATCH", "/v1/hack/preferences", map[string]any{"email_updates": false}); r.Status != 200 {
		t.Fatalf("email updates off: %d %s", r.Status, r.Body)
	}
}

func call(t *testing.T, k *hacktest.Kit, p hacktest.Person, method, path string, body any, status int, has string) string {
	t.Helper()
	r := k.Call(t, p, method, path, body)
	if r.Status != status || !strings.Contains(r.Body, has) {
		t.Fatalf("%s %s: got %d %.400s, want %d with %q", method, path, r.Status, r.Body, status, has)
	}
	return r.Body
}

func sweep(t *testing.T, k *hacktest.Kit) {
	t.Helper()
	if err := messages.Sweep(context.Background(), k.App); err != nil {
		t.Fatal(err)
	}
}

// mails is Simple Hack's own emails to the person (not sign-in codes), each
// checked: Simple Hack's sender and subject, no Simple Host, links only to
// simple-hack.app and the event's address (besides the links the organiser
// wrote), and the stop link.
func mails(t *testing.T, k *hacktest.Kit, p hacktest.Person, written ...string) []testkit.Message {
	t.Helper()
	var out []testkit.Message
	for _, m := range k.Mail.To(p.Email) {
		if strings.HasPrefix(m.Subject, "Your Simple Hack code") {
			continue
		}
		all := m.Subject + "\n" + m.Text + "\n" + m.HTML
		if m.From != "Simple Hack <hello@simple-hack.app>" || !strings.Contains(m.Subject, "Simple Hack") ||
			strings.Contains(all, "Simple Host") || strings.Contains(all, "simple-host.app") || strings.Contains(all, "/dashboard") {
			t.Errorf("mail out of brand: %+v", m)
		}
		for _, link := range regexp.MustCompile(`https?://[^\s"<>)]+`).FindAllString(m.Text, -1) {
			u, err := url.Parse(link)
			if slices.Contains(written, link) {
				continue
			}
			if err != nil || u.Scheme != "https" || (u.Host != "simple-hack.app" && !strings.HasSuffix(u.Host, ".simple-hack.app")) {
				t.Errorf("link %q in %q", link, m.Subject)
			}
		}
		if !strings.Contains(m.Text, "turn email updates off at https://simple-hack.app/account") || m.Headers["List-Unsubscribe"] == "" {
			t.Errorf("no stop link: %+v", m)
		}
		out = append(out, m)
	}
	return out
}

func unread(t *testing.T, k *hacktest.Kit, ev core.Event, p hacktest.Person) int {
	t.Helper()
	n, err := core.Unread.Get(context.Background(), k.App, k.App.DB, core.EventPerson{EventID: ev.ID, PersonID: p.ID})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Card 14: a posted announcement shows on a participant's home and the
// public page. With "Also email", only people with email updates on get
// the mail.
func TestAnnouncement(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "kick", core.Building)
	turnEmailOff(t, k, f.Judge)
	q := &queryCount{Q: k.App.DB}
	if n, err := core.AnnouncementEmailCount.Get(context.Background(), k.App, q, f.Event.ID); err != nil || n != 2 || q.reads != 3 {
		t.Fatalf("counted %d recipients in %d reads, want 2 in 3 (organisers, members, preferences): %v", n, q.reads, err)
	}
	E := "/v1/hack/events/kick"
	call(t, k, f.Organiser, "GET", E, nil, 200, `"emailable_participants":2`)
	call(t, k, f.Organiser, "POST", E+"/announcements", map[string]any{"title": "Kickoff", "body": "Join the call:\nhttps://zoom.us/j/123",
		"email_participants": true}, 201, `"emails_queued":2`)
	call(t, k, f.Participant, "GET", E+"/announcements", nil, 200, `"title":"Kickoff"`)
	if n := unread(t, k, f.Event, f.Participant); n != 1 {
		t.Fatalf("participant's home shows %d unread", n)
	}
	ctx := context.Background()
	notices, err := core.Unseen(ctx, k.App.DB, f.Event.ID, f.Participant.ID)
	if err != nil || len(notices) != 1 {
		t.Fatalf("announcement notice: %v, %v", notices, err)
	}
	if err := core.Notify(ctx, k.App.DB, f.Event.ID, f.Participant.ID, "team_message", "Check your team"); err != nil {
		t.Fatal(err)
	}
	call(t, k, f.Participant, "POST", E+"/notices/seen", map[string][]string{"ids": {notices[0].ID}}, 200, `"cleared":true`)
	if left, err := core.Unseen(ctx, k.App.DB, f.Event.ID, f.Participant.ID); err != nil || len(left) != 1 || left[0].Kind != "team_message" {
		t.Fatalf("reading the announcement should leave the team message: %v, %v", left, err)
	}
	if r := k.Call(t, f.Participant, "GET", "/e/kick", nil); !strings.Contains(r.Body, "Kickoff") || !strings.Contains(r.Body, "zoom.us") {
		t.Fatalf("public page: %d %s", r.Status, r.Body)
	}
	sweep(t, k)
	if m := mails(t, k, f.Participant, "https://zoom.us/j/123"); len(m) != 1 || !strings.Contains(m[0].Subject, "Kickoff") || !strings.Contains(m[0].Text, "https://kick.simple-hack.app/") {
		t.Fatalf("participant's mail: %+v", m)
	}
	if m := mails(t, k, f.Organiser, "https://zoom.us/j/123"); len(m) != 1 {
		t.Fatalf("organiser received %d copies", len(m))
	}
	if m := mails(t, k, f.Judge); len(m) != 0 {
		t.Fatalf("the judge has email updates off and got %+v", m)
	}
}

// Card 15: a teammate writes, and every organiser sees it on Overview. An
// organiser replies, and only that team sees it. (And card 16: judges hear
// that judging opened.)
func TestTeamChannel(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	olga, zed := k.Person(t, "olga"), k.Person(t, "zed")
	k.Tx(t, func(tx *sql.Tx) error {
		err := core.AddOrganiser(ctx, k.App, tx, f.Event, olga.ID)
		if err == nil {
			err = core.AddMember(ctx, tx, f.Event, zed.ID, core.Participant, core.StatusIn)
		}
		if err == nil {
			_, err = core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: "Team Zed", CreatorID: zed.ID})
		}
		return err
	})
	E := "/v1/hack/events/night"
	call(t, k, f.Participant, "POST", E+"/team/messages", map[string]any{"text": "Can we have 30 more minutes?"}, 201, `"from_team":true`)
	for _, o := range []hacktest.Person{f.Organiser, olga} {
		if n := unread(t, k, f.Event, o); n != 1 {
			t.Fatalf("organiser %s sees %d new", o.Email, n)
		}
	}
	call(t, k, olga, "GET", E+"/teams/"+f.Team.Slug+"/messages", nil, 200, "30 more minutes")
	call(t, k, f.Organiser, "POST", E+"/team-messages", map[string]any{"team_ids": []string{f.Team.ID}, "text": "Yes, until 9 pm."}, 201, `"sent":1`)
	call(t, k, f.Participant, "GET", E+"/team/messages", nil, 200, "until 9 pm")
	if b := call(t, k, zed, "GET", E+"/team/messages", nil, 200, `"messages"`); strings.Contains(b, "9 pm") || unread(t, k, f.Event, zed) != 0 {
		t.Fatalf("another team sees it: %s", b)
	}
	sweep(t, k)
	for _, o := range []hacktest.Person{f.Organiser, olga} {
		if m := mails(t, k, o); len(m) != 1 || !strings.Contains(m[0].Text, "30 more minutes") {
			t.Fatalf("organiser %s mail: %+v", o.Email, m)
		}
	}
	if m := mails(t, k, f.Participant); len(m) != 1 || !strings.Contains(m[0].Text, "until 9 pm") {
		t.Fatalf("team's mail: %+v", m)
	}
	if m := mails(t, k, zed); len(m) != 0 {
		t.Fatalf("another team got %+v", m)
	}

	// Judging opens: judges are told.
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	sweep(t, k)
	if m := mails(t, k, f.Judge); len(m) != 1 || !strings.Contains(m[0].Subject, "Judging is open") {
		t.Fatalf("judge's mail: %+v", m)
	}
}

// Card 16: a turned-down applicant sees it on home and gets one email;
// with email updates off they get no email. The fixed reminders go 24 h
// and 1 h before the team's deadline, each once.
func TestHearingThings(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "dec", core.Building)
	tim, una := k.Person(t, "tim"), k.Person(t, "una")
	turnEmailOff(t, k, una)
	for _, p := range []hacktest.Person{tim, una} {
		k.Tx(t, func(tx *sql.Tx) error {
			err := core.AddMember(ctx, tx, f.Event, p.ID, core.Participant, core.StatusWaiting)
			if err == nil {
				err = core.UpdateMember(ctx, tx, f.Event.ID, p.ID, core.StatusTurnedDown)
			}
			if err == nil {
				err = core.Notify(ctx, tx, f.Event.ID, p.ID, "signup_decided", "The organisers did not take your sign-up.")
			}
			if err == nil {
				err = core.ApplicationDecided.Emit(ctx, k.App, tx, core.Decision{Event: f.Event, PersonID: p.ID, Approved: false})
			}
			return err
		})
	}
	if news, err := core.Unseen(ctx, k.App.DB, f.Event.ID, tim.ID); err != nil || len(news) != 1 {
		t.Fatalf("tim's home: %+v %v", news, err)
	}
	sweep(t, k)
	sweep(t, k)
	if m := mails(t, k, tim); len(m) != 1 || !strings.Contains(m[0].Text, "did not take your sign-up") {
		t.Fatalf("tim's mail: %+v", m)
	}
	if m := mails(t, k, una); len(m) != 0 {
		t.Fatalf("una has email updates off and got %+v", m)
	}

	// Set a short deadline, then move it far enough out for both reminders.
	t0 := time.Now().Truncate(time.Second)
	deadline := func(after time.Duration) {
		k.Tx(t, func(tx *sql.Tx) error {
			_, err := core.SetDeadline(ctx, k.App, tx, f.Event, sql.NullTime{Time: t0.Add(after), Valid: true})
			return err
		})
	}
	at := func(d time.Duration) {
		c := core.Defaults()
		c.Now = func() time.Time { return t0.Add(d) }
		core.Configure(c)
	}
	t.Cleanup(func() { core.Configure(core.Defaults()) })
	reminders := func() []string {
		var out []string
		for _, m := range mails(t, k, f.Participant) {
			out = append(out, m.Subject)
		}
		return out
	}
	deadline(64 * time.Minute)
	at(0)
	sweep(t, k)
	if r := reminders(); len(r) != 0 {
		t.Fatalf("24-hour reminder with 64 minutes left: %v", r)
	}
	at(4 * time.Minute)
	sweep(t, k)
	if r := reminders(); len(r) != 1 || !strings.Contains(r[0], "due in 1 hour") {
		t.Fatalf("one hour left: %v", r)
	}
	deadline(30 * time.Hour)
	at(5 * time.Hour) // 25 hours left: nothing yet
	sweep(t, k)
	if r := reminders(); len(r) != 1 {
		t.Fatalf("early reminder: %v", r)
	}
	at(6*time.Hour + 30*time.Minute)
	sweep(t, k)
	sweep(t, k)
	at(29*time.Hour + 30*time.Minute)
	sweep(t, k)
	sweep(t, k)
	at(31 * time.Hour) // past the deadline: nothing more
	sweep(t, k)
	r := reminders()
	if len(r) != 3 || !strings.Contains(r[1], "due in 24 hours") || !strings.Contains(r[2], "due in 1 hour") {
		t.Fatalf("reminders: %v", r)
	}
}

// Card 16: a judge with teams left hears 24 hours before judging closes,
// once, in Simple Hack's words (mails checks sender, subject and links).
func TestJudgeReminder(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "jr", core.Judging)
	t0 := time.Now().Truncate(time.Second)
	closes := func(after time.Duration) {
		call(t, k, f.Organiser, "PATCH", "/v1/hack/events/jr", map[string]any{"judging_ends_at": t0.Add(after).UTC().Format(time.RFC3339)}, 200, "")
	}
	closes(23 * time.Hour)
	c := core.Defaults()
	c.Now = func() time.Time { return t0 }
	core.Configure(c)
	t.Cleanup(func() { core.Configure(core.Defaults()) })
	sweep(t, k)
	for _, m := range mails(t, k, f.Judge) {
		if strings.Contains(m.Subject, "closes in 24 hours") {
			t.Fatal("judge got a 24-hour reminder with only 23 hours left")
		}
	}
	closes(24 * time.Hour)
	sweep(t, k)
	sweep(t, k)
	var got []testkit.Message
	for _, m := range mails(t, k, f.Judge) {
		if strings.Contains(m.Subject, "closes in 24 hours") {
			got = append(got, m)
		}
	}
	if len(got) != 1 || !strings.Contains(got[0].Text, "1 team left") {
		t.Fatalf("the judge's reminder: %+v", got)
	}
}
