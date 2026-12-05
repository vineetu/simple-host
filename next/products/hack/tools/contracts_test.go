package tools_test

import (
	"encoding/json"
	"fmt"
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
	t.Run("combined entry update", func(t *testing.T) { checkCombinedEntryUpdate(t, k, f) })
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
	dashboard := check(f.Organiser, "hack_get_judging_dashboard", nil)
	if coverage, ok := dashboard["coverage"].(arguments); !ok || coverage["min"] == nil || coverage["max"] == nil || coverage["target"] == nil || coverage["short"] == nil {
		t.Error("Start judging needs the dashboard's team coverage")
	}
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
	t.Run("team track uses returned slug", func(t *testing.T) { checkTeamTrackUsesReturnedSlug(t, k, f) })
	t.Run("event news in tool replies", func(t *testing.T) { checkEventNewsInToolReplies(t, k, f) })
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

func checkCombinedEntryUpdate(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) {
	t.Helper()
	const originalPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC"
	const replacementPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGNgYPgPAAEDAQAIicLsAAAAAElFTkSuQmCC"
	slug := f.Event.Slug
	for _, tc := range []struct {
		code  string
		card  arguments
		image string
	}{
		{"invalid_url", arguments{"title": "Changed", "video_url": "not-an-http-url"}, replacementPNG},
		{"invalid_track", arguments{"title": "Changed", "track": "unknown-track"}, replacementPNG},
		{"unsupported_image", arguments{"title": "Changed"}, "bm90IGFuIGltYWdl"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			saved := teamTool(t, k, f.Participant, "hack_update_entry", arguments{"slug": slug, "card": arguments{"title": "Original"}, "screenshot_base64": originalPNG})
			wantCard := saved["structuredContent"].(arguments)["entry"].(arguments)
			if wantCard["title"] != "Original" || wantCard["has_screenshot"] != true {
				t.Fatalf("combined save returned %v", wantCard)
			}
			result := call(t, k, f.Participant, "hack_update_entry", arguments{"slug": slug, "card": tc.card, "screenshot_base64": tc.image})
			if result["isError"] != true || !strings.Contains(fmt.Sprint(result["content"]), tc.code) {
				t.Fatalf("expected %s refusal, got %v", tc.code, result)
			}
			entry := teamTool(t, k, f.Participant, "hack_get_entry", arguments{"slug": slug})
			if got := entry["structuredContent"].(arguments)["entry"]; !reflect.DeepEqual(got, wantCard) {
				t.Errorf("refused update changed the card: got %v, want %v", got, wantCard)
			}
			shot := teamTool(t, k, f.Organiser, "hack_get_entry_screenshot", arguments{"slug": slug, "team": f.Team.Slug})
			if shot["structuredContent"].(arguments)["content_base64"] != originalPNG {
				t.Error("refused update replaced the screenshot")
			}
		})
	}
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

func checkTeamTrackUsesReturnedSlug(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) {
	var description any
	for _, item := range mcp(t, k, f.Participant, "tools/list", nil)["tools"].([]any) {
		row := item.(arguments)
		if row["name"] == "hack_update_team" {
			props := row["inputSchema"].(arguments)["properties"].(arguments)
			description = props["track"].(arguments)["description"]
		}
	}
	if description != "The track's slug from event.tracks or hack_get_content; send an empty string to clear it." {
		t.Errorf("track input: %v", description)
	}
	teamTool(t, k, f.Organiser, "hack_set_tracks", arguments{"slug": f.Event.Slug, "tracks": []arguments{{"slug": "learning", "name": "Learning"}}})
	content := teamTool(t, k, f.Participant, "hack_get_content", arguments{"slug": f.Event.Slug})["structuredContent"].(arguments)
	track := content["tracks"].([]any)[0].(arguments)
	for _, slug := range []string{track["slug"].(string), ""} {
		result := teamTool(t, k, f.Participant, "hack_update_team", arguments{"slug": f.Event.Slug, "team": f.Team.Slug, "track": slug})
		got := result["structuredContent"].(arguments)["team"].(arguments)["track"]
		if slug != "" && got != slug || slug == "" && got != nil && got != "" {
			t.Errorf("set track to %q: got %v", slug, got)
		}
	}
}

func checkEventNewsInToolReplies(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) {
	teamTool(t, k, f.Participant, "hack_message_team", arguments{"slug": f.Event.Slug, "text": "Where do we meet?"})
	teamTool(t, k, f.Organiser, "hack_post_announcement", arguments{"slug": f.Event.Slug, "title": "Welcome", "body": "The doors are open."})
	for _, tc := range []struct {
		name   string
		person hacktest.Person
		args   arguments
	}{
		{"hack_get_event", f.Organiser, arguments{"slug": f.Event.Slug}},
		{"hack_list_events", f.Organiser, arguments{}},
		{"hack_show_organiser", f.Organiser, arguments{"slug": f.Event.Slug}},
		{"hack_show_judge", f.Judge, arguments{"slug": f.Event.Slug}},
		{"hack_preview_link", f.Judge, arguments{"kind": "organiser"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := teamTool(t, k, tc.person, tc.name, tc.args)
			raw := k.Call(t, tc.person, "GET", "/v1/hack/events/"+f.Event.Slug, nil)
			var route struct {
				Needs []arguments `json:"needs_you"`
			}
			if err := json.Unmarshal([]byte(raw.Body), &route); err != nil {
				t.Fatal(err)
			}
			news := 0
			for _, n := range route.Needs {
				if n["kind"] == "news" {
					if n["id"] == nil || n["text"] == "" || n["dismissable"] != true {
						t.Fatal("invalid news fixture")
					}
					delete(n, "id")
					news++
				}
			}
			if news == 0 {
				t.Fatal("route has no news")
			}
			want, err := json.Marshal(route.Needs)
			if err != nil {
				t.Fatal(err)
			}
			var copy arguments
			if err := json.Unmarshal([]byte(r["content"].([]any)[0].(arguments)["text"].(string)), &copy); err != nil {
				t.Fatal(err)
			}
			for label, ev := range map[string]arguments{"text": copy, "structured": r["structuredContent"].(arguments)} {
				switch tc.name {
				case "hack_list_events", "hack_preview_link":
					ev = ev["events"].([]any)[0].(arguments)
				case "hack_show_organiser", "hack_show_judge":
					ev = ev["event"].(arguments)
				}
				got, err := json.Marshal(ev["needs_you"])
				if err != nil || string(got) != string(want) {
					t.Errorf("%s needs_you must preserve the route's notices with only news IDs removed", label)
				}
			}
		})
	}
}
