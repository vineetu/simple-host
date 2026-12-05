package core_test

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"
	"time"

	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/products/hack"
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

// TestPlugs: every plug SPEC b1 declares has its owner: nothing is left to
// a placeholder or an expected subscriber.
func TestPlugs(t *testing.T) {
	if left := core.Pending(); len(left) > 0 {
		t.Fatalf("still pending:\n%s", strings.Join(left, "\n"))
	}
}

// A database from before roster history can contain both a judged teammate
// who has since left and an active teammate. Only the former grant is retired.
func TestUpgradeJudgedRoster(t *testing.T) {
	cfg := func(c *app.Config) { c.Brand, c.AppDomain, c.SiteDomain = hack.Brand(hack.Domain), hack.Domain, "" }
	k := &hacktest.Kit{Kit: testkit.StartProduct(t, cfg, hack.Schema[:1], hack.Compose)}
	f := k.Event(t, "upgrade", core.Building)
	current := k.Person(t, "teammate")
	ctx := t.Context()
	k.Tx(t, func(tx *sql.Tx) error {
		if err := core.AddMember(ctx, tx, f.Event, current.ID, core.Participant, core.StatusIn); err != nil {
			return err
		}
		return core.JoinTeam(ctx, k.App, tx, f.Team, current.ID, false)
	})
	path := "/v1/sites/" + f.Team.Slug
	r := k.Call(t, f.Participant, "PUT", path+"?owner=upgrade", map[string]any{"files": map[string]string{"index.html": "project"}})
	want(t, "publish", r.Status, r.Body, 200, "version")
	hooks := path + "/notifications?event=upgrade"
	for _, person := range []hacktest.Person{f.Participant, current} {
		r := k.Call(t, person, "POST", hooks, map[string]any{"url": "https://" + person.ID + ".example.com/in", "events": []string{"record.added"}})
		want(t, "subscribe", r.Status, r.Body, 201, "secret")
	}
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	// The site can be restored later. It must shed the former member's
	// delivery subscription even while in the bin.
	k.Exec(t, "UPDATE sites SET deleted_at=now() WHERE owner_id=$1", f.Team.ID)
	k.Exec(t, "DELETE FROM hack_members WHERE event_id=$1 AND person_id=$2", f.Event.ID, f.Participant.ID)
	upgraded, err := app.New(ctx, k.App.Config, hack.Schema...)
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	active, err := core.TeamMembers(ctx, upgraded.DB, f.Team.ID)
	if err != nil || !slices.Equal(active, []string{current.ID}) {
		t.Fatalf("active team: %v, %v", active, err)
	}
	roster, err := core.JudgedRoster(ctx, upgraded.DB, f.Team.ID)
	if err != nil || !slices.Equal(roster, []string{f.Participant.ID, current.ID}) {
		t.Fatalf("judged roster: %v, %v", roster, err)
	}
	k.Exec(t, "UPDATE sites SET deleted_at=NULL WHERE owner_id=$1", f.Team.ID)
	r = k.Call(t, current, "GET", hooks, nil)
	if r.Status != 200 || strings.Contains(r.Body, f.Participant.ID+".example.com") || !strings.Contains(r.Body, current.ID+".example.com") {
		t.Fatalf("subscriptions after upgrade: %d %s", r.Status, r.Body)
	}
}
