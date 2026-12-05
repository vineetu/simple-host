// Package tools is Simple Hack's table for AI apps (HK3 SPEC b1 "tools"):
// one row per Hack tool, each in tools/rows_<package>.go and written by
// that package's builder, plus the platform rows Simple Hack exposes,
// picked by name. A row replays its route as the caller, so no tool does
// what its route does not.
package tools

import (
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
func Table() mcp.Table {
	t := mcp.Table{Instructions: Instructions, Screens: Screens}
	t.Rows = append(t.Rows, rows...)
	t.Rows = append(t.Rows, mcp.Pick(mcp.HostTools, Platform...)...)
	return t
}
