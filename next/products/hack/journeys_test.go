package hack_test

import (
	"encoding/json"
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core/hacktest"
)

// TestJourney is one event from creation to Ended through the routes the
// screens and AI apps use, with an organiser, a participant and a judge
// (PLAN row 7): each step answers as its card says, and once the event has
// ended its page, results and team site stay while nothing can change.
func TestJourney(t *testing.T) {
	k := hacktest.Start(t)
	org, ann, jo := k.Person(t, "org"), k.Person(t, "ann"), k.Person(t, "jo")
	E := "/v1/hack/events/trip"
	step := func(what string, p hacktest.Person, method, path string, body any, status int, has string) testkit.Res {
		t.Helper()
		r := k.Call(t, p, method, path, body)
		if r.Status != status || !strings.Contains(r.Body, has) {
			t.Fatalf("%s: %d %.500s, want %d with %q", what, r.Status, r.Body, status, has)
		}
		return r
	}
	field := func(body string, keys ...string) string {
		var v any
		json.Unmarshal([]byte(body), &v)
		for _, k := range keys {
			v = v.(map[string]any)[k]
		}
		s, _ := v.(string)
		return s
	}
	code := func(url string) string { return url[strings.LastIndex(url, "/")+1:] }

	step("create", org, "POST", "/v1/hack/events", map[string]any{"slug": "trip", "title": "Trip", "time_zone": "UTC"}, 201, `"stage":"draft"`)
	step("open sign-up", org, "POST", E+"/stage", map[string]string{"stage": "open"}, 200, `"open"`)
	ev := step("the links", org, "GET", E, nil, 200, "join_url").Body
	step("join by the link", ann, "POST", "/v1/hack/join/"+code(field(ev, "organiser", "join_url")), map[string]any{"accept_coc": true}, 200, `"status":"in"`)
	step("start a team", ann, "POST", E+"/teams", map[string]string{"name": "Lamps"}, 200, `"slug":"lamps"`)
	step("start building", org, "POST", E+"/stage", map[string]string{"stage": "building"}, 200, `"building"`)
	step("publish the team site", ann, "PUT", "/v1/sites/lamps?owner=trip&create=1", map[string]any{"files": map[string]string{"index.html": "<h1>Lamps for the village</h1>"}}, 200, `"version":1`)
	step("fill the card", ann, "PUT", E+"/entry", map[string]any{"title": "Lamps", "tagline": "Light at night", "problem": "Dark paths",
		"audience": "Villagers", "tools": []string{"Claude"}, "maturity": "working"}, 200, `"title":"Lamps"`)
	step("close entries now", org, "PATCH", E, map[string]any{"submission_deadline": "2020-01-01T00:00:00Z"}, 200, "")
	step("start judging", org, "POST", E+"/stage", map[string]string{"stage": "judging"}, 200, `"judging"`)
	step("accept the judge link", jo, "POST", "/v1/hack/judge/"+code(field(ev, "organiser", "judge_url")), map[string]any{"accept_coc": true}, 200, `"role":"judge"`)
	var rubric struct{ Criteria []struct{ ID string } }
	json.Unmarshal([]byte(step("the rubric", jo, "GET", E+"/rubric", nil, 200, "criteria").Body), &rubric)
	scores := []map[string]any{}
	for _, c := range rubric.Criteria {
		scores = append(scores, map[string]any{"criterion_id": c.ID, "points": 4})
	}
	step("score", jo, "PUT", E+"/judge/scores/lamps", map[string]any{"scores": scores, "comment": "Bright."}, 200, "Bright.")
	step("results stage", org, "POST", E+"/stage", map[string]string{"stage": "results"}, 200, `"results"`)
	step("publish results", org, "POST", E+"/results/publish", map[string]any{}, 200, `"published":true`)
	step("the team's result", ann, "GET", E+"/my-results", nil, 200, "Bright.")
	step("end", org, "POST", E+"/stage", map[string]string{"stage": "archived"}, 200, `"archived"`)

	for _, p := range []hacktest.Person{org, ann, jo} {
		step("Your events after the end", p, "GET", "/v1/hack/events", nil, 200, `"stage":"archived"`)
	}
	step("no change after the end", ann, "PUT", E+"/entry", map[string]any{"title": "Later"}, 409, "")
	step("no way back from Ended", org, "POST", E+"/stage", map[string]string{"stage": "results"}, 409, "")
	nobody := k.Browser()
	if r := testkit.Call(t, nobody, "GET", hacktest.App+"/e/trip", nil); r.Status != 200 || !strings.Contains(r.Body, "Lamps") {
		t.Errorf("the event page after the end: %d", r.Status)
	}
	if r := testkit.Call(t, nobody, "GET", "https://lamps--trip."+hacktest.Domain+"/", nil); r.Status != 200 || !strings.Contains(r.Body, "Lamps for the village") {
		t.Errorf("the team site after the end: %d %.200s", r.Status, r.Body)
	}
}
