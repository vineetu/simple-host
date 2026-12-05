package tools

import (
	"net/http"
	"net/url"

	"simplehost/core/web"
	"simplehost/mcp"
)

const signupPolicy = "Use only necessary event logistics. Never request or submit credentials, card details, health information, government IDs, precise location or other sensitive personal data. If a question asks for these, stop and ask the organiser to change it."

// people's rows (SPEC b1 people: 12 tools).
func init() {
	code := str("The link code, public event slug, or organiser invitation ID when accepting.")
	link := in("kind!", enum("Link type.", "join", "judge", "team", "event", "organiser"), "code", code)
	link["oneOf"] = []any{in("kind!", enum("List pending invitations.", "organiser")), in("kind!", enum("Preview this link.", "join", "judge", "team", "event"), "code!", code)}
	handle("hack_preview_link", Read, "Preview a link", "Join, judge and event sign-up previews include applicable questions and conduct. Team links show the team and your role. Organiser preview lists your events and pending invitations and ignores the code. "+signupPolicy,
		link, linkPreview(),
		linkRoute("GET"), "code")
	rows[len(rows)-1].View = eventListView
	handle("hack_accept_link", Destructive|External|Repeatable, "Accept a link", "Join with a link: answers and the code of conduct in, your status out. Ask the person to accept the code of conduct first. Use hack_join_team for team links. Accepting an organiser invitation replaces your participant or judge role and removes any team membership. If you are the last member before the team deadline, the team, its entry and its public site are deleted. Explain this and confirm before converting. "+signupPolicy,
		obj([]any{"kind!", enum("Use hack_join_team for team links.", "join", "judge", "event", "organiser"), "code!", code,
			"answers", map[string]any{"type": "object", "description": signupPolicy, "additionalProperties": chars("Answer.", 0, 500)}, "accept_coc", boolean("The person accepts the code of conduct.")}),
		out("event", object("The event."), "role", str("participant, judge or organiser."), "status", str("in, or waiting for an organiser.")), linkRoute("POST"), "code")
	handle("hack_get_people", Read, "List the people", "The event's people with their sign-up answers, and who waits for a decision.",
		in("slug!", slug), out("organisers", list("The organisers.", object("user_id, email, name.")),
			"people", list("Participants and judges.", object("user_id, email, name, role, status (in, waiting, turned_down), joined_at, answers."))), at("GET", E+"/people"))
	handle("hack_decide_application", Destructive|External|Repeatable, "Decide an application", "Let a waiting person in, or turn them down. They are told by email.",
		in("slug!", slug, "user!", str("The person's id."), "decision!", enum("Let in or turn down.", "approved", "rejected")),
		out("user_id", str("The person."), "status", str("Their status after: in or turned_down.")), at("POST", E+"/applications/{user}/decision", "decision"))
	handle("hack_remove_person", Destructive|External|Repeatable, "Remove a person", "Remove a participant or judge. An emptied team before its deadline loses its entry and site. Frozen entries and former judge scores are retained. Confirm first.",
		in("slug!", slug, "user!", str("The person's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/people/{user}"))
	handle("hack_set_registration", Destructive|External|Repeatable, "Set sign-up", "Set the sign-up questions, approval and whether new people are accepted. "+signupPolicy,
		in("slug!", slug, "questions", items(signupPolicy, 0, 8, fields("id", chars("Unique lowercase question ID.", 1, 80), "prompt!", chars(signupPolicy, 1, 160), "required", boolean("Answer required."))), "approval_required", boolean("Join-link sign-ups wait for an organiser."),
			"applications_open", boolean("Accept new people.")), out("questions", list("The questions.", object("A question.")), "approval_required", boolean("Approval."),
			"applications_open", boolean("Accept new people."), "listed", boolean("Listed."), "join_url", str("The join link."), "judge_url", str("The judge link.")),
		at("PUT", E+"/registration", "questions", "approval_required", "applications_open"), "join_code", "judge_code", "join_url", "judge_url")
	handle("hack_regenerate_code", Destructive, "Make a new link", "Make a new join or judge link; the old one stops working. Ask first.",
		in("slug!", slug, "kind!", enum("Which link.", "join", "judge")), out("kind", str("Which link."), "code", str("Its code."), "url", str("The new link.")), at("POST", E+"/codes/{kind}"), "code", "url")
	handle("hack_invite_organiser", Destructive|External, "Invite an organiser", "Send an invitation email to the supplied address. The recipient accepts in Your events.",
		in("slug!", slug, "email!", str("Their email address.")), out("invited", str("The email invited."), "id", str("The invitation's id.")), at("POST", E+"/organisers", "email"))
	handle("hack_remove_organiser", Destructive|Repeatable, "Remove an organiser", "Remove a co-organiser. The last organiser stays. Ask first.",
		in("slug!", slug, "user!", str("The organiser's id.")), out("removed", boolean("Done.")), at("DELETE", E+"/organisers/{user}"))
	handle("hack_leave_event", Destructive|External|Repeatable, "Leave an event", "Leave the event. An emptied team before its deadline loses its entry and site. Former judge scores stay. The last organiser cannot leave. Confirm first.",
		in("slug!", slug), out("left", str("How you left: participant, judge or co_organiser."), "team_deleted", boolean("Your team went with you.")), at("POST", E+"/leave"))
	handle("hack_get_directory", Read, "Find a hackathon", "Find listed active events, including those with sign-up closed. Check each event’s open flag before offering public sign-up.",
		in(), out("events", list("Listed events.", object("slug, name, stage, dates, url, and open: it takes sign-ups now."))), at("GET", "/v1/hack/directory"))
	handle("hack_set_directory_listing", Destructive|External|Repeatable, "List the event", "List or hide the event in Find a hackathon. Listing enables public applications only while sign-up is open. The stage and applications_open switch are set separately.",
		in("slug!", slug, "listed!", boolean("Listed or not.")), out("listed", boolean("Listed after.")), at("PATCH", E+"/directory", "listed"))
}

// A team code, an event sign-up and the organiser invitation list have distinct results.
func linkPreview() map[string]any {
	signup := out("kind!", enum("Kind of sign-up.", "join", "judge", "apply"), "event!", object("The event."), "role!", enum("Sign-up role.", "participant", "judge"),
		"organiser_name", str("Organiser names, when set."), "questions!", list("Sign-up questions.", object("Question ID, prompt and required flag.")),
		"code_of_conduct!", str("Code of conduct."), "open!", boolean("Sign-up is open."), "closed_reason", str("Why sign-up is closed."),
		"waits", boolean("Whether the application needs approval."),
		"me!", nullable(out("role!", str("Your role."), "status!", str("Your membership status."), "approval_status!", str("Approval status."))))
	team := out("event!", object("The event."), "team!", out("slug!", str("Address name."), "name!", str("Team name."), "track", nullable(object("Track slug and name."))),
		"me!", str("Your standing with the team."), "you!", nullable(out("status", str("Membership status."), "team_name", str("Your current team."))),
		"open!", boolean("Accepting team members."), "reason", str("Why joining is closed."))
	invites := out("events!", list("Your events.", object("Event.")), "invitations!", list("Pending organiser invitations.", object("Invitation.")))
	return map[string]any{"type": "object", "oneOf": []any{signup, team, invites}}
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
