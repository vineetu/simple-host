package tools

// The two in-chat screens' rows (SPEC b1 tools, card 20): each opens its
// screen (screens.go) on what its route reads (views.go).
func init() {
	handle("hack_show_organiser", Read, "Show the organiser screen", "An in-chat screen for organisers: the event's overview and next step, its people, and judging progress.",
		in("slug!", slug, "view", enum("What to open on (default overview).", "overview", "people", "judging")),
		out("slug", str("The event."), "view", str("What it opened on."), "event", object("The event, as hack_get_event gives it.")), showOrganiser, eventLinkFields...)
	screen("organiser")
	handle("hack_show_judge", Read, "Show the scoring screen", "An in-chat screen for judges: your teams, and scoring one team.",
		in("slug!", slug, "team", str("The team to score (its name in its address); without it, your teams.")),
		out("slug", str("The event."), "view", str("queue or score."), "team", str("The team being scored."),
			"event", object("The event, as hack_get_event gives it."), "queue", object("Your judging, as hack_get_judge_queue gives it.")), showJudge, eventLinkFields...)
	screen("judge")
}
