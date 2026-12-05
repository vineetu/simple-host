package tools

import "simplehost/mcp"

// messages' rows (SPEC b1 messages: 8 tools).
func init() {
	ann := object("An announcement: id, title, body, body_html, pinned, created_at, emails_sent.")
	msg := object("A message: text, sender_name, from_team, created_at.")
	handle("hack_get_announcements", Read, "Read announcements", "The event's announcements, the pinned one first, then newest.",
		in("slug!", slug), out("announcements", list("Announcements.", ann)), at("GET", E+"/announcements"))
	handle("hack_post_announcement", Destructive|External, "Post an announcement",
		"Post to everyone in the event. With email_participants it is also emailed to people with email updates on: ask before emailing.",
		in("slug!", slug, "title!", str("The title, at most 120 characters."), "body!", str("The text, at most 3000 characters. Links become cards."),
			"email_participants", boolean("Also email it."), "pinned", boolean("Pin it on top (the pinned one before is unpinned).")),
		out("announcement", ann, "emails_queued", integer("Emails queued."), "organiser_copied", boolean("You get a copy.")),
		at("POST", E+"/announcements", "title", "body", "email_participants", "pinned"))
	handle("hack_edit_announcement", Destructive|External|Repeatable, "Edit an announcement", "Change an announcement's title, text or pin. It is not emailed again.",
		in("slug!", slug, "id!", str("The announcement's id."), "title", str("The new title."), "body", str("The new text."), "pinned", boolean("Pinned.")),
		out("announcement", ann), at("PUT", E+"/announcements/{id}", "title", "body", "pinned"))
	handle("hack_delete_announcement", Destructive|External|Repeatable, "Delete an announcement", "Delete an announcement, and its emails not sent yet. Ask first.",
		in("slug!", slug, "id!", str("The announcement's id.")), out("deleted", boolean("Done.")), at("DELETE", E+"/announcements/{id}"))
	handle("hack_get_team_messages", Read, "Read team messages",
		"A team's thread with the organisers, newest first: your own team's, or for organisers the team named.",
		in("slug!", slug, "team", str("Organisers: the team's slug.")), out("messages", list("The thread.", msg)), teamThread)
	rows[len(rows)-1].View = func(_ *mcp.Call, v map[string]any) map[string]any {
		messages, _ := v["messages"].([]any)
		for _, item := range messages {
			m, _ := item.(map[string]any)
			delete(m, "id")
		}
		return v
	}
	handle("hack_message_team", Destructive|External, "Message the organisers or teams",
		"A teammate writes to the organisers; an organiser writes to one or more teams (team_ids), each message landing in that team's thread only. The other side is emailed if their email updates are on.",
		in("slug!", slug, "text!", str("The message, at most 1000 characters."), "team_ids", list("Organisers: 1 to 25 team ids.", str("A team's id."))),
		out("sent", integer("Threads written to.")), sendThread)
	handle("hack_dismiss_notices", Destructive|Repeatable, "Clear news", "Mark your news in the event as seen.",
		in("slug!", slug), out("cleared", boolean("Done.")), at("POST", E+"/notices/seen"))
	handle("hack_set_reminders", Destructive|External|Repeatable, "Deadline reminders on or off", "Organisers: turn the event's reminder emails on or off (to teams 24 h and 1 h before their deadline when something is missing, to judges 24 h before judging closes).",
		in("slug!", slug, "on!", boolean("On or off.")), out("on", boolean("After.")), at("PUT", E+"/reminders", "on"))
	handle("hack_set_email_updates", Destructive|Repeatable, "Email updates", "Turn optional event email updates on or off. Sign-in and requested account-export emails continue.",
		in("email_updates!", boolean("On or off.")), out("email_updates", boolean("After.")), at("PATCH", "/v1/hack/preferences", "email_updates"))
}

func teamThread(c *mcp.Call) (string, string, any, error) {
	if c.Str("team") != "" {
		return "GET", fill(c, E+"/teams/{team}/messages"), nil, nil
	}
	return "GET", fill(c, E+"/team/messages"), nil, nil
}

func sendThread(c *mcp.Call) (string, string, any, error) {
	if c.Arg("team_ids") != nil {
		return "POST", fill(c, E+"/team-messages"), c.Pick("text", "team_ids"), nil
	}
	return "POST", fill(c, E+"/team/messages"), c.Pick("text"), nil
}
