// Package tools is Simple Hack's table for AI apps (HK3 SPEC b1 "tools"):
// one row per Hack tool, each in tools/rows_<package>.go and written by
// that package's builder, plus the platform rows Simple Hack exposes,
// picked by name. A row replays its route as the caller, so no tool does
// what its route does not.
package tools

import (
	"simplehost/app"
	"simplehost/mcp"
)

// Platform is the platform rows Simple Hack shows (SPEC b1 "18 platform
// rows, picked by name"), in its order. SPEC's change_site, set_site_access
// and data are families of rows on the platform, picked here as their rows;
// the saved-data rows are unlisted (find_tools and run_tool reach them).
var Platform = []string{"who_am_i", "download_my_data", "delete_account",
	"list_sites", "get_site", "publish_site", "create_upload_link", "read_site_file",
	"take_site_offline", "put_site_online", "rollback_site",
	"open_site_to_anyone", "require_passcode", "allow_only_named_people", "add_site_viewers", "remove_site_viewers",
	"site_stats", "set_notifications",
	"run_sql", "set_data_rules", "get_recipe", "admin_overview", "set_hold"}

// unlistedData is the saved-data family (SPEC's "data"), reached through run_tool.
var unlistedData = []string{"list_rows", "read_row", "add_row", "change_row", "delete_row", "list_values", "read_value",
	"set_value", "delete_value", "list_files", "save_file", "delete_file", "list_tables", "query_sql"}

// Instructions is what an AI app reads first.
const Instructions = "Simple Hack runs hackathons on simple-hack.app: organisers, participants and judges of an event. " +
	"Start with hack_list_events. Read before you change, and relay refusals as they come. " +
	"A team's project is a website at <team>--<event>.simple-hack.app: hack_get_team_site names it, then publish it with publish_site."

// Table is the AI connection's table.
func Table(a *app.App) mcp.Table {
	t := mcp.Table{Instructions: Instructions, Screens: Screens}
	t.Rows = append(t.Rows, rows...)
	for _, r := range mcp.Pick(mcp.HostTools, Platform...) {
		t.Rows = append(t.Rows, branded(a, r))
	}
	for _, r := range mcp.Pick(mcp.HostTools, unlistedData...) {
		r.Unlisted = true
		t.Rows = append(t.Rows, branded(a, r))
	}
	return t
}

// branded is a platform row with its words under Simple Hack's brand, and
// without Simple Host's in-chat screen (Simple Hack has its own two).
func branded(a *app.App, r mcp.Tool) mcp.Tool {
	r.Title, r.About, r.Screen = a.Branded(r.Title), a.Branded(r.About), ""
	return r
}
