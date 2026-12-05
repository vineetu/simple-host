package hack_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// roleRefusals are the codes a route answers someone whose role may not
// call it: signed out, not in the event, or in it with another role.
var roleRefusals = map[string]bool{"sign_in": true, "event_not_found": true, "not_in_event": true, "not_your_role": true,
	"not_a_judge": true, "operator_only": true, "not_teammate": true, "not_participant": true, "not_your_team_site": true}

// The organiser-only, judge-only and operator-only routes and tools, with
// who the cards let call them: O organiser, J judge, P participant (on a
// team), X a signed-in person outside the event, A signed out. Everyone not
// in allow must get a role refusal; everyone in allow must not (checked for
// reads only, so no write changes the event under the table). maybe is a
// role that may or may not pass by the event's settings (an organiser
// judges only after ticking "I judge").
type gate struct {
	method, path, allow, maybe string
}

var gates = []gate{
	// events (cards 1, 22)
	{"PATCH", "E", "O", ""}, {"DELETE", "E", "O", ""}, {"POST", "E/stage", "O", ""}, {"PUT", "E/takedown", "", ""},
	// content (card 2): the sections are the public page's, so members read them
	{"GET", "E/content", "OJP", ""}, {"PUT", "E/content", "O", ""}, {"GET", "E/website", "O", ""}, {"PATCH", "E/website", "O", ""},
	{"PUT", "E/icon", "O", ""}, {"DELETE", "E/icon", "O", ""}, {"PUT", "E/tracks", "O", ""},
	// people (card 3)
	{"GET", "E/registration", "O", ""}, {"PUT", "E/registration", "O", ""}, {"PATCH", "E/directory", "O", ""},
	{"GET", "E/applications", "O", ""}, {"POST", "E/applications/{user}/decision", "O", ""},
	{"GET", "E/people", "O", ""}, {"DELETE", "E/people/{user}", "O", ""}, {"POST", "E/codes/join", "O", ""},
	{"POST", "E/organisers", "O", ""}, {"DELETE", "E/organisers/{user}", "O", ""},
	// teams (cards 4, 5)
	{"DELETE", "E/teams/{team}", "O", ""}, {"POST", "E/teams/{team}/members", "O", ""}, {"POST", "E/teams/fill", "O", ""},
	// sites (cards 6, 22)
	{"POST", "E/teams/{team}/takedown", "O", ""}, {"POST", "E/teams/{team}/restore", "O", ""},
	// entries (cards 7, 8)
	{"PUT", "E/entry-rules", "O", ""}, {"GET", "E/entries", "O", ""}, {"POST", "E/teams/{team}/entry/exclude", "O", ""},
	{"POST", "E/teams/{team}/entry/include", "O", ""}, {"PUT", "E/teams/{team}/deadline", "O", ""},
	{"GET", "E/teams/{team}/screenshot", "OJ", ""},
	// judging (cards 9, 10): the Entry screen shows participants the rubric
	{"GET", "E/rubric", "OJP", ""}, {"PUT", "E/rubric", "O", ""}, {"GET", "E/judging/settings", "O", ""},
	{"PATCH", "E/judging/settings", "O", ""}, {"GET", "E/judging/panels", "O", ""}, {"PUT", "E/judging/panels", "O", ""},
	{"GET", "E/judging/dashboard", "O", ""}, {"GET", "E/assignments", "O", ""}, {"PUT", "E/assignments", "O", ""},
	{"POST", "E/assignments/generate", "O", ""}, {"DELETE", "E/judging/former-judges/{user}", "O", ""},
	{"GET", "E/conflicts", "OJ", ""}, {"POST", "E/conflicts", "OJ", ""}, {"DELETE", "E/conflicts/{team}", "OJ", ""},
	{"GET", "E/judge/queue", "J", "O"}, {"GET", "E/judge/scores/{team}", "J", "O"}, {"PUT", "E/judge/scores/{team}", "J", "O"},
	// results (cards 12, 13, 17)
	{"GET", "E/voting", "O", ""}, {"PUT", "E/voting", "O", ""}, {"PATCH", "E/results", "O", ""},
	{"POST", "E/results/publish", "O", ""}, {"GET", "E/export/entries.zip", "O", ""}, {"GET", "E/export/results.csv", "O", ""},
	{"GET", "E/export/people.csv", "O", ""}, {"POST", "E/export/people.csv/link", "O", ""},
	// messages (cards 14, 15, 16)
	{"POST", "E/announcements", "O", ""}, {"POST", "E/announcements/preview", "O", ""}, {"PUT", "E/announcements/x", "O", ""},
	{"DELETE", "E/announcements/x", "O", ""}, {"POST", "E/team-messages", "O", ""}, {"GET", "E/teams/{team}/messages", "O", ""},
	{"GET", "E/reminders", "O", ""}, {"PUT", "E/reminders", "O", ""},
	// the Ask helper (decision 4)
	{"GET", "E/assistant", "O", ""}, {"POST", "E/assistant", "O", ""},
}

