package tools

import "simplehost/mcp"

var teamLinkFields = []string{"link_code", "link_url", "code", "link"}

// teams' rows (SPEC b1 teams: 14 tools).
func init() {
	team := str("The team's name in its address.")
	handle("hack_get_teams", Read, "List teams", "Organisers: every team and member. Participants: open teams, people looking, and your own team with teammates' emails.",
		in("slug!", slug), out("teams", list("Teams: every team for organisers, open teams for participants.", object("A team.")),
			"me_looking", boolean("You are listed as looking for a team."), "looking", list("People looking for a team, with their intro.", object("A person.")), "my_team", nullable(object("Your team with your teammates' emails, or null.")),
			"requests", list("Requests and invites to or from you or your team.", object("A request.")), "on_no_team", list("Organisers: participants on no team.", object("A person.")),
			"team_size_max", integer("The largest a team may be."), "team_finding", boolean("Team finding is on.")), at("GET", E+"/teams"), teamLinkFields...)
	handle("hack_create_team", Destructive, "Start a team", "Participants start a team as its first member, clearing their other offers and looking-for-team status. Organisers create an empty team to populate.",
		in("slug!", slug, "name!", str("The team's name."), "note", str("What the team is looking for.")), out("team", object("The team.")),
		at("POST", E+"/teams", "name", "note"), teamLinkFields...)
	handle("hack_join_team", Destructive|Repeatable, "Join a team", "Join a team by its link's code. Preview it first with hack_preview_link. Joining clears your other requests, invitations and looking status. Join during Open or Building, before the team deadline. The team must be unlocked with room.",
		in("slug!", slug, "code!", str("The team link's code.")), out("team", object("The team you joined.")), at("POST", E+"/teams/join", "code"), teamLinkFields...)
	handle("hack_update_team", Destructive|External|Repeatable, "Change a team", "Change a team's name, note, track or lock. Any teammate, or an organiser.",
		in("slug!", slug, "team!", team, "name", str("New name."), "note", str("What it is looking for."), "track", str("The track's slug from event.tracks or hack_get_content; send an empty string to clear it."), "locked", boolean("Locked: nobody joins.")),
		out("team", object("The team after.")), at("PATCH", E+"/teams/{team}", "name", "note", "track", "locked"), teamLinkFields...)
	handle("hack_remove_from_team", Destructive|External|Repeatable, "Take someone off a team", "A teammate can remove a member before the team deadline. An organiser can remove one at any time. Removing the last member before the deadline deletes the team, its entry and its site. Ask first.",
		in("slug!", slug, "team!", team, "user!", str("The member's id.")), out("removed", boolean("Done."), "team_deleted", boolean("The team was emptied and deleted.")), at("DELETE", E+"/teams/{team}/members/{user}"))
	handle("hack_leave_team", Destructive|External|Repeatable, "Leave my team", "Leave your team. If you are the last member before its deadline, this deletes the team, its entry and site. Confirm first.",
		in("slug!", slug), out("left", boolean("Done."), "team_deleted", boolean("The team was deleted.")), at("POST", E+"/teams/leave"))
	handle("hack_new_team_link", Destructive, "Make a new team link", "Make a new link for a team; the old one stops working.",
		in("slug!", slug, "team!", team), out("code", str("Its code."), "url", str("The new link.")), at("POST", E+"/teams/{team}/link"), "code", "url")
	handle("hack_move_member", Destructive|External|Repeatable, "Place a person on a team", "Organisers: put a participant on a team, or move them from theirs. Before the former team’s deadline, moving its last member deletes that team, its entry and its site. Confirm before moving the member.",
		in("slug!", slug, "team!", team, "user_id!", str("The person's id.")), out("team", object("The team after.")), at("POST", E+"/teams/{team}/members", "user_id"), teamLinkFields...)
	handle("hack_delete_team", Destructive|External|Repeatable, "Delete a team", "Organisers: delete a team with its entry and site. Ask first.",
		in("slug!", slug, "team!", team), out("deleted", boolean("Done.")), at("DELETE", E+"/teams/{team}"))
	handle("hack_set_looking", Destructive|Repeatable, "Look for a team", "Mark yourself as looking for a team, with a one-line intro, or stop.",
		in("slug!", slug, "looking!", boolean("Looking or not."), "intro", str("One line about you.")), out("looking", boolean("After."), "intro", str("Your intro.")),
		at("PUT", E+"/me/looking", "looking", "intro"))
	handle("hack_ask_to_join", Destructive, "Ask to join a team", "Ask an open team to let you in. A matching invitation joins you immediately and clears your other offers and looking status. Otherwise the team sees a waiting request.",
		in("slug!", slug, "team!", team), out("joined", boolean("The team had invited you, so you joined at once."), "team", str("The team slug when you joined immediately."), "request", object("The request.")), at("POST", E+"/teams/{team}/requests"))
	handle("hack_invite_to_team", Destructive, "Invite someone to a team", "Invite a person looking for a team. A matching request joins them immediately and clears their other offers and looking status.",
		in("slug!", slug, "team!", team, "user_id!", str("The person's id.")), out("joined", boolean("They had asked, so they joined at once."), "team", str("The team slug when they joined immediately."), "request", object("The invite.")),
		at("POST", E+"/teams/{team}/invites", "user_id"))
	handle("hack_answer_request", Destructive|Repeatable, "Answer a request", "Accept or decline a request or invite, or withdraw your own.",
		in("slug!", slug, "id!", str("The request's id."), "answer!", enum("What to do.", "accept", "decline", "withdraw")),
		out("joined", boolean("Accepted: the person is on the team."), "team", str("The team."), "request", str("declined or withdrawn.")), answer)
	handle("hack_fill_teams", Destructive|Repeatable, "Fill teams", "Place people looking for a team onto teams. Previews unless apply is true; ask before applying.",
		in("slug!", slug, "apply", boolean("Apply the plan (default: preview)."), "size", integer("Team size to fill to (default 4, or the maximum when smaller).")),
		out("plan", list("Who goes where.", object("team, name, new, members.")), "skipped", list("Locked teams passed over.", object("A team.")),
			"applied", boolean("Applied."), "size", integer("The size used.")), at("POST", E+"/teams/fill", "apply", "size"))
}

// answer accepts, declines or withdraws a team request (today's paths).
func answer(c *mcp.Call) (string, string, any, error) {
	switch c.Str("answer") {
	case "withdraw":
		return "DELETE", fill(c, E+"/requests/{id}"), nil, nil
	case "decline":
		return "POST", fill(c, E+"/requests/{id}/decline"), nil, nil
	}
	return "POST", fill(c, E+"/requests/{id}/accept"), nil, nil
}
