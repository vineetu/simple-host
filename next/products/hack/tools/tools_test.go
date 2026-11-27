package tools

import (
	"sort"
	"strings"
	"testing"

	"simplehost/app"
)

// spec is every Hack tool SPEC b1 names, by package (75), and the five an
// AI app needs for what a screen does (webhooks, people's choice, reminders).
var spec = map[string][]string{
	"events":   {"hack_list_events", "hack_create_event", "hack_get_event", "hack_update_event", "hack_set_event_stage", "hack_delete_event", "hack_take_down_event"},
	"content":  {"hack_get_content", "hack_set_content", "hack_set_tracks", "hack_set_event_icon", "hack_set_event_website_mode"},
	"people":   {"hack_preview_link", "hack_accept_link", "hack_get_people", "hack_decide_application", "hack_remove_person", "hack_set_registration", "hack_regenerate_code", "hack_invite_organiser", "hack_remove_organiser", "hack_leave_event", "hack_get_directory", "hack_set_directory_listing"},
	"teams":    {"hack_get_teams", "hack_create_team", "hack_join_team", "hack_update_team", "hack_remove_from_team", "hack_leave_team", "hack_new_team_link", "hack_move_member", "hack_delete_team", "hack_set_looking", "hack_ask_to_join", "hack_invite_to_team", "hack_answer_request", "hack_fill_teams"},
	"sites":    {"hack_get_team_site", "hack_take_down_team_site", "hack_get_webhooks", "hack_add_webhook", "hack_remove_webhook"},
	"entries":  {"hack_get_entry", "hack_update_entry", "hack_get_entries", "hack_set_entry_rules", "hack_set_entry_excluded", "hack_set_team_deadline", "hack_list_submissions"},
	"judging":  {"hack_get_rubric", "hack_set_rubric", "hack_set_judging_settings", "hack_assign_judges", "hack_get_judging_dashboard", "hack_set_conflict", "hack_delete_former_judge_scores", "hack_get_judge_queue", "hack_score_team"},
	"results":  {"hack_set_peoples_choice", "hack_get_voting", "hack_vote", "hack_preview_results", "hack_publish_results", "hack_set_results_view", "hack_get_results", "hack_export_entries", "hack_export_results", "hack_export_people"},
	"messages": {"hack_get_announcements", "hack_post_announcement", "hack_edit_announcement", "hack_delete_announcement", "hack_get_team_messages", "hack_message_team", "hack_dismiss_notices", "hack_set_reminders", "hack_set_email_updates"},
	"screens":  {"hack_show_organiser", "hack_show_judge"},
}

// TestToolTable: the table holds exactly SPEC's Hack tools, each with a
// title, a one-line description, an input schema and a declared output
// schema, and hints that follow its label; the platform rows SPEC picks are
// all there, under Simple Hack's words.
func TestToolTable(t *testing.T) {
	a := &app.App{Config: app.Config{Brand: app.Brand{Name: "Simple Hack"}, AppDomain: "simple-hack.app"}}
	tab := Table(a)
	var want, got []string
	for _, names := range spec {
		want = append(want, names...)
	}
	platform := map[string]bool{}
	for _, n := range append(append([]string{}, Platform...), unlistedData...) {
		platform[n] = true
	}
	for _, r := range tab.Rows {
		if platform[r.Name] {
			delete(platform, r.Name)
			if strings.Contains(r.About+r.Title, "Simple Host") {
				t.Errorf("%s says Simple Host", r.Name)
			}
			continue
		}
		got = append(got, r.Name)
		switch {
		case !strings.HasPrefix(r.Name, "hack_"):
			t.Errorf("%s: a Hack tool's name starts hack_", r.Name)
		case r.Title == "" || r.About == "" || strings.Contains(r.About, "\n"):
			t.Errorf("%s: a title and a one-line description", r.Name)
		case r.Input == nil || r.Input["type"] != "object":
			t.Errorf("%s: an input schema", r.Name)
		case r.Output == nil || r.Output["type"] != "object" || len(r.Output["properties"].(map[string]any)) == 0:
			t.Errorf("%s: a declared output schema", r.Name)
		case r.Route == nil:
			t.Errorf("%s: the route it replays", r.Name)
		case r.ReadOnly != r.Idempotent || r.ReadOnly && (r.Destructive || r.OpenWorld):
			t.Errorf("%s: its hints follow its label", r.Name)
		}
	}
	for n := range platform {
		t.Errorf("platform row %s is not in the table", n)
	}
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("Hack tools\n got %v\nwant %v", got, want)
	}
	if len(want) != 75+5 {
		t.Errorf("SPEC names 75 Hack tools and integration adds 5, this test %d", len(want))
	}
}
