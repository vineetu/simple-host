package sites_test

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/sites"
)

func want(t *testing.T, what string, r testkit.Res, status int, has string) {
	t.Helper()
	if r.Status != status || !strings.Contains(r.Body, has) {
		t.Fatalf("%s: got %d %.400s, want %d with %q", what, r.Status, r.Body, status, has)
	}
}

func page(text string) map[string]any {
	return map[string]any{"files": map[string]string{"index.html": text}}
}

// Card 6 and webhooks: a teammate publishes before the deadline; after it,
// publishing and rollback are refused, and a visitor's form still saves,
// and the site's webhook fires on that save, signed.
func TestVisitorSavesAfterTheFreezeAndTheWebhookFires(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	ann := f.Participant
	site := "/v1/sites/" + f.Team.Slug

	want(t, "publish", k.Call(t, ann, "PUT", site+"?owner=night", page("<form>v1</form>")), 200, `"version":1`)
	want(t, "the guest table", k.Call(t, ann, "POST", site+"/storage/sqlite/guests/execute?owner=night",
		map[string]any{"sql": "CREATE TABLE guests (id INTEGER PRIMARY KEY, name TEXT, visitor_id TEXT, created_at TEXT)"}), 200, "changes")
	want(t, "anyone may sign", k.Call(t, ann, "PUT", site+"/storage/guests/rules?owner=night",
		`{"rules": {"guests": {"version": 1, "policies": [{"name": "sign", "command": "add", "check": "true"}]}}}`), 200, "guests")

	got := make(chan *http.Request, 4)
	bodies := make(chan string, 4)
	receiver := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- r
		bodies <- string(b)
	}))
	defer receiver.Close()
	hooks := site + "/notifications?event=night"
	r := k.Call(t, ann, "POST", hooks, map[string]any{"url": receiver.URL + "/in", "events": []string{"record.added"}})
	want(t, "a webhook", r, 201, `"secret":"whsec_`)
	want(t, "the team sees it", k.Call(t, ann, "GET", hooks, nil), 200, receiver.URL)

	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.SetDeadline(ctx, k.App, tx, f.Event, sql.NullTime{Time: time.Now().Add(-time.Second), Valid: true})
		return err
	})
	want(t, "publish after the deadline", k.Call(t, ann, "PUT", site+"?owner=night", page("late")), 409, "site_frozen")
	want(t, "rollback after the deadline", k.Call(t, ann, "PATCH", site+"?owner=night", map[string]any{"live_version": 1}), 409, "site_frozen")
	want(t, "a new webhook after the deadline", k.Call(t, ann, "POST", hooks, map[string]any{"url": receiver.URL, "events": []string{"record.added"}}), 409, "site_frozen")

	visitor := "https://team-ann--night.simple-hack.app" + site + "/storage/sqlite/guests/tables/guests/rows"
	want(t, "a visitor signs the guest book", testkit.Call(t, k.Browser(), "POST", visitor, map[string]any{"name": "Zoe"}, "X-SH-CSRF", "1"), 200, "last_insert_id")

	sites.Deliver(ctx, k.App)
	select {
	case req := <-got:
		body := <-bodies
		if !strings.Contains(body, `"name":"record.added"`) || !strings.Contains(body, "Zoe") || !strings.HasPrefix(req.Header.Get("webhook-signature"), "v1,") {
			t.Fatalf("delivery: %s %v", body, req.Header)
		}
	default:
		t.Fatal("the webhook did not fire on the visitor's save")
	}
	want(t, "its delivery", k.Call(t, ann, "GET", site+"/notifications/"+hookID(t, k, ann, hooks)+"/deliveries?event=night", nil), 200, `"state":"delivered"`)
}

func hookID(t *testing.T, k *hacktest.Kit, p hacktest.Person, hooks string) string {
	r := k.Call(t, p, "GET", hooks, nil)
	_, rest, ok := strings.Cut(r.Body, `"id":"`)
	id, _, _ := strings.Cut(rest, `"`)
	if !ok || id == "" {
		t.Fatalf("no hook in %s", r.Body)
	}
	return id
}

