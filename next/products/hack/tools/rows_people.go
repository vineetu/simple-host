package tools

import (
	"net/http"
	"net/url"

	"simplehost/core/web"
	"simplehost/mcp"
)

// people's rows (SPEC b1 people: 12 tools).
func init() {
	link := in("kind!", enum("What the link is.", "join", "judge", "team", "event", "organiser"),
		"code!", str("The link's code, the event's slug (event) or the invitation's id (organiser)."))
	handle("hack_preview_link", Read, "Preview a link", "What a join, judge or team link (or a listed event's sign-up) is: the event, its questions and code of conduct.",
		link, out("kind", str("What the link is."), "event", object("The event."), "organiser_name", str("Organisers’ account display names, when set on a join or judge link."), "questions", list("Its questions.", object("A question: id, prompt, required.")),
			"code_of_conduct", str("Its code of conduct."), "open", boolean("Signing up works now."), "closed_reason", str("Why not, when it does not."),
			"waits", boolean("A sign-up waits for an organiser's decision."), "me", object("Where you stand in the event, when you are in it.")),
		linkRoute("GET"), "code")
	handle("hack_accept_link", Destructive|Repeatable, "Accept a link", "Join with a link: answers and the code of conduct in, your status out. Ask the person to accept the code of conduct first.",
		obj([]any{"kind!", link["properties"].(map[string]any)["kind"], "code!", link["properties"].(map[string]any)["code"],
			"answers", object("Answers by question id."), "accept_coc", boolean("The person accepts the code of conduct.")}),
		out("event", object("The event."), "role", str("participant, judge or organiser."), "status", str("in, or waiting for an organiser.")), linkRoute("POST"), "code")
	handle("hack_get_people", Read, "List the people", "The event's people with their sign-up answers, and who waits for a decision.",
		in("slug!", slug), out("organisers", list("The organisers.", object("user_id, email, name.")),
			"people", list("Participants and judges.", object("user_id, email, name, role, status (in, waiting, turned_down), joined_at, answers."))), at("GET", E+"/people"))
	handle("hack_decide_application", Destructive|External|Repeatable, "Decide an application", "Let a waiting person in, or turn them down. They are told by email.",
		in("slug!", slug, "user!", str("The person's id."), "decision!", enum("Let in or turn down.", "approved", "rejected")),
		out("user_id", str("The person."), "status", str("Their status after: in or turned_down.")), at("POST", E+"/applications/{user}/decision", "decision"))
	handle("hack_remove_person", Destructive|Repeatable, "Remove a person", "Remove a participant or judge from the event. Ask first.",
		in("slug!", slug, "user!", str("The person's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/people/{user}"))
	handle("hack_set_registration", Destructive|External|Repeatable, "Set sign-up", "Set the sign-up questions, approval and whether new people are accepted.",
		in("slug!", slug, "questions", list("The questions.", object("A question.")), "approval_required", boolean("Join-link sign-ups wait for an organiser."),
			"applications_open", boolean("Accept new people.")), out("questions", list("The questions.", object("A question.")), "approval_required", boolean("Approval."),
			"applications_open", boolean("Accept new people."), "listed", boolean("Listed."), "join_url", str("The join link."), "judge_url", str("The judge link.")),
		at("PUT", E+"/registration", "questions", "approval_required", "applications_open"), "join_code", "judge_code", "join_url", "judge_url")
	handle("hack_regenerate_code", Destructive, "Make a new link", "Make a new join or judge link; the old one stops working. Ask first.",
		in("slug!", slug, "kind!", enum("Which link.", "join", "judge")), out("kind", str("Which link."), "code", str("Its code."), "url", str("The new link.")), at("POST", E+"/codes/{kind}"), "code", "url")
	handle("hack_invite_organiser", Destructive|External, "Invite an organiser", "Invite a co-organiser by email; they accept in Your events.",
		in("slug!", slug, "email!", str("Their email address.")), out("invited", str("The email invited."), "id", str("The invitation's id.")), at("POST", E+"/organisers", "email"))
	handle("hack_remove_organiser", Destructive|Repeatable, "Remove an organiser", "Remove a co-organiser. The last organiser stays. Ask first.",
		in("slug!", slug, "user!", str("The organiser's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/organisers/{user}"))
	handle("hack_leave_event", Destructive|Repeatable, "Leave an event", "Leave the event as a participant, judge or co-organiser. Says what happened.",
		in("slug!", slug), out("left", str("How you left: participant, judge or co_organiser."), "team_deleted", boolean("Your team went with you.")), at("POST", E+"/leave"))
	handle("hack_get_directory", Read, "Find a hackathon", "The events listed in Find a hackathon, which take applications.",
		in(), out("events", list("Listed events.", object("slug, name, stage, dates, url, and open: it takes sign-ups now."))), at("GET", "/v1/hack/directory"))
	handle("hack_set_directory_listing", Destructive|External|Repeatable, "List the event", "Show the event in Find a hackathon, which also opens public sign-up, or hide it.",
		in("slug!", slug, "listed!", boolean("Listed or not.")), out("listed", boolean("Listed after.")), at("PATCH", E+"/directory", "listed"))
}

// linkRoute is a link's route by its kind (method GET previews, POST accepts).
func linkRoute(method string) Route {
	return func(c *mcp.Call) (string, string, any, error) {
		code := url.PathEscape(c.Str("code"))
		var body any
		if method == "POST" {
			body = c.Pick("answers", "accept_coc")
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
