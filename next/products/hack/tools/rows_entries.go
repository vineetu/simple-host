package tools

import "simplehost/mcp"

// entries' rows (SPEC b1 entries: 7 tools). Phase 2B fills the schemas.
func init() {
	team := str("The team's name in its address.")
	handle("hack_get_entry", Read, "Read my team's entry", "Your team's summary card, the entry rules, and what is missing.",
		in("slug!", slug), out("entry", object("The card."), "rules", object("What is required."), "missing", list("Required items not there.", str("An item."))),
		at("GET", E+"/entry"))
	handle("hack_update_entry", Change, "Change my team's entry", "Fill or change your team's card and screenshot, until the deadline.",
		in("slug!", slug, "card!", object("The card's fields to set.")), out("entry", object("The card after."), "status", str("Ready, or what is missing.")),
		at("PUT", E+"/entry", "card"))
	handle("hack_get_entries", Read, "List entries", "Organisers: every entry with its status (Ready, Missing, Incomplete, Excluded) and the entry rules.",
		in("slug!", slug), out("entries", list("Entries.", object("An entry.")), "rules", object("The entry rules.")), at("GET", E+"/entries"))
	handle("hack_set_entry_rules", Change, "Set entry rules", "Set each evidence item as required, optional or off. Shows first which teams a tighter rule affects.",
		in("slug!", slug, "fields!", object("Item name to required, optional or off.")), out("rules", object("The rules after."), "affected", list("Teams affected.", str("A team."))),
		at("PUT", E+"/entry-rules", "fields"))
	handle("hack_set_entry_excluded", Change, "Exclude an entry", "Organisers: take a team's entry out of judging, or put it back.",
		in("slug!", slug, "team!", team, "excluded!", boolean("Out (true) or back in (false).")), out("excluded", boolean("After.")), exclude)
	handle("hack_set_team_deadline", Change, "Give a team more time", "Organisers: set one team's own deadline; empty uses the event's again.",
		in("slug!", slug, "team!", team, "deadline", str("The new time, RFC 3339; empty for the event's.")), out("deadline", str("The team's deadline after.")),
		at("PUT", E+"/teams/{team}/deadline", "deadline"))
	handle("hack_list_submissions", Read, "See every entry", "From Judging on: every team's card and site address. No scores.",
		in("slug!", slug), out("submissions", list("Entries.", object("An entry."))), at("GET", E+"/submissions"))
}

func exclude(c *mcp.Call) (string, string, any, error) {
	if c.Arg("excluded") == false {
		return "POST", fill(c, E+"/teams/{team}/entry/include"), nil, nil
	}
	return "POST", fill(c, E+"/teams/{team}/entry/exclude"), nil, nil
}
