package tools

import "simplehost/mcp"

// judging's rows (SPEC b1 judging: 9 tools).
func init() {
	team := str("The team's name in its address (or its id).")
	criterion := object("A criterion: id, name, description, weight (the weights add up to 100), max_points (1 to 10), position.")
	conflictOut := list("Conflicts.", object("A conflict: judge_id, judge_name, team_id, team_slug, team_name, declared_by (judge or organiser), had_score."))
	gridOut := list("Who judges which team.", object("A pair: judge_id, judge_name, team_id, team_name."))
	coverage := fields("target!", integer("Desired judges per team."), "min!", integer("Fewest eligible judges on a team."),
		"max!", integer("Most eligible judges on a team."), "short!", list("Teams below target.",
			fields("name!", str("Team name."), "have!", integer("Judges available for this team."))))
	coverage["description"] = "Eligible judge coverage before starting judging."
	settingsOut := object("assignment_mode, judges_per_team, score_mode, tie_criterion_id, organiser_judges, judging_ends_at, panels.")

	handle("hack_get_rubric", Read, "Read the rubric", "The rubric: each criterion with its weight and top points.",
		in("slug!", slug), out("criteria", list("The criteria, in order.", criterion)), at("GET", E+"/rubric"))
	handle("hack_set_rubric", Destructive, "Set the rubric", "Set the rubric. A criterion sent with its id keeps its scores; if the change would delete scores it is refused with how many, so ask, then send confirm.",
		in("slug!", slug, "criteria!", items("Criteria in order. Weights must total 100.", 1, 10, fields("id", str("Existing criterion ID to keep."), "name!", chars("Criterion name.", 1, 80), "description", chars("What to assess.", 0, 300), "weight!", whole("Percent.", 0, 100), "max_points!", whole("Maximum points.", 1, 10))),
			"confirm", boolean("Delete the scores the change removes.")),
		out("criteria", list("The criteria after.", criterion)), setRubric)
	handle("hack_set_judging_settings", Destructive|External|Repeatable, "Set judging", "Set any of the mode, judges per team, even out, tie criterion, organisers who judge, when judging closes, and track panels.",
		in("slug!", slug,
			"assignment_mode", enum("every: every judge sees every team; assigned: Assign plans who judges which team.", "every", "assigned"),
			"judges_per_team", whole("Judges per team for Assign.", 1, 20),
			"score_mode", enum("raw, or normalised to even out strict and generous judges.", "raw", "normalised"),
			"tie_criterion_id", str("The criterion that splits equal totals (empty for none)."),
			"organiser_judges", list("The organisers who judge too (their ids).", str("An organiser's id.")),
			"judging_ends_at", nullable(str("RFC 3339 closing time. Omit to keep it, or send null to clear it.")),
			"panels", list("Every track's panel: the judges Assign uses for its teams.", fields("judge_id!", str("Judge ID."), "track_id!", str("Track slug.")))),
		out("assignment_mode", str("The mode."), "judges_per_team", integer("Judges per team."), "score_mode", str("raw or normalised."),
			"tie_criterion_id", str("The tie criterion."), "organiser_judges", list("Organisers who judge.", str("An id.")),
			"judges", list("People who can judge under these settings.", fields("user_id!", str("Judge ID for a panel or conflict."), "name!", str("Judge name."), "organiser!", boolean("An organiser who also judges."))),
			"judging_ends_at", nullable(str("When judging closes.")), "panels", list("The panels.", object("judge_id, judge_name, track_id."))),
		at("PATCH", E+"/judging/settings", "assignment_mode", "judges_per_team", "score_mode", "tie_criterion_id", "organiser_judges", "judging_ends_at", "panels"))
	handle("hack_assign_judges", Destructive|Repeatable, "Assign judges", "Plan who judges which team (Assigned mode); previews unless apply is true, or saves hand edits as grid. If scores would stop counting it is refused with how many, so ask, then send confirm.",
		in("slug!", slug, "apply", boolean("Apply the plan (default: preview)."), "confirm", boolean("Go ahead though scores stop counting."),
			"grid", list("Hand edits: the whole grid.", fields("judge_id!", str("Judge ID."), "team_id!", str("Team ID.")))),
		out("assignments", gridOut, "short", list("Teams with fewer judges than asked.", str("A team id.")),
			"would_stop_counting", integer("Scores that stop counting."), "applied", boolean("Saved.")), assign)
	handle("hack_get_judging_dashboard", Read, "Judging progress", "Judging settings, each team’s eligible judges against its target, assignments, scoring progress, conflicts and former judges’ scores. No totals.",
		in("slug!", slug), out("coverage!", coverage, "settings", settingsOut, "assignments", gridOut,
			"teams", list("Each team.", object("team_id, team_name, judgeable, judges_scored, judges_eligible.")),
			"judges", list("Each judge.", object("judge_id, judge_name, done_count, assigned_count.")),
			"former_judges", list("People who judge no more; their scores still count.", object("user_id, display_name, counted_teams, assigned_count.")),
			"conflicts", conflictOut, "progress", object("done and expected scores.")), at("GET", E+"/judging/dashboard"))
	handle("hack_set_conflict", Destructive|Repeatable, "Set a conflict", "Declare or remove a conflict with a team: a judge for themselves, an organiser for any judge.",
		in("slug!", slug, "team!", team, "on!", boolean("Conflict (true) or none (false)."), "judge", str("Organisers: the judge's id.")),
		out("conflicts", conflictOut), conflict)
	handle("hack_delete_former_judge_scores", Destructive|Repeatable, "Delete a former judge's scores", "Delete the scores of someone who judges the event no more. Ask first.",
		in("slug!", slug, "user!", str("The former judge's id, from the dashboard.")), out("deleted", integer("Scores deleted.")),
		at("DELETE", E+"/judging/former-judges/{user}"))
	handle("hack_get_judge_queue", Read, "My judging", "The teams you score now with their cards and sites, the teams on your list, your scores and your conflicts.",
		in("slug!", slug), out("queue", list("The teams you score now.", object("team_id, team, title, one_line, track, fields, evidence, has_screenshot, incomplete, done, site_url, site_exists.")),
			"candidates", list("The teams on your list.", object("team_id, team_name, conflicted.")),
			"scores", list("Your scores.", object("team_id, scores, comment, complete.")), "conflicts", conflictOut,
			"assignment_mode", str("every or assigned."), "scoring_open", boolean("Scoring is open (Judging)."),
			"scored", integer("Teams scored in full."), "left", integer("Teams left.")), at("GET", E+"/judge/queue"))
	handle("hack_score_team", Destructive, "Score a team", "Save your whole points per criterion and a comment for one team, during Judging.",
		in("slug!", slug, "team!", team, "points", map[string]any{"type": "object", "description": "Criterion IDs to whole points, up to each criterion maximum.", "additionalProperties": whole("Points.", 0, 10)}, "comment", chars("A comment for the team, shown without your name.", 0, 1000)),
		out("team_id", str("The team."), "scores", list("Your points.", object("criterion_id, points.")), "comment", str("Your comment."),
			"complete", boolean("Every criterion is scored.")), score)
}

