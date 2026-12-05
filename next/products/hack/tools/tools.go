// Package tools is Simple Hack's table for AI apps (HK3 SPEC b1 "tools"):
// one row per Hack tool, each in tools/rows_<package>.go and written by
// that package's builder, plus the platform rows Simple Hack exposes,
// picked by name. A row replays its route as the caller, so no tool does
// what its route does not.
package tools

import (
	"net/url"
	"simplehost/mcp"
)

// Platform names the platform operations this product offers.
var Platform = []string{"who_am_i", "download_my_data", "delete_account",
	"get_site", "publish_site", "read_site_file",
	"take_site_offline", "put_site_online", "rollback_site",
	"open_site_to_anyone", "allow_only_named_people", "add_site_viewers", "remove_site_viewers",
	"set_notifications",
	"run_sql", "set_data_rules", "get_recipe", "admin_overview", "set_hold",
	"list_rows", "read_row", "add_row", "change_row", "delete_row", "list_values", "read_value",
	"set_value", "delete_value", "list_files", "save_file", "delete_file", "list_tables", "query_sql"}

// Instructions is what an AI app reads first.
const Instructions = "Simple Hack runs hackathons on simple-hack.app: organisers, participants and judges of an event. " +
	"Start with hack_list_events. Read before you change, and relay refusals as they come. " +
	"A team's project is a website at <team>--<event>.simple-hack.app: hack_get_team_site names it, then publish it with publish_site. " +
	"To edit individual pages, pass keep_other_files: true to publish_site so the team’s other files stay live."

// Table declares the AI connection. MountedRows is the offered inventory.
func Table(supportContact string) mcp.Table {
	t := mcp.Table{Instructions: Instructions, Screens: Screens}
	for _, row := range rows {
		t.Rows = append(t.Rows, declaredOnly(row))
	}
	for _, picked := range mcp.Pick(mcp.HostTools, Platform...) {
		t.Rows = append(t.Rows, platformTool(picked, supportContact))
	}
	return t
}

// platformTool adapts the selected copy to this product's site model and public effects.
func platformTool(row mcp.Tool, supportContact string) mcp.Tool {
	switch row.Name {
	case "run_sql", "add_row", "change_row", "delete_row", "set_value", "delete_value", "delete_file":
		row.OpenWorld = true // rules can make the affected data public
	case "save_file":
		row.OpenWorld = true
		row.About = "Save a file in a team's site namespace using its site and event owner. Replaces the file at that path. Public file rules can make it visible to everyone."
	case "take_site_offline", "allow_only_named_people", "add_site_viewers":
		row.OpenWorld = true // can withdraw a publicly accessible site
	case "delete_account":
		row.OpenWorld = true // leaving can delete the last member's team site
		row.About = "Permanently delete your sign-in, keys, connections and memberships. Hand over or end any active event you organise alone first. If you are the last member of a team before its deadline, deleting your account deletes that team, its entry and site. Event records, scores and surviving teams’ entries and sites can remain. Confirm before deleting."
	case "download_my_data":
		row.Destructive = true // an emailed link cannot be recalled
		row.About = "Confirm before emailing a seven-day download link to your account address. The ZIP contains account details and your teams’ sites, files and saved data. For event records, ask the organiser for exports or email " + supportContact + "."
	case "who_am_i":
		row.View = func(_ *mcp.Call, v map[string]any) map[string]any {
			for _, key := range []string{"keys", "apps", "devices"} {
				items, _ := v[key].([]any)
				for i, item := range items {
					m, _ := item.(map[string]any)
					items[i] = map[string]any{"name": m["name"]}
				}
			}
			return v
		}
	case "get_recipe":
		row.About = "Get a working page and saved-data setup for an existing team site. Use the site name and event owner from hack_get_team_site."
		row.Input = in("topic!", enum("Page type.", "inbox", "public", "personal", "comments", "portal", "gallery"), "site!", str("The site name."), "owner!", str("The event slug."))
		row.Route = func(c *mcp.Call) (string, string, any, error) {
			return "GET", "/v1/recipes/" + url.PathEscape(c.Str("topic")) + "?" + url.Values{"site": {c.Str("site")}, "owner": {c.Str("owner")}}.Encode(), nil, nil
		}
	}
	return row
}

// declaredOnly makes a Simple Hack tool answer only the fields its output
// schema declares: whatever else the website's route returns for the screens
// (internal ids, bookkeeping) never reaches an AI app. A row's own View runs
// first. A file answer is left as it is.
func declaredOnly(row mcp.Tool) mcp.Tool {
	declared, _ := row.Output["properties"].(map[string]any)
	if _, file := declared["content_base64"]; len(declared) == 0 || file {
		return row // a file answer is built whole (its image block included)
	}
	own := row.View
	row.View = func(c *mcp.Call, v map[string]any) map[string]any {
		if own != nil {
			v = own(c, v)
		}
		for key := range v {
			if _, ok := declared[key]; !ok {
				delete(v, key)
			}
		}
		return v
	}
	return row
}
