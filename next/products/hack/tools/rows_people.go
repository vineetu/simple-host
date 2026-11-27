package tools

import (
	"net/http"
	"net/url"

	"simplehost/core/web"
	"simplehost/mcp"
)

// people's rows (SPEC b1 people: 12 tools). Phase 2A fills the schemas.
func init() {
	link := in("kind!", enum("What the link is.", "join", "judge", "team", "event", "organiser"),
		"code!", str("The link's code, the event's slug (event) or the invitation's id (organiser)."))
	handle("hack_preview_link", Read, "Preview a link", "What a join, judge or team link (or a listed event's sign-up) is: the event, its questions and code of conduct.",
		link, out("event", object("The event."), "questions", list("Its questions.", object("A question.")), "code_of_conduct", str("Its code of conduct.")),
		linkRoute("GET"))
	handle("hack_accept_link", Change, "Accept a link", "Join with a link: answers and the code of conduct in, your status out. Ask the person to accept the code of conduct first.",
		obj([]any{"kind!", link["properties"].(map[string]any)["kind"], "code!", link["properties"].(map[string]any)["code"],
			"answers", object("Answers by question id."), "accept_code_of_conduct", boolean("The person accepts the code of conduct.")}),
		out("status", str("in, or waiting for an organiser.")), linkRoute("POST"))
	handle("hack_get_people", Read, "List the people", "The event's people with their sign-up answers, and who waits for a decision.",
		in("slug!", slug), out("people", list("The people.", object("A person."))), at("GET", E+"/people"))
	handle("hack_decide_application", Change|Email, "Decide an application", "Let a waiting person in, or turn them down. They are told by email.",
		in("slug!", slug, "user!", str("The person's id."), "approve!", boolean("Let in (true) or turn down (false).")),
		out("status", str("Their status after.")), at("POST", E+"/applications/{user}/decision", "approve"))
	handle("hack_remove_person", Destructive, "Remove a person", "Remove a participant or judge from the event. Ask first.",
		in("slug!", slug, "user!", str("The person's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/people/{user}"))
	handle("hack_set_registration", Change, "Set sign-up", "Set the sign-up questions, approval and whether new people are accepted.",
		in("slug!", slug, "questions", list("The questions.", object("A question.")), "approval_required", boolean("Join-link sign-ups wait for an organiser."),
			"applications_open", boolean("Accept new people.")), out("registration", object("The sign-up settings after.")),
		at("PUT", E+"/registration", "questions", "approval_required", "applications_open"))
	handle("hack_regenerate_code", Change, "Make a new link", "Make a new join or judge link; the old one stops working. Ask first.",
		in("slug!", slug, "kind!", enum("Which link.", "join", "judge")), out("url", str("The new link.")), at("POST", E+"/codes/{kind}"))
	handle("hack_invite_organiser", Change|Email, "Invite an organiser", "Invite a co-organiser by email; they accept in Your events.",
		in("slug!", slug, "email!", str("Their email address.")), out("invited", str("The email invited.")), at("POST", E+"/organisers", "email"))
	handle("hack_remove_organiser", Destructive, "Remove an organiser", "Remove a co-organiser. The last organiser stays. Ask first.",
		in("slug!", slug, "user!", str("The organiser's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/organisers/{user}"))
	handle("hack_leave_event", Destructive, "Leave an event", "Leave the event as a participant, judge or co-organiser. Says what happened.",
		in("slug!", slug), out("left", str("What happened.")), at("POST", E+"/leave"))
	handle("hack_get_directory", Read, "Find a hackathon", "The events listed in Find a hackathon, which take applications.",
		in(), out("events", list("Listed events.", object("An event."))), at("GET", "/v1/hack/directory"))
	handle("hack_set_directory_listing", Change, "List the event", "Show the event in Find a hackathon, which also opens public sign-up, or hide it.",
		in("slug!", slug, "listed!", boolean("Listed or not.")), out("listed", boolean("Listed after.")), at("PATCH", E+"/directory", "listed"))
}

// linkRoute is a link's route by its kind (method GET previews, POST accepts).
func linkRoute(method string) Route {
	return func(c *mcp.Call) (string, string, any, error) {
		code := url.PathEscape(c.Str("code"))
		var body any
		if method == "POST" {
			body = c.Pick("answers", "accept_code_of_conduct")
		}
		switch c.Str("kind") {
		case "judge":
			return method, "/v1/hack/judge/" + code, body, nil
		case "team":
			if method == "POST" {
				return "", "", nil, web.Refuse(http.StatusBadRequest, "use_join_team", "Join a team with hack_join_team.")
			}
			return method, "/v1/hack/team-links/" + code, nil, nil
		case "event":
			return method, "/v1/hack/events/" + code + "/apply", body, nil
		case "organiser":
			if method == "GET" {
				return "GET", "/v1/hack/events", nil, nil
			}
			return "POST", "/v1/hack/invites/" + code + "/accept", nil, nil
		}
		return method, "/v1/hack/join/" + code, body, nil
	}
}
