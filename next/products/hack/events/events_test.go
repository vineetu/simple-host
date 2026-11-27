package events_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.600s, want %d with %q", what, status, body, wantStatus, has)
	}
}

// next is GET E's next step.
func next(t *testing.T, body string) map[string]any {
	t.Helper()
	var v struct {
		Next map[string]any `json:"next_step"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	return v.Next
}

// Card 1: an organiser creates a draft and moves it on, one stage at a
// time; moving to Building lets a team publish; setting the deadline to
// now ("Close entries now") locks every entry and site at once.
func TestStagesAndDeadline(t *testing.T) {
	k := hacktest.Start(t)
	org := k.Person(t, "org")
	r := k.Call(t, org, "POST", "/v1/hack/events", map[string]any{"slug": "night", "title": "Night Hack", "time_zone": "Asia/Jakarta",
		"starts_at": "2026-12-01T09:00"})
	want(t, "create", r.Status, r.Body, 201, `"stage":"draft"`)
	r = k.Call(t, org, "POST", "/v1/hack/events", map[string]any{"slug": "night", "title": "Again"})
	want(t, "a taken name", r.Status, r.Body, 409, "Try night-2.")
	r = k.Call(t, org, "GET", "/v1/hack/names/night", nil)
	want(t, "name check", r.Status, r.Body, 200, `"available":false`)

	E := "/v1/hack/events/night"
	r = k.Call(t, org, "POST", E+"/stage", map[string]string{"stage": "building"})
	want(t, "a skipped stage", r.Status, r.Body, 409, "stage_move")
	for _, s := range []string{"open", "building"} {
		r = k.Call(t, org, "POST", E+"/stage", map[string]string{"stage": s})
		want(t, "move to "+s, r.Status, r.Body, 200, `"stage":"`+s+`"`)
	}
	ann := k.Person(t, "ann")
	ctx := context.Background()
	ev, _ := core.EventBySlug(ctx, k.App.DB, "night")
	var team core.Team
	k.Tx(t, func(tx *sql.Tx) error {
		err := core.AddMember(ctx, tx, ev, ann.ID, core.Participant, core.StatusIn)
		if err == nil {
			team, err = core.CreateTeam(ctx, k.App, tx, ev, core.NewTeam{Name: "Lamps", CreatorID: ann.ID})
		}
		return err
	})
	site := "/v1/sites/" + team.Slug + "?owner=night"
	r = k.Call(t, ann, "PUT", site, map[string]any{"files": map[string]string{"index.html": "<h1>Lamps</h1>"}})
	want(t, "publish in Building", r.Status, r.Body, 200, `"version":1`)
	r = k.Call(t, ann, "PUT", E+"/entry", map[string]any{"title": "Lamps"})
	want(t, "entry in Building", r.Status, r.Body, 200, "Lamps")

	r = k.Call(t, org, "PATCH", E, map[string]any{"submission_deadline": "now"})
	want(t, "close entries now", r.Status, r.Body, 200, `"submission_deadline":"`)
	r = k.Call(t, ann, "PUT", site, map[string]any{"files": map[string]string{"index.html": "late"}})
	want(t, "publish after closing", r.Status, r.Body, 409, "site_frozen")
	r = k.Call(t, ann, "PUT", E+"/entry", map[string]any{"title": "Late"})
	if r.Status < 400 {
		t.Fatalf("entry after closing: %d %s", r.Status, r.Body)
	}
	r = k.Call(t, org, "PATCH", E, map[string]any{"colour": "red"})
	want(t, "a field the event lacks", r.Status, r.Body, 400, "unknown_field")

	// Your events: the participant's row, and an organiser invitation waiting.
	r = k.Call(t, org, "POST", E+"/organisers", map[string]string{"email": "bea@example.com"})
	want(t, "invite a co-organiser", r.Status, r.Body, 200, "bea@example.com")
	bea := k.Person(t, "bea")
	r = k.Call(t, bea, "GET", "/v1/hack/events", nil)
	want(t, "bea's invitation", r.Status, r.Body, 200, `"invitations":[{"event":{"slug":"night"`)
	r = k.Call(t, ann, "GET", "/v1/hack/events", nil)
	want(t, "ann's events", r.Status, r.Body, 200, `"role":"participant"`)
}

// Card 18: a fresh event's next step is the rubric, then opening sign-up;
// each next step's button does exactly what it says.
func TestNextStep(t *testing.T) {
	k := hacktest.Start(t)
	org := k.Person(t, "org")
	r := k.Call(t, org, "POST", "/v1/hack/events", map[string]any{"slug": "fresh", "title": "Fresh"})
	want(t, "create", r.Status, r.Body, 201, "fresh")
	E := "/v1/hack/events/fresh"
	r = k.Call(t, org, "GET", E, nil)
	want(t, "a fresh event", r.Status, r.Body, 200, `"checklist"`)
	if n := next(t, r.Body); n["item_id"] != "o.rubric" || n["kind"] != "link" {
		t.Fatalf("fresh next step: %v", n)
	}
	r = k.Call(t, org, "PUT", E+"/rubric", map[string]any{"criteria": []map[string]any{{"name": "Idea", "weight": 100, "max_points": 10}}})
	want(t, "rubric", r.Status, r.Body, 200, "Idea")
	r = k.Call(t, org, "GET", E, nil)
	n := next(t, r.Body)
	if n["item_id"] != "o.open" || n["kind"] != "stage" || n["stage"] != "open" || !strings.Contains(n["does"].(string), "join link") {
		t.Fatalf("next step after the rubric: %v", n)
	}
	r = k.Call(t, org, "POST", E+"/stage", map[string]any{"stage": n["stage"]})
	want(t, "press "+n["label"].(string), r.Status, r.Body, 200, `"stage":"open"`)
	if n = next(t, r.Body); n["item_id"] != "o.share" {
		t.Fatalf("next step after opening: %v", n)
	}
	r = k.Call(t, org, "GET", E, nil)
	want(t, "the organiser's links", r.Status, r.Body, 200, `"join_url":"https://simple-hack.app/join/`)
}

// Card 22 and PLAN 4B: the operator takes a whole event down (its page and
// its team sites say so) and restores it as it was; an organiser cannot.
func TestTakeDown(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	op := k.Person(t, "op")
	if _, ok, err := k.App.People.FirstOperator(ctx, op.Email); err != nil || !ok {
		t.Fatalf("operator: %v %v", ok, err)
	}
	f := k.Event(t, "night", core.Building)
	r := k.Call(t, f.Participant, "PUT", "/v1/sites/"+f.Team.Slug+"?owner=night", map[string]any{"files": map[string]string{"index.html": "<h1>Lamps</h1>"}})
	want(t, "publish", r.Status, r.Body, 200, `"version":1`)
	page, site := hacktest.App+"/e/night", "https://"+f.Team.Slug+"--night."+hacktest.Domain+"/"
	E := "/v1/hack/events/night"

	r = k.Call(t, f.Organiser, "PUT", E+"/takedown", map[string]any{"on": true, "reason": "Spam"})
	want(t, "an organiser takes down", r.Status, r.Body, 403, "operator_only")
	r = k.Call(t, op, "GET", "/v1/hack/events?all=1", nil)
	want(t, "the operator's list", r.Status, r.Body, 200, `"slug":"night"`)
	r = k.Call(t, op, "PUT", E+"/takedown", map[string]any{"on": true, "reason": "Spam"})
	want(t, "take down", r.Status, r.Body, 200, `"taken_down":true`)
	r = testkit.Call(t, k.Browser(), "GET", page, nil)
	want(t, "the page taken down", r.Status, r.Body, 410, "taken down")
	r = testkit.Call(t, k.Browser(), "GET", site, nil, "Accept", "text/html")
	if r.Status < 400 || strings.Contains(r.Body, "Lamps") {
		t.Fatalf("team site while taken down: %d %.300s", r.Status, r.Body)
	}
	r = k.Call(t, f.Participant, "PUT", E+"/entry", map[string]any{"title": "Lamps"})
	want(t, "a write while taken down", r.Status, r.Body, 410, "event_taken_down")

	r = k.Call(t, op, "PUT", E+"/takedown", map[string]any{"on": false})
	want(t, "restore", r.Status, r.Body, 200, `"taken_down":false`)
	r = testkit.Call(t, k.Browser(), "GET", page, nil)
	want(t, "the page back", r.Status, r.Body, 200, "Event night")
	r = testkit.Call(t, k.Browser(), "GET", site, nil)
	want(t, "the team site back", r.Status, r.Body, 200, "Lamps")
}

// Card 23: after the weekly reset (run twice: the first pair goes), a new
// visitor joins "demo" and scores on "demo-judging". No product code knows
// they are demos: the script uses the ordinary tools.
func TestDemoReset(t *testing.T) {
	for _, tool := range []string{"bash", "curl", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("the reset script needs " + tool)
		}
	}
	k := hacktest.Start(t)
	ctx := context.Background()
	op, s1, s2 := k.Person(t, "op"), k.Person(t, "sam"), k.Person(t, "sue")
	if _, ok, err := k.App.People.FirstOperator(ctx, op.Email); err != nil || !ok {
		t.Fatalf("operator: %v %v", ok, err)
	}
	srv := httptest.NewServer(k.App)
	defer srv.Close()
	var out []byte
	for run := 0; run < 2; run++ {
		if run > 0 {
			time.Sleep(1100 * time.Millisecond) // a new pair's names carry the second it was made
		}
		cmd := exec.Command("bash", "../../../scripts/hack-demo-reset")
		cmd.Env = append(os.Environ(), "HACK_OPERATOR_KEY="+op.Key, "HACK_SAMPLE_KEYS="+s1.Key+" "+s2.Key, "HACK_URL=http://"+hacktest.Domain,
			"HACK_CURL_OPTS=--connect-to "+hacktest.Domain+":80:"+strings.TrimPrefix(srv.URL, "http://")+" -H X-Forwarded-Proto:https")
		var err error
		if out, err = cmd.CombinedOutput(); err != nil {
			t.Fatalf("reset: %v\n%s", err, out)
		}
	}
	evs, _ := core.AllEvents(ctx, k.App.DB)
	if len(evs) != 2 {
		t.Fatalf("after two resets there are %d events, want 2", len(evs))
	}
	link := func(prefix string) string {
		for _, l := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(l, prefix) {
				return l[strings.LastIndex(l, "/")+1:]
			}
		}
		t.Fatalf("no %q in %s", prefix, out)
		return ""
	}

	visitor := k.Person(t, "visitor")
	r := k.Call(t, visitor, "POST", "/v1/hack/join/"+link("Participant demo:"), map[string]any{"accept_coc": true})
	want(t, "join demo", r.Status, r.Body, 200, `"status":"in"`)
	r = k.Call(t, visitor, "POST", "/v1/hack/judge/"+link("Judge demo:"), map[string]any{"accept_coc": true})
	want(t, "judge demo-judging", r.Status, r.Body, 200, `"role":"judge"`)
	var judged core.Event
	for _, ev := range evs {
		if ev.Stage == core.Judging {
			judged = ev
		}
	}
	E := "/v1/hack/events/" + judged.Slug
	r = k.Call(t, visitor, "GET", E+"/rubric", nil)
	var rubric struct {
		Criteria []struct {
			ID        string `json:"id"`
			MaxPoints int    `json:"max_points"`
		} `json:"criteria"`
	}
	json.Unmarshal([]byte(r.Body), &rubric)
	r = k.Call(t, visitor, "GET", E+"/judge/queue", nil)
	var queue struct {
		Queue []struct {
			Team struct {
				Slug string `json:"slug"`
			} `json:"team"`
		} `json:"queue"`
	}
	json.Unmarshal([]byte(r.Body), &queue)
	if len(queue.Queue) != 2 || len(rubric.Criteria) != 3 {
		t.Fatalf("queue %s, rubric %+v", r.Body, rubric)
	}
	scores := []map[string]any{}
	for _, c := range rubric.Criteria {
		scores = append(scores, map[string]any{"criterion_id": c.ID, "points": c.MaxPoints})
	}
	r = k.Call(t, visitor, "PUT", E+"/judge/scores/"+queue.Queue[0].Team.Slug, map[string]any{"scores": scores, "comment": "Nice."})
	want(t, "score a sample entry", r.Status, r.Body, 200, "Nice.")
}
