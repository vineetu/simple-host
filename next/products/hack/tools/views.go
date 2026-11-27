package tools

import "simplehost/mcp"

// The two show tools' answers: what the screen opens on, read through the
// same routes a person's AI reads, so a screen adds no powers and refuses
// whom its routes refuse.

// showOrganiser is hack_show_organiser: the event as GET E gives it, and the
// view to open (overview, people or judging). GET E answers every role (each
// sees their own view of the event), so the screen first reads the people
// list, which only organisers may read: its refusal is the screen's.
func showOrganiser(c *mcp.Call) (string, string, any, error) {
	if _, err := c.Do("GET", fill(c, E+"/people"), nil); err != nil {
		return "", "", nil, err
	}
	ev, err := c.Do("GET", fill(c, E), nil)
	view := c.Str("view")
	if view != "people" && view != "judging" {
		view = "overview"
	}
	return "", "", map[string]any{"slug": c.Str("slug"), "view": view, "event": ev}, err
}

// showJudge is hack_show_judge: the event and the judge's queue, opened on
// one team's scoring when team is given.
func showJudge(c *mcp.Call) (string, string, any, error) {
	queue, err := c.Do("GET", fill(c, E+"/judge/queue"), nil)
	if err != nil {
		return "", "", nil, err
	}
	ev, err := c.Do("GET", fill(c, E), nil)
	out := map[string]any{"slug": c.Str("slug"), "view": "queue", "event": ev, "queue": queue}
	if team := c.Str("team"); team != "" {
		out["view"], out["team"] = "score", team
	}
	return "", "", out, err
}
