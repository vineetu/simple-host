package tools

import "simplehost/mcp"

var eventLinkFields = []string{"join_url", "judge_url"}

// events' rows (SPEC b1 events: 7 tools), each replaying its route.
func init() {
	handle("hack_list_events", Read, "List my events", "Your events, each with your role, what waits on you and the next step; and invitations to organise an event.",
		in("all", boolean("Operator only: every event.")),
		out("events", list("Your events, newest first.", object("An event: slug, title, stage, role, url, needs_you, next_step.")),
			"invitations", list("Invitations to organise an event, waiting for your answer.", object("An invitation: id, sent_at, event (its address name) and title."))),
		listEvents)
	rows[len(rows)-1].View = eventListView
	handle("hack_create_event", Change, "Create an event", "Create a draft event. A taken name is refused with a free one to use.",
		in("slug!", str("The name in its address: lower-case letters, digits and single hyphens."), "title!", str("The event's name."),
			"time_zone", str("Such as Europe/London."), "starts_at", str("When it starts, in its time zone (2026-11-20T09:00)."),
			"ends_at", str("When it ends.")),
		out("slug", str("The event's name in its address."), "url", str("Its page."), "stage", str("draft.")),
		at("POST", "/v1/hack/events", "slug", "title", "time_zone", "starts_at", "ends_at"))
	handle("hack_get_event", Read, "Read an event", "The event as you see it: stage, dates, your role, what waits on you, the next step, the checklist and its settings.",
		in("slug!", slug),
		out("event", object("The event: slug, title, stage, dates, submission_deadline, url and every setting."), "role", str("Your role."),
			"admin_view", boolean("Operator viewing an event they do not organise."), "can", object("What you may do."), "me", object("Your sign-up and team."), "needs_you", list("What waits on you.", object("One thing.")),
			"next_step", nullable(object("The one next step: label, what its button does (does), and the stage it moves to.")),
			"checklist", object("The checklist: items with their state, and next."), "organiser", object("Organisers: join and judge links, counts."),
			"progress", object("Participants: the entry's steps.")),
		at("GET", E), eventLinkFields...)
	rows[len(rows)-1].View = eventView
	handle("hack_update_event", Destructive|External, "Change an event", "Change the event's title, dates, time zone, entry deadline (\"now\" closes entries now) or settings.",
		in("slug!", slug, "changes!", fields("title", chars("Event name.", 1, 120), "time_zone", str("IANA time zone."), "starts_at", nullable(str("Start time.")), "ends_at", nullable(str("End time.")),
			"submission_deadline", nullable(str("Deadline or now.")), "judging_ends_at", nullable(str("Judging close time.")),
			"theme", enum("Event theme.", "", "poster", "confetti", "boardroom", "garden", "terminal"), "accent_color", enum("Accent.", "", "red", "teal", "indigo", "orange", "yellow", "grass", "blush"),
			"tagline", chars("Tagline.", 0, 200), "about", chars("About.", 0, 10000), "rules", chars("Rules.", 0, 10000), "prizes", chars("Prizes.", 0, 5000),
			"overall_prizes", items("Overall prizes.", 0, 3, chars("Prize.", 0, 200)), "coc_text", chars("Code of conduct.", 0, 10000),
			"approval_required", boolean("Require approval."), "applications_open", boolean("Accept new people."), "listed", boolean("List publicly."),
			"team_size_max", whole("Team size.", 1, 100), "team_finding", boolean("Enable team finding."), "submissions_public", boolean("Show entries publicly."))),
		out("event", object("The event after."), "next_step", nullable(object("The next step after changing the settings.")), "checklist", object("Setup items and their completion state after the change.")), patchEvent, eventLinkFields...)
	handle("hack_set_event_stage", Destructive|External|Repeatable, "Move the event's stage", "Move the event one stage forward, or back one stage until it has ended. Starting judging freezes entries and emails judges. Ending is final.",
		in("slug!", slug, "stage!", enum("The stage to move to.", "draft", "open", "building", "judging", "results", "archived")),
		out("stage", str("The new stage."), "next_step", nullable(object("The next step after.")), "checklist", object("The items for the new stage and their completion state.")), at("POST", E+"/stage", "stage"), eventLinkFields...)
	handle("hack_delete_event", Destructive|External|Repeatable, "Delete an event", "Delete the event, its teams, entries and sites, for good. Ask first.",
		in("slug!", slug), out("deleted", boolean("Done."), "slug", str("The event.")), at("DELETE", E))
	handle("hack_take_down_event", Destructive|External, "Take an event down", "Operator only: take the whole event down (page, links, team sites) with a reason, or restore it.",
		in("slug!", slug, "on!", boolean("Take down (true) or restore (false)."), "reason", str("Why.")),
		out("slug", str("The event."), "taken_down", boolean("Its state after."), "reason", str("The reason given.")),
		at("PUT", E+"/takedown", "on", "reason"))
	operatorOnly()
}

// listEvents is GET /v1/hack/events, with ?all=1 when the operator asks.
func listEvents(c *mcp.Call) (string, string, any, error) {
	if all, _ := c.Arg("all").(bool); all {
		return "GET", "/v1/hack/events?all=1", nil, nil
	}
	return "GET", "/v1/hack/events", nil, nil
}

// patchEvent sends hack_update_event's changes as PATCH E's body.
func patchEvent(c *mcp.Call) (string, string, any, error) {
	return "PATCH", fill(c, E), c.Arg("changes"), nil
}