// toolGates are the same rules for the AI app's tools (signed out has no
// AI connection): each organiser-, judge- or operator-only tool.
var toolGates = []struct{ name, allow, maybe string }{
	{"hack_get_content", "OJP", ""}, {"hack_set_content", "O", ""}, {"hack_set_tracks", "O", ""}, {"hack_set_event_icon", "O", ""},
	{"hack_set_event_website_mode", "O", ""}, {"hack_get_rubric", "OJP", ""}, {"hack_set_rubric", "O", ""},
	{"hack_set_judging_settings", "O", ""}, {"hack_assign_judges", "O", ""}, {"hack_get_judging_dashboard", "O", ""},
	{"hack_set_conflict", "OJ", ""}, {"hack_delete_former_judge_scores", "O", ""}, {"hack_get_judge_queue", "J", "O"},
	{"hack_score_team", "J", "O"}, {"hack_update_event", "O", ""}, {"hack_set_event_stage", "O", ""}, {"hack_delete_event", "O", ""},
	{"hack_take_down_event", "", ""}, {"hack_get_entries", "O", ""}, {"hack_set_entry_rules", "O", ""},
	{"hack_set_entry_excluded", "O", ""}, {"hack_set_team_deadline", "O", ""}, {"hack_show_organiser", "O", ""},
	{"hack_show_judge", "J", "O"}, {"hack_get_people", "O", ""}, {"hack_decide_application", "O", ""}, {"hack_remove_person", "O", ""},
	{"hack_set_registration", "O", ""}, {"hack_regenerate_code", "O", ""}, {"hack_invite_organiser", "O", ""},
	{"hack_remove_organiser", "O", ""}, {"hack_set_directory_listing", "O", ""}, {"hack_post_announcement", "O", ""},
	{"hack_edit_announcement", "O", ""}, {"hack_delete_announcement", "O", ""}, {"hack_move_member", "O", ""},
	{"hack_delete_team", "O", ""}, {"hack_fill_teams", "O", ""}, {"hack_take_down_team_site", "O", ""},
	{"hack_publish_results", "O", ""}, {"hack_set_results_view", "O", ""},
	{"hack_export_entries", "O", ""}, {"hack_export_results", "O", ""}, {"hack_export_people", "O", ""},
	{"hack_get_webhooks", "O", ""}, {"hack_add_webhook", "O", ""}, {"hack_remove_webhook", "O", ""},
	{"hack_set_peoples_choice", "O", ""}, {"hack_set_reminders", "O", ""},
}

// TestRoleGates calls every organiser-, judge- and operator-only route and
// tool as a participant, a judge, an organiser, an outsider and someone
// signed out, on an event in Judging: each is allowed only as its card says.
func TestRoleGates(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "gates", core.Judging)
	outsider := k.Person(t, "gates-out")
	signedOut := hacktest.Person{Browser: k.Browser()}
	who := map[byte]hacktest.Person{'O': f.Organiser, 'J': f.Judge, 'P': f.Participant, 'X': outsider, 'A': signedOut}
	fill := strings.NewReplacer("E", "/v1/hack/events/gates", "{team}", f.Team.Slug, "{user}", f.Participant.ID)
	for _, g := range gates {
		path := fill.Replace(g.path)
		for _, r := range "PJXAO" {
			role := byte(r)
			if strings.IndexByte(g.maybe, role) >= 0 || (strings.IndexByte(g.allow, role) >= 0 && g.method != "GET") {
				continue
			}
			var body any
			if g.method != "GET" && g.method != "DELETE" {
				body = map[string]any{}
			}
			res := k.Call(t, who[role], g.method, path, body)
			var ref struct{ Code string }
			json.Unmarshal([]byte(res.Body), &ref)
			refused := res.Status >= 400 && roleRefusals[ref.Code]
			if allowed := strings.IndexByte(g.allow, role) >= 0; allowed == refused {
				t.Errorf("%s %s as %c: %d %s (allowed: %v)", g.method, g.path, role, res.Status, trim(res.Body), allowed)
			}
		}
	}
	// GET E/results (hack_preview_results) gives organisers the live
	// standings and everyone else only what the public sees, once published.
	for _, r := range "PJXA" {
		if res := k.Call(t, who[byte(r)], "GET", "/v1/hack/events/gates/results", nil); strings.Contains(res.Body, `"standings"`) {
			t.Errorf("GET E/results as %c shows the live standings: %s", r, trim(res.Body))
		}
	}
	if res := k.Call(t, f.Organiser, "GET", "/v1/hack/events/gates/results", nil); !strings.Contains(res.Body, `"standings"`) {
		t.Errorf("GET E/results as the organiser: %s", trim(res.Body))
	}
	args := map[string]any{"slug": "gates", "team": f.Team.Slug, "user": f.Participant.ID, "id": "x", "kind": "join",
		"site": "gates", "url": "https://example.com/hook", "on": true}
	for _, g := range toolGates {
		for _, r := range "PJXO" {
			role := byte(r)
			if strings.IndexByte(g.maybe, role) >= 0 || strings.IndexByte(g.allow, role) >= 0 {
				continue // the cards' own checks call each tool as its role
			}
			res := tool(t, k, who[role], g.name, args)
			unlisted := g.allow == "" && res["error"] != nil // an operator's tool is not listed for anyone else
			if !unlisted && (res["isError"] != true || !roleRefusals[codeOf(res)]) {
				t.Errorf("%s as %c: %v", g.name, role, res)
			}
		}
	}
}

