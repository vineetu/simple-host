package tools

import "simplehost/mcp"

// judging's rows (SPEC b1 judging: 9 tools). Phase 3A fills the schemas.
func init() {
	team := str("The team's name in its address.")
	handle("hack_get_rubric", Read, "Read the rubric", "The rubric: each criterion with its weight and top points.",
		in("slug!", slug), out("criteria", list("The criteria.", object("A criterion."))), at("GET", E+"/rubric"))
	handle("hack_set_rubric", Change, "Set the rubric", "Set the rubric. Lists the scores a change would delete and asks first.",
		in("slug!", slug, "criteria!", list("The criteria.", object("A criterion: name, description, weight, max_points.")), "confirm", boolean("Delete the scores listed.")),
		out("criteria", list("The criteria after.", object("A criterion.")), "would_delete", integer("Scores the change deletes.")),
		at("PUT", E+"/rubric", "criteria", "confirm"))
	handle("hack_set_judging_settings", Change, "Set judging", "Set the mode, judges per team, tie criterion, even out, organisers who judge, when judging closes, and track panels.",
		in("slug!", slug, "settings!", object("The settings to change.")), out("settings", object("The settings after.")), judgingSettings)
	handle("hack_assign_judges", Change, "Assign judges", "Plan who judges which team. Previews unless apply is true; takes hand edits as grid. Ask before replacing scored assignments.",
		in("slug!", slug, "apply", boolean("Apply the plan (default: preview)."), "grid", object("Hand edits: team to judges.")),
		out("grid", object("Team to judges."), "applied", boolean("Applied.")), assign)
	handle("hack_get_judging_dashboard", Read, "Judging progress", "Judging settings, panels, the grid, progress, conflicts and former judges' scores.",
		in("slug!", slug), out("settings", object("The settings."), "grid", object("Team to judges."), "progress", object("Scores done and left."),
			"conflicts", list("Conflicts.", object("A conflict."))), at("GET", E+"/judging/dashboard"))
	handle("hack_set_conflict", Change, "Set a conflict", "Declare or remove a conflict with a team: a judge for themselves, an organiser for any judge.",
		in("slug!", slug, "team!", team, "on!", boolean("Conflict (true) or none (false)."), "judge", str("Organisers: the judge's id.")),
		out("conflicts", list("Conflicts after.", object("A conflict."))), conflict)
	handle("hack_delete_former_judge_scores", Destructive, "Delete a former judge's scores", "Delete the scores of a judge who left the event. Ask first.",
		in("slug!", slug, "user!", str("The former judge's id.")), out("deleted", integer("Scores deleted.")), at("DELETE", E+"/judging/former-judges/{user}"))
	handle("hack_get_judge_queue", Read, "My judging", "The teams you judge, your scores and your conflicts.",
		in("slug!", slug), out("teams", list("Your teams.", object("A team.")), "scores", list("Your scores.", object("A score.")),
			"conflicts", list("Your conflicts.", object("A conflict."))), at("GET", E+"/judge/queue"))
	handle("hack_score_team", Change, "Score a team", "Save your points per criterion and a comment for one team, during Judging.",
		in("slug!", slug, "team!", team, "points!", object("Criterion id to whole points."), "comment", str("A comment for the team, without your name.")),
		out("score", object("Your score.")), at("PUT", E+"/judge/scores/{team}", "points", "comment"))
}

func judgingSettings(c *mcp.Call) (string, string, any, error) {
	return "PATCH", fill(c, E+"/judging/settings"), c.Arg("settings"), nil
}

func assign(c *mcp.Call) (string, string, any, error) {
	if c.Arg("grid") != nil {
		return "PUT", fill(c, E+"/assignments"), c.Pick("grid"), nil
	}
	return "POST", fill(c, E+"/assignments/generate"), c.Pick("apply"), nil
}

func conflict(c *mcp.Call) (string, string, any, error) {
	if c.Arg("on") == false {
		path := fill(c, E+"/conflicts/{team}")
		if j := c.Str("judge"); j != "" {
			path += "?judge=" + fill(c, "{judge}")
		}
		return "DELETE", path, nil, nil
	}
	return "POST", fill(c, E+"/conflicts"), c.Pick("team", "judge"), nil
}
