package tools

// results' rows (SPEC b1 results: 9 tools).
func init() {
	team := str("The team's name in its address.")
	row := object("A team's line: team_id, team, team_name, rank (null: no score), tied, tie_decider (score, criterion, unresolved: shares the place, organiser), " +
		"total, raw_total, normalised_total, deciding_mode, track, track_rank, track_winner, prize.")
	public := object("The results as the public sees them: published, published_at, ranking (full) or winners, track_winners, peoples_choice.")
	view := []any{"full_ranking", boolean("The full ranking (true) or winners only (false)."), "show_totals", boolean("Totals are shown."),
		"entries_public", boolean("Every judged entry shows on the event page from Judging on.")}
	handle("hack_set_peoples_choice", Destructive|External|Repeatable, "People's choice on or off", "Organisers: turn people's choice voting on or off. It runs during Judging for anyone signed in; votes are kept when it goes off.",
		in("slug!", slug, "enabled!", boolean("On or off.")), out("enabled", boolean("After."), "status", enum("Where voting stands.", "disabled", "upcoming", "open", "closed")),
		at("PUT", E+"/voting", "enabled"))
	handle("hack_get_voting", Read, "Read the ballot", "The people's choice ballot: team names and site links, open or closed, your vote and your own team; the count once results are published.",
		in("slug!", slug), out("title", str("The event."), "status", enum("Where voting stands.", "disabled", "upcoming", "open", "closed"),
			"options", list("The teams on the ballot.", object("A team: team, team_name, url (its site).")), "my_vote", str("The team you voted for."),
			"own_team", str("Your own team, which you cannot vote for."), "ranking", list("Votes per team, once published.", object("team, team_name, votes, rank."))),
		at("GET", E+"/vote"))
	handle("hack_vote", Destructive|Repeatable, "Vote", "Vote for one team in people's choice, or change your vote. Open during Judging; not for your own team.",
		in("slug!", slug, "team!", team), out("team", str("Your vote after."), "changed", boolean("It replaced a vote for another team.")), at("PUT", E+"/vote", "team"))
	handle("hack_preview_results", Read, "Preview results", "Organisers: the live standings with their tie groups, what is published, and what the public sees.",
		in("slug!", slug), out(append([]any{"standings", list("The live standings in place order.", row),
			"ties", list("Tie groups: teams sharing a place. Leave one out to let it share the place.", object("rank and teams (team ids).")),
			"published", boolean("Results are published."), "published_at", nullable(str("When.")), "results", nullable(list("The published rows (null before).", row)),
			"voting", boolean("People's choice is on."), "peoples_choice", list("Votes per team, as published.", object("team, team_name, votes, rank."))}, view...)...),
		at("GET", E+"/results"))
	handle("hack_publish_results", Destructive|External, "Publish results", "Organisers, in Results: publish, or publish again. Untouched ties share a place; give rank_overrides only for the tie groups you order, each of their teams with its own place. Ask first.",
		in("slug!", slug, "rank_overrides", list("For each tie group you order, every one of its teams with its place.", fields("team_id!", str("Team ID in this tie."), "rank!", map[string]any{"type": "integer", "minimum": 1}))),
		out("published", boolean("Done."), "published_at", str("When."), "results", list("The snapshot, in place order.", row)), at("POST", E+"/results/publish", "rank_overrides"))
	handle("hack_set_results_view", Destructive|External|Repeatable, "Choose what the public sees", "Organisers: winners only or the full ranking, totals or not, entries public or not. Give only what changes.",
		in(append([]any{"slug!", slug}, view...)...), out(view...), at("PATCH", E+"/results", "full_ranking", "show_totals", "entries_public"))
	handle("hack_get_results", Read, "Read the results", "The published results; a team member also gets their place, total if shown, the track they won and the judges' comments, without names.",
		in("slug!", slug), out("published", boolean("Results are published."), "results", public, "rank", nullable(integer("Your team's place.")), "tied", boolean("Shared."),
			"ranked_teams", integer("How many teams have a place."), "total", nullable(map[string]any{"type": "number", "description": "Your total, when shown."}), "track", nullable(object("Your track.")),
			"track_rank", nullable(integer("Your team's place within its track.")), "deciding_mode", enum("The scoring mode used to rank your team.", "raw", "normalised"),
			"raw_total", nullable(map[string]any{"type": "number", "description": "Your team's unadjusted total, when totals are shown."}),
			"normalised_total", nullable(map[string]any{"type": "number", "description": "Your team's total adjusted for judge scoring differences, when available and totals are shown."}),
			"track_winner", boolean("Your team won its track."), "comments", list("The judges' comments.", str("A comment.")),
			"shown_publicly", boolean("Your entry shows on the event page."), "entry", object("Your entry's card.")),
		at("GET", E+"/my-results"))
	handle("hack_export_entries", Change|External, "Export entries", "Organisers: a short-lived link to a zip of every entry: per team its card, its screenshot and its site's files, and one sheet of all. Keep it private.",
		in("slug!", slug), out("url", str("The download link."), "name", str("The file's name."), "expires_at", str("When it stops working.")),
		at("POST", E+"/export/entries.zip/link"), "url")
	handle("hack_export_results", Read, "Export results", "Organisers: the results spreadsheet: places, totals, track winners, people's choice votes and every judge's points.",
		in("slug!", slug), out("name", str("The file's name."), "content_type", str("text/csv."), "content_base64", str("The file.")), file(E+"/export/results.csv"))
	handle("hack_export_people", Read, "Export people", "Organisers: the people spreadsheet: name, email, role, team and sign-up answers. Keep it private.",
		in("slug!", slug), out("name", str("The file's name."), "content_type", str("text/csv."), "content_base64", str("The file.")), file(E+"/export/people.csv"))
}