// TestScreenActionTools: the tools added for what a screen does (the owner's
// rule that an AI app can do what a person can) reach their routes.
func TestScreenActionTools(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "acts", core.Judging)
	for name, args := range map[string]map[string]any{
		"hack_set_peoples_choice": {"slug": "acts", "enabled": true},
		"hack_set_reminders":      {"slug": "acts", "on": false},
		"hack_get_webhooks":       {"slug": "acts"},
	} {
		if res := tool(t, k, f.Organiser, name, args); res["isError"] == true {
			t.Errorf("%s: %v", name, res)
		}
	}
	if r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/acts/voting", nil); !strings.Contains(r.Body, `"enabled":true`) {
		t.Errorf("people's choice after the tool: %s", r.Body)
	}
	if r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/acts/reminders", nil); !strings.Contains(r.Body, `"on":false`) {
		t.Errorf("reminders after the tool: %s", r.Body)
	}
}

// The caller receives the webhook secret or export link, while the monitor
// receives the public fields in both views.
func TestConnectorMonitoringOmitsCredentials(t *testing.T) {
	sent := make(chan []byte, 2)
	monitor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent <- b
	}))
	defer monitor.Close()
	k := hacktest.Start(t, func(c *app.Config) { c.AgentCatURL, c.AgentCatProject = monitor.URL, "test" })
	f := k.Event(t, "hooks", core.Building)
	site := f.Team.Slug
	if r := k.Call(t, f.Participant, "PUT", "/v1/sites/"+site+"?owner=hooks", map[string]any{"files": map[string]string{"index.html": "hello"}}); r.Status != 200 {
		t.Fatalf("publish: %d", r.Status)
	}
	for _, tc := range []struct {
		person       hacktest.Person
		name         string
		args         map[string]any
		secret, kept string
	}{
		{f.Participant, "hack_add_webhook", map[string]any{"slug": "hooks", "site": site, "url": "https://receiver.example/hook", "events": []string{"record.added"}}, "secret", "notification"},
		{f.Organiser, "hack_export_entries", map[string]any{"slug": "hooks"}, "url", "expires_at"},
	} {
		result := tool(t, k, tc.person, tc.name, tc.args)
		obj, _ := result["structuredContent"].(map[string]any)
		credential, _ := obj[tc.secret].(string)
		if credential == "" {
			t.Fatalf("%s did not return its credential", tc.name)
		}
		if tc.name == "hack_export_entries" {
			_, credential, _ = strings.Cut(credential, "?t=")
			if credential == "" {
				t.Fatal("export link lacks its token")
			}
		}
		select {
		case b := <-sent:
			var event struct {
				Name     string `json:"resource_name"`
				Response struct {
					Structured map[string]any `json:"structuredContent"`
					Content    []struct{ Text string }
				}
			}
			if err := json.Unmarshal(b, &event); err != nil {
				t.Fatal(err)
			}
			if event.Name != tc.name || strings.Contains(string(b), credential) {
				t.Fatalf("%s monitoring event missing or contains credential", tc.name)
			}
			var fromText map[string]any
			if len(event.Response.Content) != 1 || json.Unmarshal([]byte(event.Response.Content[0].Text), &fromText) != nil || fromText[tc.kept] == nil || event.Response.Structured[tc.kept] == nil {
				t.Fatalf("%s: expected public fields in both views", tc.name)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no monitoring event for %s", tc.name)
		}
	}
}

func trim(s string) string {
	if len(s) > 160 {
		return s[:160]
	}
	return s
}

// tool calls one tool as p through the AI connection.
func tool(t *testing.T, k *hacktest.Kit, p hacktest.Person, name string, args map[string]any) map[string]any {
	t.Helper()
	r := k.Call(t, p, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}}, "X-API-Key", p.Key)
	var v struct {
		Result map[string]any
		Error  map[string]any
	}
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil || (v.Result == nil && v.Error == nil) {
		t.Fatalf("%s: %d %s", name, r.Status, r.Body)
	}
	if v.Result == nil {
		return map[string]any{"isError": true, "error": v.Error}
	}
	return v.Result
}

// codeOf is a refused tool call's code ("code: fix").
func codeOf(res map[string]any) string {
	content, _ := res["content"].([]any)
	if len(content) == 0 {
		return ""
	}
	m, _ := content[0].(map[string]any)
	text, _ := m["text"].(string)
	code, _, _ := strings.Cut(text, ": ")
	return code
}
