package tools

// The two in-chat screens' rows (SPEC b1 tools, card 20). Phase 4C adds the
// screens (tools/screens.go) and their views.
func init() {
	handle("hack_show_organiser", Read, "Show the organiser overview", "An in-chat screen: the event's overview, next step, people and judging progress.",
		in("slug!", slug), out("event", object("The event."), "next_step", object("What to do next.")), at("GET", E))
	handle("hack_show_judge", Read, "Show the scoring screen", "An in-chat screen to score one team.",
		in("slug!", slug, "team", str("The team to score.")), out("teams", list("Your teams.", object("A team."))), at("GET", E+"/judge/queue"))
}
