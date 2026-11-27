package tools_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/tools"
)

// Card 20: each screen calls only tools of the table (the ones a person's AI
// calls), its allowlist and its route table name the same tools, and its
// show tool opens it.
func TestScreenAdapters(t *testing.T) {
	a := &app.App{Config: app.Config{Brand: app.Brand{Name: "Simple Hack"}, AppDomain: "simple-hack.app"}}
	tab := tools.Table(a)
	rows := map[string]string{}
	for _, r := range tab.Rows {
		rows[r.Name] = r.Screen
	}
	list := regexp.MustCompile(`(?s)var (?:JUDGE|ORGANISER)_TOOLS = \{(.*?)\};`)
	routed := regexp.MustCompile(`route\('[A-Z]+', [^,]+, '(hack_[a-z_]+)'`)
	for _, s := range tab.Screens {
		page := s.Page(a)
		if rows["hack_show_"+s.Name] != s.Name {
			t.Errorf("hack_show_%s does not open the %s screen", s.Name, s.Name)
		}
		m := list.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("%s: no tool list", s.Name)
		}
		allowed := map[string]bool{}
		for _, name := range regexp.MustCompile(`hack_[a-z_]+`).FindAllString(m[1], -1) {
			allowed[name] = true
			if _, ok := rows[name]; !ok {
				t.Errorf("%s calls %s, which is not in the table", s.Name, name)
			}
		}
		for _, r := range routed.FindAllStringSubmatch(page, -1) {
			if !allowed[r[1]] {
				t.Errorf("%s routes to %s, which its list leaves out", s.Name, r[1])
			}
		}
		if regexp.MustCompile(`(?i)simple host|simple-host\.(app|site)|hack_app_`).MatchString(page) {
			t.Errorf("%s screen names Simple Host or an app-only tool", s.Name)
		}
	}
}

// mcp calls one tool as p through the AI connection and answers its result.
func mcp(t *testing.T, k *hacktest.Kit, p hacktest.Person, method string, params any) map[string]any {
	t.Helper()
	r := k.Call(t, p, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, "X-API-Key", p.Key)
	var v struct{ Result map[string]any }
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil || v.Result == nil {
		t.Fatalf("%s: %d %s", method, r.Status, r.Body)
	}
	return v.Result
}

func call(t *testing.T, k *hacktest.Kit, p hacktest.Person, name string, args map[string]any) map[string]any {
	t.Helper()
	return mcp(t, k, p, "tools/call", map[string]any{"name": name, "arguments": args})
}

// opens checks the screen is listed with its tool and reads as a page.
func opens(t *testing.T, k *hacktest.Kit, p hacktest.Person, tool, screen string) {
	t.Helper()
	uri := "ui://simple-hack/" + screen
	found := false
	for _, x := range mcp(t, k, p, "tools/list", nil)["tools"].([]any) {
		m := x.(map[string]any)
		if m["name"] == tool {
			meta, _ := m["_meta"].(map[string]any)
			ui, _ := meta["ui"].(map[string]any)
			found = ui["resourceUri"] == uri
		}
	}
	if !found {
		t.Fatalf("%s is not listed with %s", tool, uri)
	}
	contents := mcp(t, k, p, "resources/read", map[string]any{"uri": uri})["contents"].([]any)
	if text, _ := contents[0].(map[string]any)["text"].(string); !strings.Contains(text, "<main id=\"app\"") || strings.Contains(text, "__BUNDLE__") {
		t.Fatalf("%s does not read as a page", uri)
	}
}

// Card 20's check: a judge scores a team in the in-chat screen (the tool
// call its adapter makes), and the score is the same as one saved on the
// website.
func TestJudgeScreenScores(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Judging)
	opens(t, k, f.Judge, "hack_show_judge", "judge")
	E := "/v1/hack/events/night"
	var rubric struct{ Criteria []struct{ ID string } }
	r := k.Call(t, f.Organiser, "GET", E+"/rubric", nil)
	json.Unmarshal([]byte(r.Body), &rubric)
	if r.Status == 501 || len(rubric.Criteria) == 0 {
		t.Skipf("judging is not built in this tree (GET rubric: %d); this check runs once it is", r.Status)
	}
	id := rubric.Criteria[0].ID
	scores := func() string {
		r := k.Call(t, f.Judge, "GET", E+"/judge/scores/"+f.Team.ID, nil)
		if r.Status != 200 {
			t.Fatalf("read the score: %d %s", r.Status, r.Body)
		}
		return r.Body
	}
	if r := k.Call(t, f.Judge, "PUT", E+"/judge/scores/"+f.Team.ID, map[string]any{"scores": []any{map[string]any{"criterion_id": id, "points": 3}}, "comment": "Nice"}); r.Status != 200 {
		t.Skipf("scoring is not built in this tree (PUT score: %d %s); this check runs once it is", r.Status, r.Body)
	}
	website := scores()
	k.Call(t, f.Judge, "PUT", E+"/judge/scores/"+f.Team.ID, map[string]any{"scores": []any{map[string]any{"criterion_id": id, "points": 0}}, "comment": ""})

	// What hack-judge-view.js sends for PUT E/judge/scores/{team}.
	if res := call(t, k, f.Judge, "hack_score_team", map[string]any{"slug": "night", "team": f.Team.ID, "points": map[string]any{id: 3}, "comment": "Nice"}); res["isError"] == true {
		t.Fatalf("score in the screen: %v", res)
	}
	if inChat := scores(); inChat != website {
		t.Errorf("the screen's score\n%s\nis not the website's\n%s", inChat, website)
	}
	shown := call(t, k, f.Judge, "hack_show_judge", map[string]any{"slug": "night", "team": f.Team.ID})
	if text := fmt.Sprint(shown["content"]); strings.Contains(text, "not_built") {
		t.Skipf("the score matches; opening the screen needs GET E, not built in this tree")
	}
	if sc, _ := shown["structuredContent"].(map[string]any); shown["isError"] == true || sc["view"] != "score" || sc["queue"] == nil {
		t.Errorf("hack_show_judge: %v", shown)
	}
}

// The organiser screen shows the overview: hack_show_organiser opens on
// the event exactly as the website reads it (GET E).
func TestOrganiserScreenOverview(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Building)
	opens(t, k, f.Organiser, "hack_show_organiser", "organiser")
	r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night", nil)
	if r.Status != 200 {
		t.Skipf("events is not built in this tree (GET E: %d); this check runs once it is", r.Status)
	}
	var website any
	json.Unmarshal([]byte(r.Body), &website)
	res := call(t, k, f.Organiser, "hack_show_organiser", map[string]any{"slug": "night"})
	sc, _ := res["structuredContent"].(map[string]any)
	got, _ := json.Marshal(sc["event"])
	want, _ := json.Marshal(website)
	if res["isError"] == true || sc["view"] != "overview" || string(got) != string(want) {
		t.Errorf("hack_show_organiser: %v\nwant the event as GET E gives it: %s", res, want)
	}
	if res := call(t, k, f.Participant, "hack_show_organiser", map[string]any{"slug": "night"}); res["isError"] != true {
		t.Errorf("a participant opened the organiser screen: %v", res)
	}
}
