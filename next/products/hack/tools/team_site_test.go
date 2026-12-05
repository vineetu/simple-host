package tools_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"simplehost/core/testkit"
	cw "simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

type arguments = map[string]any

func teamTool(t *testing.T, k *hacktest.Kit, p hacktest.Person, name string, args arguments) map[string]any {
	t.Helper()
	result := call(t, k, p, name, args)
	if result["isError"] == true {
		t.Fatalf("%s: %v", name, result)
	}
	return result
}

func privateSite(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) (arguments, string) {
	t.Helper()
	r := k.Call(t, f.Participant, "PUT", "/v1/sites/"+f.Team.Slug+"?owner="+f.Event.Slug, arguments{"files": arguments{"index.html": "project"}})
	if r.Status != 200 {
		t.Fatalf("publish: %d %s", r.Status, r.Body)
	}
	var published struct{ URL string }
	if err := json.Unmarshal([]byte(r.Body), &published); err != nil || published.URL == "" {
		t.Fatalf("published address: %s", r.Body)
	}
	args := arguments{"site": f.Team.Slug, "owner": f.Event.Slug, "namespace": "notes", "table": "notes", "key": "note", "id": 1}
	for _, sql := range []string{"CREATE TABLE notes (id INTEGER PRIMARY KEY, note TEXT)", "INSERT INTO notes VALUES (1, 'hello')"} {
		args["sql"] = sql
		teamTool(t, k, f.Participant, "run_sql", args)
	}
	delete(args, "sql")
	args["value"] = "private"
	teamTool(t, k, f.Participant, "set_value", args)
	return args, published.URL
}

func TestFormerParticipantHasNoTeamSiteAuthority(t *testing.T) {
	for slug, departure := range map[string]string{"roster-remove": "hack_remove_person", "roster-leave": "hack_leave_event"} {
		t.Run(departure, func(t *testing.T) {
			k := hacktest.Start(t)
			f := k.Event(t, slug, core.Building)
			args, address := privateSite(t, k, f)
			teamTool(t, k, f.Organiser, "hack_set_event_stage", arguments{"slug": slug, "stage": "judging"})
			who := f.Participant
			if departure == "hack_remove_person" {
				who = f.Organiser
			}
			teamTool(t, k, who, departure, arguments{"slug": slug, "user": f.Participant.ID})
			roster, err := core.JudgedRoster(t.Context(), k.App.DB, f.Team.ID)
			if err != nil || !slices.Contains(roster, f.Participant.ID) {
				t.Fatalf("judged roster: %v, %v", roster, err)
			}
			check := func() {
				t.Helper()
				owner, err := k.App.People.ActsFor(t.Context(), cw.Caller{ID: f.Participant.ID}, f.Team.ID)
				if err != nil || owner {
					t.Fatalf("former participant still has team authority: %v, %v", owner, err)
				}
				for _, name := range []string{"list_rows", "read_row", "list_values", "read_value", "list_files", "set_value"} {
					result := call(t, k, f.Participant, name, args)
					if result["isError"] != true || !strings.Contains(fmt.Sprint(result), "not_your_team_site") {
						t.Errorf("%s: expected team-site refusal, got %v", name, result)
					}
				}
				r := k.Call(t, f.Participant, "GET", "/v1/sites/"+f.Team.Slug+"?owner="+slug, nil)
				if r.Status != 403 {
					t.Errorf("site read: %d", r.Status)
				}
				r = testkit.Call(t, f.Participant.Browser, "GET", address+"v1/sites/"+f.Team.Slug+"/storage/kv/notes/keys/note", nil, "X-API-Key", f.Participant.Key)
				if r.Status != 403 {
					t.Errorf("owner-only value on site origin: %d %s", r.Status, r.Body)
				}
			}
			check()
			teamTool(t, k, f.Organiser, "hack_set_event_stage", arguments{"slug": slug, "stage": "building"})
			teamTool(t, k, f.Organiser, "hack_set_team_deadline", arguments{"slug": slug, "team": f.Team.Slug, "deadline": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)})
			check()
		})
	}
}

func TestFrozenSQLReads(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "sql-reads", core.Building)
	args, _ := privateSite(t, k, f)
	teamTool(t, k, f.Organiser, "hack_set_team_deadline", arguments{"slug": "sql-reads", "team": f.Team.Slug, "deadline": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)})
	for _, stage := range []string{"building", "judging"} {
		if stage == "judging" {
			teamTool(t, k, f.Organiser, "hack_set_event_stage", arguments{"slug": "sql-reads", "stage": stage})
		}
		delete(args, "sql")
		teamTool(t, k, f.Participant, "list_tables", args)
		args["sql"] = "SELECT note FROM notes"
		teamTool(t, k, f.Participant, "query_sql", args)
		r := k.Call(t, f.Participant, "POST", "/v1/sites/"+f.Team.Slug+"/storage/sqlite/notes/schema?owner=sql-reads", arguments{"sql": "CREATE TABLE later(id INTEGER)"})
		if r.Status != 409 || !strings.Contains(r.Body, "site_frozen") {
			t.Errorf("%s schema change: %d %s", stage, r.Status, r.Body)
		}
	}
}

func TestTeamSiteAddressArgument(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "by-address", core.Building)
	args, address := privateSite(t, k, f)
	for _, owner := range []string{"", f.Team.Slug} {
		delete(args, "owner")
		if owner != "" {
			args["owner"] = owner
		}
		result := call(t, k, f.Participant, "read_value", args)
		if result["isError"] != true || !strings.Contains(fmt.Sprint(result), "not_an_event_site") {
			t.Errorf("bare site with owner %q: %v", owner, result)
		}
	}
	args["owner"] = f.Event.Slug
	teamTool(t, k, f.Participant, "read_value", args)
	args["site"] = address
	for _, owner := range []string{"", f.Event.Slug} {
		delete(args, "owner")
		if owner != "" {
			args["owner"] = owner
		}
		result := teamTool(t, k, f.Participant, "read_value", args)
		if !strings.Contains(fmt.Sprint(result), "private") {
			t.Errorf("address resolved to wrong site: %v", result)
		}
	}
}
