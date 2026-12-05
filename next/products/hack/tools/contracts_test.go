package tools_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// Exercise actual results, including nulls before deadlines and publication.
func TestEventToolContracts(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "tool-contract", core.Building)
	schemas := map[string]map[string]any{}
	for _, v := range mcp(t, k, f.Organiser, "tools/list", nil)["tools"].([]any) {
		r := v.(map[string]any)
		schemas[r["name"].(string)] = r
	}
	check := func(p hacktest.Person, name string, args map[string]any) map[string]any {
		t.Helper()
		if args == nil {
			args = map[string]any{}
		}
		args["slug"] = f.Event.Slug
		r := call(t, k, p, name, args)
		if r["isError"] == true {
			t.Fatalf("%s refused: %v", name, r["content"])
		}
		obj := r["structuredContent"].(map[string]any)
		var textCopy any
		block := r["content"].([]any)[0].(map[string]any)
		if name == "hack_get_entry_screenshot" {
			if block["type"] != "image" || block["data"] != obj["content_base64"] || block["mimeType"] != obj["content_type"] {
				t.Error("model did not receive the screenshot as an image")
			}
		} else if json.Unmarshal([]byte(block["text"].(string)), &textCopy) != nil || !reflect.DeepEqual(obj, textCopy) {
			t.Errorf("%s: text and structured content differ", name)
		}
		if errs := testkit.Validate(schemas[name]["outputSchema"].(map[string]any), obj, "$"); len(errs) > 0 {
			t.Errorf("%s: %v", name, errs)
		}
		return obj
	}
	const picture = "iVBORw0KGgoAAAANSUhEUgAAAHgAAABACAIAAABeLyRFAAAAnUlEQVR42u3csQ2AIBRAQTFOxih0TkTnKKzBCAxB4w4mENR7PQWXHwINoba+aXw7AtCgBRo0aIEGLdCrdvx58ymXx2uvM5poRwdogQYt0KBBCzRovfwJPvNlbKIdHQINWqBBg9bge/Qnr7cmGrRAgxZo0KAFGrRAgwYt0KBBIwANWqBBgxZo0AINGrRmFHzHZqJBCzRo0AINWqBX7QYGtw73Txnt2gAAAABJRU5ErkJggg=="
	for _, image := range []struct{ mime, data string }{
		{"image/png", picture},
		{"image/jpeg", "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0aHBwgJC4nICIsIxwcKDcpLDAxNDQ0Hyc5PTgyPC4zNDL/2wBDAQkJCQwLDBgNDRgyIRwhMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjL/wAARCAACAAIDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAf/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFAEBAAAAAAAAAAAAAAAAAAAAAP/EABQRAQAAAAAAAAAAAAAAAAAAAAD/2gAMAwEAAhEDEQA/AL+AD//Z"},
		{"image/webp", "UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoCAAIAAUAmJaQAA3AA/vz0AAA="},
	} {
		check(f.Participant, "hack_update_entry", map[string]any{"screenshot_base64": image.data})
		shot := check(f.Organiser, "hack_get_entry_screenshot", map[string]any{"team": f.Team.Slug})
		if shot["content_base64"] != image.data || shot["content_type"] != image.mime {
			t.Errorf("%s screenshot bytes or type changed", image.mime)
		}
	}
	if res := call(t, k, k.Person(t, "unrelated"), "hack_get_entry_screenshot", map[string]any{"slug": f.Event.Slug, "team": f.Team.Slug}); res["isError"] != true {
		t.Error("nonmember received an entry screenshot")
	}
	check(f.Participant, "hack_get_entry", nil)
	check(f.Participant, "hack_update_entry", map[string]any{"card": map[string]any{"title": "A project"}})
	check(f.Organiser, "hack_set_team_deadline", map[string]any{"team": f.Team.Slug, "deadline": ""})
	check(f.Organiser, "hack_get_teams", nil)
	check(f.Organiser, "hack_preview_results", nil)
	check(f.Organiser, "hack_preview_link", map[string]any{"kind": "team", "code": f.Team.LinkCode})
	check(f.Organiser, "hack_preview_link", map[string]any{"kind": "organiser"})
	event := check(f.Organiser, "hack_get_event", nil)
	join := event["organiser"].(map[string]any)["join_url"].(string)
	idx := strings.LastIndex(join, "/")
	check(k.Person(t, "visitor"), "hack_preview_link", map[string]any{"kind": "join", "code": join[idx+1:]})
	check(f.Participant, "hack_message_team", map[string]any{"text": "Is the hall open?"})
	thread := check(f.Participant, "hack_get_team_messages", nil)
	message := thread["messages"].([]any)[0].(map[string]any)
	if _, found := message["id"]; found || message["text"] != "Is the hall open?" {
		t.Error("unexpected message projection")
	}
	check(f.Organiser, "hack_set_judging_settings", map[string]any{"judging_ends_at": nil})
	for _, name := range []string{"hack_get_event", "who_am_i"} {
		v := check(f.Participant, name, nil)
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "last_used_at") || strings.Contains(string(b), f.Participant.ID) {
			t.Errorf("%s leaked diagnostic fields", name)
		}
	}
	site := map[string]any{"site": f.Team.Slug, "owner": f.Event.Slug}
	check(f.Participant, "publish_site", map[string]any{"site": f.Team.Slug, "owner": f.Event.Slug, "files": map[string]string{"index.html": "hello"}})
	got := check(f.Participant, "get_site", site)
	if got["owner"] != f.Event.Slug {
		t.Error("get_site owner cannot be reused")
	} else {
		check(f.Participant, "run_sql", map[string]any{"owner": got["owner"], "site": got["name"], "namespace": "main", "sql": "CREATE TABLE entries (id INTEGER PRIMARY KEY)"})
		check(f.Participant, "list_tables", map[string]any{"owner": got["owner"], "site": got["name"], "namespace": "main"})
		check(f.Participant, "publish_site", map[string]any{"site": got["name"], "owner": got["owner"], "files": map[string]string{"index.html": "updated"}})
	}
	r := call(t, k, f.Participant, "hack_add_webhook", map[string]any{"slug": f.Event.Slug, "site": f.Team.Slug, "url": "https://receiver.example/path", "events": []string{"record.added"}})
	b, _ := json.Marshal(r)
	if r["isError"] == true || strings.Contains(string(b), "whsec_") || r["structuredContent"].(map[string]any)["notification"] == nil {
		t.Error("webhook settings must be returned without a secret in either copy")
	}
	check(f.Organiser, "hack_set_results_view", map[string]any{"show_totals": true})
	for _, stage := range []string{"judging", "results"} {
		check(f.Organiser, "hack_set_event_stage", map[string]any{"stage": stage})
		if stage == "judging" {
			check(f.Judge, "hack_get_entry_screenshot", map[string]any{"team": f.Team.Slug})
		}
	}
	check(f.Organiser, "hack_publish_results", nil)
	check(f.Participant, "hack_get_results", nil)
	check(f.Judge, "hack_get_event", nil)
}

