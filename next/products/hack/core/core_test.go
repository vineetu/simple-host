package core_test

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.400s, want %d with %q", what, status, body, wantStatus, has)
	}
}

// The program starts on an empty database with every package a stub; a
// person signs in with an emailed code in Simple Hack's words; an event is
// made at every stage, with its people signed in by platform session; the
// stages move one step at a time and Ended is final.
func TestEventAtEveryStage(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	for _, stage := range core.Stages {
		f := k.Event(t, "ev-"+stage, stage)
		if f.Event.Stage != stage {
			t.Fatalf("event at %s is at %s", stage, f.Event.Stage)
		}
		if stage != core.Draft && f.Team.ID == "" {
			t.Fatalf("no team at %s", stage)
		}
		r := k.Call(t, f.Organiser, "GET", "/v1/me", nil)
		want(t, "the organiser's session", r.Status, r.Body, 200, f.Organiser.Email)
	}
	m := k.Mail.To("ev-draft-org@example.com")
	if len(m) != 1 || !strings.HasPrefix(m[0].Subject, "Your Simple Hack code") || !strings.Contains(m[0].Text, "Your Simple Hack sign-in code is") ||
		m[0].From != "Simple Hack <hello@simple-hack.app>" {
		t.Fatalf("sign-in mail: %+v", m)
	}
	ev, _ := core.EventBySlug(ctx, k.App.DB, "ev-building")
	k.Tx(t, func(tx *sql.Tx) error {
		if _, err := core.MoveStage(ctx, k.App, tx, ev.ID, core.Results); err == nil {
			t.Error("a stage was skipped")
		}
		_, err := core.MoveStage(ctx, k.App, tx, ev.ID, core.Open)
		return err
	})
	ended, _ := core.EventBySlug(ctx, k.App.DB, "ev-archived")
	k.Tx(t, func(tx *sql.Tx) error {
		if _, err := core.MoveStage(ctx, k.App, tx, ended.ID, core.Results); err == nil {
			t.Error("an ended event moved back")
		}
		return nil
	})
}

// A teammate joins by the team link through core.JoinTeam and publishes the
// team site at once, at <team>--<event>; the deadline freezes it (publish
// and rollback refused); extra time reopens one team; starting Judging
// closes every team. Resolve refuses a person's own site, by name or
// ?owner=, and an organiser's change to a team site.
func TestTeamSiteFreezesAtDeadline(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	ben := k.Person(t, "ben")
	k.Tx(t, func(tx *sql.Tx) error {
		team, err := core.TeamByCode(ctx, tx, f.Team.LinkCode)
		if err == nil {
			err = core.AddMember(ctx, tx, f.Event, ben.ID, core.Participant, core.StatusIn)
		}
		if err == nil {
			err = core.JoinTeam(ctx, k.App, tx, team, ben.ID, false)
		}
		return err
	})
	site := "/v1/sites/" + f.Team.Slug + "?owner=night"
	page := func(text string) map[string]any {
		return map[string]any{"files": map[string]string{"index.html": text}}
	}
	r := k.Call(t, ben, "PUT", site, page("<h1>v1</h1>"))
	want(t, "ben publishes", r.Status, r.Body, 200, `"url":"https://team-ann--night.simple-hack.app/"`)
	r = k.Call(t, f.Participant, "PUT", site, page("<h1>v2</h1>"))
	want(t, "ann publishes", r.Status, r.Body, 200, `"version":2`)
	r2 := k.Call(t, ben, "GET", site, nil)
	want(t, "the site", r2.Status, r2.Body, 200, "team-ann--night.simple-hack.app")

	// A person's own site does not exist on Simple Hack; an organiser only reads.
	for _, p := range []string{"/v1/sites/mine", "/v1/sites/mine?owner=" + ben.ID, "/v1/sites/team-ann?owner=" + ben.ID} {
		r = k.Call(t, ben, "PUT", p, page("mine"))
		want(t, "personal "+p, r.Status, r.Body, 403, "not_an_event_site")
	}
	if n, _ := k.App.Sites.Count(ctx, ben.ID); n != 0 {
		t.Fatalf("ben has %d sites of his own", n)
	}
	r = k.Call(t, f.Organiser, "PUT", site, page("org"))
	want(t, "organiser writes a team site", r.Status, r.Body, 403, "organiser_read_only")

	// The deadline now: every change refused, by Resolve and by the lock.
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.SetDeadline(ctx, k.App, tx, f.Event, sql.NullTime{Time: time.Now().Add(-time.Second), Valid: true})
		return err
	})
	r = k.Call(t, ben, "PUT", site, page("late"))
	want(t, "publish after the deadline", r.Status, r.Body, 409, "site_frozen")
	r = k.Call(t, ben, "PATCH", site, map[string]any{"live_version": 1})
	want(t, "rollback after the deadline", r.Status, r.Body, 409, "site_frozen")
	s, _ := core.TeamSite(ctx, k.App, f.Team)
	if s.PublishClosed.IsZero() || s.PublishClosed.After(time.Now()) {
		t.Fatalf("the platform lock is %v", s.PublishClosed)
	}

	// Extra time reopens this team only; Judging closes it again (R2).
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.SetTeamDeadline(ctx, k.App, tx, f.Event, f.Team, sql.NullTime{Time: time.Now().Add(time.Hour), Valid: true})
		return err
	})
	r = k.Call(t, ben, "PUT", site, page("extra"))
	want(t, "publish with extra time", r.Status, r.Body, 200, `"version":3`)
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	r = k.Call(t, ben, "PUT", site, page("judging"))
	want(t, "publish in Judging", r.Status, r.Body, 409, "site_frozen")
	if s, _ := core.TeamSite(ctx, k.App, f.Team); s.PublishClosed.IsZero() || s.PublishClosed.After(time.Now()) {
		t.Fatalf("Judging left the lock at %v", s.PublishClosed)
	}
}

// TestPlugs: every plug SPEC b1 declares is listed while its owner is not
// built; with HK3_INTEGRATION=1 (phase 7), nothing may be left.
func TestPlugs(t *testing.T) {
	left := core.Pending()
	if os.Getenv("HK3_INTEGRATION") == "1" {
		if len(left) > 0 {
			t.Fatalf("still pending:\n%s", strings.Join(left, "\n"))
		}
		return
	}
	got := strings.Join(left, "\n")
	for _, name := range []string{"fact tracks (content)", "fact sign-up (people)", "fact team rules (teams)", "fact team site state (sites)",
		"fact judgeable teams (entries)", "fact standings (judging)", "fact published results (results)", "fact unread (messages)",
		"fact email updates (account)", "setting listed (people)", "setting team_size_max (teams)", "setting judging_ends_at (judging)",
		"hook stage changed (judging)", "hook stage changed (messages)", "hook team joined (teams)", "hook team deleted (sites)",
		"hook member left (teams)", "hook application decided (messages)", "routes: /v1/hack/"} {
		if !strings.Contains(got, name) {
			t.Errorf("Pending does not list %q", name)
		}
	}
	if len(left) != 26+16+6+1 {
		t.Errorf("%d pending, want 49 (26 facts, 16 settings, 6 hook subscriptions, the route fallback):\n%s", len(left), got)
	}
}
