package tools

import "simplehost/mcp"

// events' rows (SPEC b1 events: 7 tools). Phase 4B fills the schemas.
func init() {
	handle("hack_list_events", Read, "List my events", "Your events, each with what needs you and its news.",
		in("all", boolean("Operator only: every event.")), out("events", list("Your events.", object("An event."))),
		at("GET", "/v1/hack/events"))
	handle("hack_create_event", Change, "Create an event", "Create a draft event. A taken name is refused with a free one to use.",
		in("slug!", str("The name in its address, lower-case letters, digits and hyphens."), "name!", str("The event's name."),
			"time_zone", str("Such as Europe/London."), "starts_at", str("When it starts."), "ends_at", str("When it ends.")),
		out("slug", str("The event's name in its address."), "url", str("Its page."), "stage", str("draft.")),
		at("POST", "/v1/hack/events", "slug", "name", "time_zone", "starts_at", "ends_at"))
	handle("hack_get_event", Read, "Read an event", "The event: stage, dates, your role, the next step, the checklist and its settings.",
		in("slug!", slug), out("event", object("The event."), "role", str("Your role."), "next_step", object("What to do next."),
			"checklist", list("Setup steps.", object("A step.")), "settings", object("Its settings.")),
		at("GET", E))
	handle("hack_update_event", Change, "Change an event", "Change the event's name, dates, time zone, deadline or settings.",
		in("slug!", slug, "changes!", object("The fields to change, as hack_get_event names them.")), out("event", object("The event after.")),
		patchEvent)
	handle("hack_set_event_stage", Change, "Move the event's stage", "Move the event one stage forward, or back one stage until it has ended.",
		in("slug!", slug, "stage!", enum("The stage to move to.", "draft", "open", "building", "judging", "results", "archived")),
		out("stage", str("The new stage.")), at("POST", E+"/stage", "stage"))
	handle("hack_delete_event", Destructive, "Delete an event", "Delete the event, its teams, entries and sites, for good. Ask first.",
		in("slug!", slug), out("deleted", boolean("Done.")), at("DELETE", E))
	handle("hack_take_down_event", Destructive, "Take an event down", "Operator only: take the whole event down with a reason, or restore it.",
		in("slug!", slug, "on!", boolean("Take down (true) or restore (false)."), "reason", str("Why.")),
		out("taken_down", boolean("Its state after.")), at("PUT", E+"/takedown", "on", "reason"))
	operatorOnly()
}

// patchEvent sends hack_update_event's changes as PATCH E's body.
func patchEvent(c *mcp.Call) (string, string, any, error) {
	return "PATCH", fill(c, E), c.Arg("changes"), nil
}
