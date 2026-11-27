package tools

import (
	"simplehost/mcp"
	"simplehost/products/hack/core"
)

// The two show tools' answers: what the screen opens on, read through the
// same routes a person's AI reads (GET E, and the judge's queue), so a
// screen adds no powers.

// showOrganiser is hack_show_organiser: the event as GET E gives it, and the
// view to open (overview, people or judging).
func showOrganiser(c *mcp.Call) (string, string, any, error) {
	ev, err := c.Do("GET", fill(c, E), nil)
	if m, _ := ev.(map[string]any); err == nil && m["role"] != "organiser" {
		return "", "", nil, core.ErrNotYourRole
	}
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