func setRubric(c *mcp.Call) (string, string, any, error) {
	return "PUT", fill(c, E+"/rubric"), map[string]any{"criteria": c.Arg("criteria"), "confirm_score_deletion": c.Arg("confirm") == true}, nil
}

func assign(c *mcp.Call) (string, string, any, error) {
	if c.Arg("grid") != nil {
		return "PUT", fill(c, E+"/assignments"), map[string]any{"assignments": c.Arg("grid"), "confirm": c.Arg("confirm") == true}, nil
	}
	return "POST", fill(c, E+"/assignments/generate"), c.Pick("apply", "confirm"), nil
}

func conflict(c *mcp.Call) (string, string, any, error) {
	if c.Arg("on") == false {
		path := fill(c, E+"/conflicts/{team}")
		if c.Str("judge") != "" {
			path += "?judge_user_id=" + fill(c, "{judge}")
		}
		return "DELETE", path, nil, nil
	}
	return "POST", fill(c, E+"/conflicts"), map[string]any{"team_id": c.Str("team"), "judge_user_id": c.Str("judge")}, nil
}

func score(c *mcp.Call) (string, string, any, error) {
	body := map[string]any{"scores": []any{}}
	if points, ok := c.Arg("points").(map[string]any); ok {
		list := []any{}
		for id, p := range points {
			list = append(list, map[string]any{"criterion_id": id, "points": p})
		}
		body["scores"] = list
	}
	if c.Arg("comment") != nil {
		body["comment"] = c.Str("comment")
	}
	return "PUT", fill(c, E+"/judge/scores/{team}"), body, nil
}
