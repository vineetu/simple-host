package tools_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"simplehost/core/testkit"
	platformmcp "simplehost/mcp"
	"simplehost/products/hack/core/hacktest"
	hacktools "simplehost/products/hack/tools"
)

// Classify the routed operation independently of the row's declared labels.
// GETs read existing state. PUT, PATCH and DELETE have their platform meanings.
// Some event POSTs also replace state, and a few PUTs mint something on each call.
func routeHints(route testkit.ToolRoute) testkit.ToolHints {
	h := testkit.PlatformRouteHints(route)
	if route.Method == "GET" {
		return h
	}
	path := strings.TrimPrefix(strings.TrimPrefix(route.Pattern, route.Method+" "), "/v1/hack/events/{slug}")
	switch path {
	case "/stage", "/leave", "/teams/leave", "/teams/join", "/teams/{team}/members",
		"/requests/{id}/accept", "/requests/{id}/decline", "/applications/{user}/decision",
		"/teams/{team}/entry/include", "/teams/{team}/entry/exclude", "/conflicts",
		"/notices/seen", "/assignments/generate", "/teams/fill", "/v1/hack/invites/{id}/accept":
		h.Destructive, h.Idempotent = true, true
	case "/teams", "/teams/{team}/requests", "/teams/{team}/invites":
		// Joining a team clears outstanding requests, including when opposite offers meet.
		h.Destructive = true
	case "/codes/{kind}", "/teams/{team}/link", "/results/publish", "/teams/{team}/takedown":
		h.Destructive, h.Idempotent = true, false
	case "/teams/{team}/restore", "/v1/hack/join/{code}", "/v1/hack/judge/{code}", "/apply":
		h.Idempotent = true
	case "/announcements":
		h.Destructive = strings.Contains(route.Body, `"pinned":true`) // replaces the previous pin
	case "/entry", "/entry/screenshot", "/judge/scores/{team}":
		// Entries expose the new edit time. Scores are ordered by edit time
		// when the team’s comments are collected for publication.
		h.Idempotent = false
	case "/rubric", "/icon", "/takedown":
		// New criteria without ids, a new icon URL, or a new takedown timestamp.
		h.Idempotent = route.Method == "DELETE"
	case "":
		if strings.Contains(route.Body, `"submission_deadline":"now"`) {
			h.Idempotent = false
		}
	}
	switch path {
	case "", "/content", "/tracks", "/website", "/icon", "/directory", "/stage", "/registration",
		"/results", "/results/publish", "/voting", "/entry", "/entry/screenshot", "/teams/{team}/entry/include",
		"/announcements", "/announcements/{id}", "/teams/{team}", "/takedown", "/teams/{team}/restore":
		// These changes can put text, images, entries or a site on a public page.
		h.OpenWorld = true
	case "/leave", "/teams/leave", "/teams/{team}/members", "/teams/{team}/members/{user}", "/people/{user}", "/v1/hack/invites/{id}/accept":
		// Organiser acceptance also removes an existing participant membership.
		h.OpenWorld = true // last member cleanup may remove a public site
	case "/teams/{team}/deadline":
		h.OpenWorld = true // setting or clearing the override can schedule team reminders
	case "/judging/settings":
		h.OpenWorld = strings.Contains(route.Body, `"judging_ends_at":`) // judge reminders
	case "/organisers", "/applications/{user}/decision", "/team/messages", "/team-messages", "/reminders":
		h.OpenWorld = true // mail to event members or an invited address
		if route.Method == "POST" {
			h.Destructive = true // a sent email cannot be unsent
		}
	case "/v1/sites/{site}/notifications":
		h.OpenWorld = true // deliveries to the caller's URL
		h.Destructive = route.Method == "POST"
	case "/export/{file}/link":
		h.OpenWorld = true // fresh bearer link to private files
	}
	return h
}

