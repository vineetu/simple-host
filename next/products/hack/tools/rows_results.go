package tools

// results' rows (SPEC b1 results: 9 tools). Phase 4A fills the schemas.
func init() {
	handle("hack_get_voting", Read, "Read the ballot", "The people's choice ballot: team names and site links, your vote, open or closed.",
		in("slug!", slug), out("teams", list("The teams.", object("A team.")), "my_vote", str("Your vote."), "open", boolean("Voting is open.")),
		at("GET", E+"/vote"))
	handle("hack_vote", Change, "Vote", "Vote for one team in people's choice, or change your vote. Not for your own team.",
		in("slug!", slug, "team!", str("The team's name in its address.")), out("my_vote", str("Your vote after.")), at("PUT", E+"/vote", "team"))
	handle("hack_preview_results", Read, "Preview results", "Organisers: the live standings with tie groups, and what is published.",
		in("slug!", slug), out("standings", list("Teams in place order.", object("A team.")), "ties", list("Tie groups.", object("A group.")),
			"published", boolean("Published.")), at("GET", E+"/results"))
	handle("hack_publish_results", Change, "Publish results", "Publish the results. Untouched ties share a place; give an order only for the tie groups you choose. Ask first.",
		in("slug!", slug, "rank_overrides", list("Places for teams of the tie groups you order.", object("team_id and rank."))),
		out("published", boolean("Done."), "results", object("The snapshot.")), at("POST", E+"/results/publish", "rank_overrides"))
	handle("hack_set_results_view", Change, "Choose what the public sees", "Winners only or the full ranking, totals or not, entries public or not.",
		in("slug!", slug, "view!", object("full_ranking, show_totals, entries_public.")), out("view", object("The view after.")), at("PATCH", E+"/results", "view"))
	handle("hack_get_results", Read, "Read the results", "The published results; a team member also gets their place, total if shown, and the judges' comments.",
		in("slug!", slug), out("results", object("The published results."), "my_team", object("Your team's place and comments.")), at("GET", E+"/my-results"))
	handle("hack_export_entries", Read, "Export entries", "Organisers: a short-lived link to a zip of every entry: cards, screenshots and site files. Keep it private.",
		in("slug!", slug), out("url", str("The download link."), "expires_at", str("When it stops working.")), at("POST", E+"/export/entries.zip/link"))
	handle("hack_export_results", Read, "Export results", "Organisers: the results spreadsheet: places, totals, track winners and every judge's points.",
		in("slug!", slug), out("name", str("The file's name."), "content_type", str("text/csv."), "content_base64", str("The file.")), file(E+"/export/results.csv"))
	handle("hack_export_people", Read, "Export people", "Organisers: the people spreadsheet: name, email, role, team and answers. Keep it private.",
		in("slug!", slug), out("name", str("The file's name."), "content_type", str("text/csv."), "content_base64", str("The file.")), file(E+"/export/people.csv"))
}