func TestTeamSiteRecipeExamples(t *testing.T) {
	k := hacktest.Start(t)
	p := k.Person(t, "builder")
	for _, topic := range []string{"personal", "inbox", "comments", "public", "gallery", "portal"} {
		res := call(t, k, p, "get_recipe", map[string]any{"site": "blue", "owner": "fair", "topic": topic})
		if res["isError"] == true {
			t.Fatalf("%s: refused", topic)
		}
		recipe := res["structuredContent"].(map[string]any)["text"].(string)
		for _, bad := range []string{"create_upload_link", "use data to delete", "One site per client", "client-patel"} {
			if strings.Contains(recipe, bad) {
				t.Errorf("%s contains %q", topic, bad)
			}
		}
		scoped := `"site": "blue", "owner": "fair"`
		if n := strings.Count(recipe, `"site": "blue"`); n == 0 || strings.Count(recipe, scoped) != n {
			t.Errorf("%s has unscoped examples", topic)
		}
	}
}

func TestEventToolInputs(t *testing.T) {
	k := hacktest.Start(t)
	p := k.Person(t, "organiser")
	definitions := map[string]map[string]any{}
	for _, v := range mcp(t, k, p, "tools/list", nil)["tools"].([]any) {
		r := v.(map[string]any)
		definitions[r["name"].(string)] = r["inputSchema"].(map[string]any)
	}
	for _, tc := range []struct{ name, good, bad string }{
		{"hack_update_event", `{"changes":{"submission_deadline":null}}`, `{"changes":{"team_size_max":true}}`},
		{"hack_set_content", `{"faq":[{"question":"Where?","answer":"Hall"}]}`, `{"sponsors":[{"tier":4}]}`},
		{"hack_set_tracks", `{"tracks":[{"slug":"city","name":"City"}]}`, `{"tracks":[{"slug":false}]}`},
		{"hack_set_registration", `{"questions":[{"prompt":"Which workshop?"}]}`, `{"questions":[{"required":"yes"}]}`},
		{"hack_update_entry", `{"card":{"title":"Hello","tools":["Go"],"maturity":"concept"}}`, `{"card":{"tools":"Go","maturity":"done"}}`},
		{"hack_set_entry_rules", `{"fields":{"code_url":"one_of"}}`, `{"fields":{"problem":"one_of"}}`},
		{"hack_set_rubric", `{"criteria":[{"name":"Idea","weight":100,"max_points":5}]}`, `{"criteria":[{"name":"Idea","weight":"100"}]}`},
		{"hack_set_judging_settings", `{"judging_ends_at":null,"panels":[{"judge_id":"j","track_id":"t"}]}`, `{"panels":[{"track_id":true}]}`},
		{"hack_assign_judges", `{"grid":[{"judge_id":"j","team_id":"t"}]}`, `{"grid":[{"team_id":"t"}]}`},
		{"hack_score_team", `{"team":"t","points":{"c":4}}`, `{"team":"t","points":{"c":1.5}}`},
		{"hack_publish_results", `{"rank_overrides":[{"team_id":"t","rank":1}]}`, `{"rank_overrides":[{"rank":true}]}`},
		{"hack_accept_link", `{"kind":"join","code":"c"}`, `{"kind":"team","code":"c"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range []string{tc.good, tc.bad} {
				var args map[string]any
				if err := json.Unmarshal([]byte(input), &args); err != nil {
					t.Fatal(err)
				}
				args["slug"] = "fair"
				errs := testkit.Validate(definitions[tc.name], args, "$")
				if (len(errs) == 0) != (input == tc.good) {
					t.Errorf("input %s: %v", input, errs)
				}
			}
		})
	}
}

// Approval copy must disclose the consequential branches before a tool is called.
func TestPublishedToolEffects(t *testing.T) {
	k := hacktest.Start(t)
	rows := mcp(t, k, k.Person(t, "reader"), "tools/list", nil)["tools"].([]any)
	descriptions := make(map[string]string)
	for _, value := range rows {
		row := value.(map[string]any)
		if row["name"] == "hack_add_webhook" {
			props := row["inputSchema"].(arguments)["properties"].(arguments)
			if got := props["storage"].(arguments)["description"]; got != "Only this saved-data namespace, using its name; leave out for all namespaces." {
				t.Errorf("webhook storage filter: %v", got)
			}
		}
		descriptions[row["name"].(string)] = strings.ToLower(row["description"].(string))
	}
	for name, effects := range map[string][]string{
		"hack_leave_team":            {"last member", "entry and site", "deadline", "confirm"},
		"hack_get_directory":         {"listed active events", "open", "closed"},
		"hack_set_directory_listing": {"stage", "applications_open", "public", "open"},
		"hack_create_team":           {"participant", "first member", "offers", "looking", "organiser", "empty team"}, "hack_join_team": {"requests", "deadline", "room"},
		"hack_move_member": {"last member", "entry", "site", "deadline", "confirm"}, "hack_remove_from_team": {"last member", "entry", "site", "deadline"},
		"hack_ask_to_join": {"matching invitation", "immediately"}, "hack_invite_to_team": {"matching request", "immediately"},
		"hack_leave_event": {"entry and site", "judge scores", "last organiser"}, "hack_remove_person": {"entry and site", "judge scores"},
		"hack_set_event_stage": {"emails judges", "ending is final"}, "hack_invite_organiser": {"email"},
		"hack_preview_link": {"team links", "pending invitations"}, "hack_accept_link": {"hack_join_team", "participant or judge", "team membership", "last member", "deadline", "entry", "site", "confirm"},
		"hack_set_email_updates": {"optional event", "sign-in"}, "delete_account": {"organise alone", "sites can remain", "last member", "deadline", "entry and site"},
		"download_my_data": {"email", "event records", "saved data"}, "hack_add_webhook": {"confirm", "destination", "website"},
	} {
		for _, effect := range effects {
			if !strings.Contains(descriptions[name], effect) {
				t.Errorf("%s omits %q", name, effect)
			}
		}
	}
}