// Trace the branches of the real tool handlers. Stub the inner HTTP responses so
// that the first read/write succeeds even for mutually exclusive roles and stages.
// Resolve every request against the real mounted router before answering it.
func TestHackToolAnnotationsFollowTheRule(t *testing.T) {
	k := hacktest.Start(t)
	p := k.Person(t, "auditor")
	k.Exec(t, "UPDATE people SET operator=true WHERE id=$1", p.ID)
	listed := mcp(t, k, p, "tools/list", nil)["tools"].([]any)
	// The platform route test exercises the original platform handlers.
	hints := func(r platformmcp.Tool) testkit.ToolHints {
		return testkit.ToolHints{ReadOnly: r.ReadOnly, Destructive: r.Destructive, OpenWorld: r.OpenWorld, Idempotent: r.Idempotent}
	}
	inherited := map[string]testkit.ToolHints{}
	for _, r := range platformmcp.HostTools {
		want := hints(r)
		switch r.Name {
		case "download_my_data":
			want.Destructive = true // irreversible email
		case "delete_account", "take_site_offline", "allow_only_named_people", "add_site_viewers",
			"run_sql", "add_row", "change_row", "delete_row", "set_value", "delete_value", "save_file", "delete_file":
			want.OpenWorld = true // public site availability or publicly readable data can change
		}
		inherited[r.Name] = want
	}
	for _, r := range hacktools.Table(k.App.Config.SupportContact()).MountedRows() {
		if !strings.HasPrefix(r.Name, "hack_") {
			if original, ok := inherited[r.Name]; !ok || original != hints(r) {
				t.Errorf("%s: hints differ from its platform routes", r.Name)
			}
		}
	}
	original := k.App.Routes.Platform
	probe := http.NewServeMux()
	probe.Handle("POST /mcp", original)
	var routes []testkit.ToolRoute
	probe.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, pattern := original.Handler(r)
		if !strings.HasPrefix(pattern, r.Method+" /v1/") {
			t.Errorf("no mounted route for %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		routes = append(routes, testkit.ToolRoute{Method: r.Method, Pattern: pattern, Body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "{}")
	})
	k.App.Routes.Platform = probe
	defer func() { k.App.Routes.Platform = original }()
	variants := map[string][]map[string]any{
		"hack_preview_link":         {{"kind": "judge"}, {"kind": "event"}, {"kind": "team"}, {"kind": "organiser"}},
		"hack_set_judging_settings": {{"judging_ends_at": "2027-01-10T12:00:00Z"}},
		"hack_accept_link":          {{"kind": "judge"}, {"kind": "event"}, {"kind": "organiser"}},
		"hack_answer_request":       {{"answer": "withdraw"}, {"answer": "decline"}},
		"hack_set_conflict":         {{"on": false}},
		"hack_take_down_team_site":  {{"on": false}},
		"hack_set_entry_excluded":   {{"excluded": false}},
		"hack_set_event_icon":       {{"image_base64": "eA=="}},
		"hack_update_entry":         {{"card": arguments{"title": "Project"}, "screenshot_base64": "eA=="}},
		"hack_assign_judges":        {{"grid": []any{}}, {"apply": true}},
		"hack_fill_teams":           {{"apply": true}},
		"hack_update_event":         {{"changes": map[string]any{"submission_deadline": "now"}}},
		"hack_post_announcement":    {{"pinned": true}},
		"hack_get_team_messages":    {{"team": ""}},
		"hack_message_team":         {{"team_ids": []string{"a"}}},
	}
	for _, item := range listed {
		row := item.(map[string]any)
		name := row["name"].(string)
		if !strings.HasPrefix(name, "hack_") {
			inherited[name].Check(t, name, row["annotations"].(map[string]any))
			continue
		}
		t.Run(name, func(t *testing.T) {
			routes = nil
			for _, extra := range append([]map[string]any{nil}, variants[name]...) {
				args := map[string]any{"slug": "event", "team": "team", "code": "code", "id": "id", "kind": "join", "user": "user"}
				for k, v := range extra {
					args[k] = v
				}
				first := len(routes)
				if res := call(t, k, p, name, args); res["isError"] == true {
					t.Fatalf("route refused: %v", res)
				}
				writes := 0
				for _, r := range routes[first:] {
					if !routeHints(r).ReadOnly {
						writes++
					}
				}
				if writes > 1 {
					t.Errorf("one tool call replayed %d writing requests: %v", writes, routes[first:])
				}
			}
			if len(routes) == 0 {
				t.Fatal("no route observed")
			}
			want := testkit.ToolHints{ReadOnly: true, Idempotent: true}
			for _, r := range routes {
				want.Include(routeHints(r))
			}
			want.Check(t, name, row["annotations"].(map[string]any))
		})
	}
}