// Card 6 and 22: an organiser takes a team site down and its address says
// "taken down"; restoring brings it back; taking the whole event down takes
// its team sites down too. Resolve refuses a person's own site on Simple
// Hack, by name alone or with ?owner=<person>.
func TestTakeDownAndNoPersonalSites(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "dusk", core.Building)
	site := "/v1/sites/" + f.Team.Slug
	want(t, "publish", k.Call(t, f.Participant, "PUT", site+"?owner=dusk", page("<h1>live</h1>")), 200, `"version":1`)
	visit := func() testkit.Res {
		return testkit.Call(t, k.Browser(), "GET", "https://team-ann--dusk.simple-hack.app/", nil)
	}
	want(t, "the site", visit(), 200, "live")

	base := "/v1/hack/events/dusk/teams/" + f.Team.Slug
	want(t, "a participant cannot take it down", k.Call(t, f.Participant, "POST", base+"/takedown", map[string]string{"reason": "x"}), 404, "event_not_found")
	want(t, "take down", k.Call(t, f.Organiser, "POST", base+"/takedown", map[string]string{"reason": "Spam"}), 200, `"taken_down":true`)
	want(t, "taken down", visit(), 410, "taken down")
	want(t, "the team sees why", k.Call(t, f.Participant, "GET", "/v1/hack/events/dusk/site", nil), 200, `"taken_down_reason":"Spam"`)
	want(t, "restore", k.Call(t, f.Organiser, "POST", base+"/restore", nil), 200, `"taken_down":false`)
	want(t, "back", visit(), 200, "live")

	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.TakeDownEvent(ctx, k.App, tx, f.Event, true, "Abuse")
		return err
	})
	want(t, "the event taken down takes its team site down", visit(), 410, "taken down")
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.TakeDownEvent(ctx, k.App, tx, f.Event, false, "")
		return err
	})
	want(t, "restored with the event", visit(), 200, "live")

	for _, p := range []string{"/v1/sites/mine", "/v1/sites/mine?owner=" + f.Participant.ID, "/v1/sites/mine?owner=" + f.Participant.Email} {
		want(t, "a personal site "+p, k.Call(t, f.Participant, "PUT", p, page("mine")), 403, "not_an_event_site")
	}
	if n, _ := k.App.Sites.Count(ctx, f.Participant.ID); n != 0 {
		t.Fatalf("a person has %d sites of their own", n)
	}
}

// A Draft event's sites are not public (security M1): a team site made in
// Building is private again when the event moves back to Draft, and public
// again once it leaves Draft.
func TestDraftEventSitesArePrivate(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "dawn", core.Building)
	want(t, "publish", k.Call(t, f.Participant, "PUT", "/v1/sites/"+f.Team.Slug+"?owner=dawn", page("<h1>live</h1>")), 200, `"version":1`)
	visit := func() testkit.Res {
		return testkit.Call(t, k.Browser(), "GET", "https://team-ann--dawn.simple-hack.app/", nil)
	}
	want(t, "the site in Building", visit(), 200, "live")
	for _, stage := range []string{core.Open, core.Draft} {
		k.Tx(t, func(tx *sql.Tx) error {
			_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, stage)
			return err
		})
	}
	if r := visit(); r.Status != 401 || strings.Contains(r.Body, "live") {
		t.Fatalf("a Draft event's team site answered %d %.200s", r.Status, r.Body)
	}
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Open)
		return err
	})
	want(t, "public again once Open", visit(), 200, "live")
}

// A teammate's webhooks go when they leave the team (security M4); the
// others' stay.
func TestLeavingTeammatesWebhooksGo(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "eve", core.Building)
	ben := k.Person(t, "ben")
	k.Tx(t, func(tx *sql.Tx) error {
		err := core.AddMember(ctx, tx, f.Event, ben.ID, core.Participant, core.StatusIn)
		if err == nil {
			err = core.JoinTeam(ctx, k.App, tx, f.Team, ben.ID, false)
		}
		return err
	})
	site := "/v1/sites/" + f.Team.Slug
	want(t, "publish", k.Call(t, f.Participant, "PUT", site+"?owner=eve", page("<h1>v1</h1>")), 200, `"version":1`)
	hooks := site + "/notifications?event=eve"
	for who, p := range map[string]hacktest.Person{"ann": f.Participant, "ben": ben} {
		r := k.Call(t, p, "POST", hooks, map[string]any{"url": "https://" + who + ".example.com/in", "events": []string{"record.added"}})
		want(t, who+"'s webhook", r, 201, `"secret":"whsec_`)
	}
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.LeaveTeam(ctx, k.App, tx, f.Team, ben.ID)
		return err
	})
	r := k.Call(t, f.Participant, "GET", hooks, nil)
	if !strings.Contains(r.Body, "ann.example.com") || strings.Contains(r.Body, "ben.example.com") {
		t.Fatalf("after ben left: %d %.400s", r.Status, r.Body)
	}
}

// Own domains, short names and handles do not exist on Simple Hack, where
// the product names every address (security M6); a display name still
// changes.
func TestNoOwnAddresses(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "fog", core.Building)
	site := "/v1/sites/" + f.Team.Slug + "?owner=fog"
	want(t, "publish", k.Call(t, f.Participant, "PUT", site, page("<h1>v1</h1>")), 200, `"version":1`)
	for _, body := range []map[string]string{{"domain": "ourteam.example"}, {"short_name": "ourteam"}} {
		want(t, "site address", k.Call(t, f.Participant, "PATCH", site, body), 400, "addresses_fixed")
	}
	for _, body := range []map[string]string{{"handle": "annie"}, {"domain": "ann.example"}, {"home_site": "x"}} {
		want(t, "owner address", k.Call(t, f.Participant, "PATCH", "/v1/owners/me", body), 400, "addresses_fixed")
	}
	want(t, "a display name", k.Call(t, f.Participant, "PATCH", "/v1/owners/me", map[string]string{"display_name": "Annie"}), 200, "Annie")
}
