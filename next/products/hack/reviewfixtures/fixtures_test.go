package reviewfixtures_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/reviewfixtures"
)

func TestRestoreReviewerCases(t *testing.T) {
	const email = "portal-review@example.com"
	ctx := context.Background()
	k := hacktest.Start(t, func(c *app.Config) { c.ReviewEmail = email })
	reviewer := k.Person(t, "portal-review")
	unrelated := k.Event(t, "other-event", core.Building)
	readOther := func() string {
		t.Helper()
		var state string
		err := k.App.DB.QueryRow(`SELECT jsonb_build_array(to_jsonb(e),to_jsonb(t),to_jsonb(p),to_jsonb(m))::text
			FROM hack_events e JOIN hack_teams t ON t.event_id=e.id JOIN hack_members m ON m.event_id=e.id
			JOIN people p ON p.id=m.person_id WHERE e.id=$1 AND p.id=$2`, unrelated.Event.ID, unrelated.Participant.ID).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	before, mails := readOther(), len(k.Mail.All())
	var out bytes.Buffer
	check := func(wantOK bool) string {
		t.Helper()
		out.Reset()
		err := reviewfixtures.Check(ctx, k.App, &out)
		if (err == nil) != wantOK || strings.Count(out.String(), "\n") != 5 {
			t.Fatalf("check: %v\n%s", err, &out)
		}
		return out.String()
	}
	reset := func(wantSlug string) {
		t.Helper()
		out.Reset()
		if err := reviewfixtures.Reset(ctx, k.App, &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != "P1 free slug: "+wantSlug+"\n" {
			t.Fatalf("reset: %q", out.String())
		}
		if got := check(true); got != "P1 OK "+wantSlug+"\nP2 OK\nP3 OK\nP4 OK\nP5 OK\n" {
			t.Fatal(got)
		}
		var n int
		if err := k.App.DB.QueryRow(`SELECT count(*) FROM hack_deliveries`).Scan(&n); err != nil || n != 0 || len(k.Mail.All()) != mails {
			t.Fatalf("mail changed: %d deliveries, %d messages (%v)", n, len(k.Mail.All())-mails, err)
		}
		if before != readOther() {
			t.Fatal("unrelated event, team, participant or membership changed")
		}
	}
	check(false)
	reset("review-jam")
	var oldSite string
	if err := k.App.DB.QueryRow(`SELECT s.id FROM sites s JOIN hack_teams t ON t.id=s.owner_id
		JOIN hack_events e ON e.id=t.event_id WHERE e.slug='review-judging-day' AND t.slug='pixel-pushers'`).Scan(&oldSite); err != nil {
		t.Fatal(err)
	}
	oldPage := filepath.Join(k.App.Sites.VersionDir(oldSite, 1), "index.html")
	if _, err := os.Stat(oldPage); err != nil {
		t.Fatal("first published page is missing")
	}
	reset("review-jam")
	if _, err := os.Stat(oldPage); !os.IsNotExist(err) {
		t.Fatal("reset left the obsolete page on disk")
	}
	p, err := k.App.People.ByEmail(ctx, email)
	if err != nil || p.DisplayName != "Review Account" || p.Operator {
		t.Fatal("missing ordinary named reviewer")
	}
	if err := k.App.People.Rename(ctx, p.ID, "Existing Reviewer"); err != nil {
		t.Fatal(err)
	}
	call := func(method, path string, body any) testkit.Res {
		t.Helper()
		r := k.Call(t, reviewer, method, path, body)
		if r.Status/100 != 2 {
			t.Fatalf("%s %s: %d", method, path, r.Status)
		}
		return r
	}
	const events = "/v1/hack/events"
	call("POST", events, map[string]string{"slug": "review-jam", "title": "Review Jam"})
	call("POST", events+"/review-build-day/stage", map[string]string{"stage": "open"})
	call("PUT", events+"/review-team-day/entry", map[string]string{"title": "Study Timer"})
	call("PUT", "/v1/sites/study-buddies?owner=review-team-day&create=1", map[string]any{"files": map[string]string{"index.html": "We are building a study timer."}})
	const judging = events + "/review-judging-day"
	var rubric struct{ Criteria []struct{ ID string } }
	if err := json.Unmarshal([]byte(call("GET", judging+"/rubric", nil).Body), &rubric); err != nil {
		t.Fatal(err)
	}
	scores := []map[string]any{}
	for _, c := range rubric.Criteria {
		scores = append(scores, map[string]any{"criterion_id": c.ID, "points": 4})
	}
	call("PUT", judging+"/judge/scores/pixel-pushers", map[string]any{"scores": scores, "comment": "Clear demo."})
	if got := check(false); strings.Contains(got, " OK") {
		t.Fatalf("consumed cases still ready:\n%s", got)
	}
	reset("review-jam-2")
	call("POST", events, map[string]string{"slug": "review-jam-2", "title": "Review Jam"})
	reset("review-jam-3")
	p, err = k.App.People.ByEmail(ctx, email)
	if err != nil || p.DisplayName != "Existing Reviewer" {
		t.Fatal("existing reviewer display name lost")
	}
	ev, err := core.EventBySlug(ctx, k.App.DB, "review-team-day")
	if err != nil || time.Until(ev.Deadline.Time) < 30*24*time.Hour-time.Minute || time.Until(ev.Deadline.Time) > 30*24*time.Hour {
		t.Fatal("expected 30 days to build")
	}
	res := testkit.Call(t, k.Browser(), "GET", "https://pixel-pushers--review-judging-day."+hacktest.Domain+"/", nil)
	if res.Status != 200 || !strings.Contains(res.Body, "Pixel Garden") {
		t.Fatalf("public Pixel Pushers site: HTTP %d", res.Status)
	}
	var n int
	if err := k.App.DB.QueryRow(`SELECT count(*) FROM people p JOIN hack_preferences pref ON pref.person_id=p.id WHERE email LIKE 'review-sample-%' AND NOT pref.email_updates`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("sample accounts: %d (%v)", n, err)
	}
}

func TestReviewerConfiguration(t *testing.T) {
	ctx := context.Background()
	k := hacktest.Start(t)
	var out bytes.Buffer
	if err := reviewfixtures.Reset(ctx, k.App, &out); err == nil {
		t.Fatal("reset without SH_REVIEW_EMAIL")
	}
	if _, ok, err := k.App.People.FirstOperator(ctx, "operator@example.com"); err != nil || !ok {
		t.Fatalf("operator: %t %v", ok, err)
	}
	k.App.Config.ReviewEmail = "operator@example.com"
	if err := reviewfixtures.Reset(ctx, k.App, &out); err == nil || strings.Contains(err.Error(), k.App.Config.ReviewEmail) {
		t.Fatal("expected a private refusal for an operator")
	}
	k.App.Config.ReviewEmail = "absent@example.com"
	if err := reviewfixtures.Check(ctx, k.App, &out); err == nil {
		t.Fatal("check should fail for absent reviewer")
	}
	if _, err := k.App.People.ByEmail(ctx, k.App.Config.ReviewEmail); err == nil {
		t.Fatal("check created the reviewer")
	}
}
