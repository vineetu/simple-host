package tools

import "simplehost/mcp"

// messages' rows (SPEC b1 messages: 8 tools). Phase 3B fills the schemas.
func init() {
	handle("hack_get_announcements", Read, "Read announcements", "The event's announcements, the pinned one first.",
		in("slug!", slug), out("announcements", list("Announcements.", object("An announcement."))), at("GET", E+"/announcements"))
	handle("hack_post_announcement", Change|Email, "Post an announcement", "Post to everyone in the event; also email it when asked. Ask before emailing.",
		in("slug!", slug, "text!", str("The announcement."), "email", boolean("Also email people with email updates on."), "pinned", boolean("Pin it on top.")),
		out("announcement", object("The announcement.")), at("POST", E+"/announcements", "text", "email", "pinned"))
	handle("hack_edit_announcement", Change, "Edit an announcement", "Edit an announcement. It is not emailed again.",
		in("slug!", slug, "id!", str("The announcement's id."), "text", str("The new text."), "pinned", boolean("Pinned.")),
		out("announcement", object("The announcement after.")), at("PUT", E+"/announcements/{id}", "text", "pinned"))
	handle("hack_delete_announcement", Destructive, "Delete an announcement", "Delete an announcement. Ask first.",
		in("slug!", slug, "id!", str("The announcement's id.")), out("deleted", boolean("Done.")), at("DELETE", E+"/announcements/{id}"))
	handle("hack_get_team_messages", Read, "Read team messages", "A team's thread with the organisers: your own team's, or for organisers any team's.",
		in("slug!", slug, "team", str("Organisers: the team.")), out("messages", list("The thread.", object("A message."))), teamThread)
	handle("hack_message_team", Change|Email, "Message the organisers or a team", "A teammate writes to the organisers; an organiser writes to one or more teams.",
		in("slug!", slug, "text!", str("The message."), "teams", list("Organisers: the teams.", str("A team."))),
		out("sent", integer("Threads written to.")), sendThread)
	handle("hack_dismiss_notices", Change, "Clear news", "Mark your news in the event as seen.",
		in("slug!", slug), out("cleared", boolean("Done.")), at("POST", E+"/notices/seen"))
	handle("hack_set_email_updates", Change, "Email updates", "Turn Simple Hack's emails to you on or off.",
		in("on!", boolean("On or off.")), out("email_updates", boolean("After.")), at("PATCH", "/v1/hack/preferences", "on"))
}

func teamThread(c *mcp.Call) (string, string, any, error) {
	if c.Str("team") != "" {
		return "GET", fill(c, E+"/teams/{team}/messages"), nil, nil
	}
	return "GET", fill(c, E+"/team/messages"), nil, nil
}

func sendThread(c *mcp.Call) (string, string, any, error) {
	if c.Arg("teams") != nil {
		return "POST", fill(c, E+"/team-messages"), c.Pick("text", "teams"), nil
	}
	return "POST", fill(c, E+"/team/messages"), c.Pick("text"), nil
}
