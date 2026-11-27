package tools

import "simplehost/mcp"

// sites' rows (SPEC b1 sites: 2 tools). Webhooks have no tools (SPEC b1).
func init() {
	site := object("The site: name (for publish_site), owner (the event, for publish_site's owner), url, exists, live_version, " +
		"frozen (stopped taking changes), deadline, taken_down and taken_down_reason.")
	handle("hack_get_team_site", Read, "Find my team's site", "Your team's site: its name, owner, address, live version, deadline and whether it is frozen. Publish it with publish_site.",
		in("slug!", slug), out("site", site), at("GET", E+"/site"))
	handle("hack_take_down_team_site", Destructive, "Take a team site down", "Organisers: take a team's site down with a reason (bad content), or restore it. Ask first.",
		in("slug!", slug, "team!", str("The team's name in its address."), "on!", boolean("Take down (true) or restore (false)."), "reason", str("Why, shown to the team.")),
		out("team", str("The team."), "taken_down", boolean("Its state after."), "reason", str("The reason.")), takeDown)
}

func takeDown(c *mcp.Call) (string, string, any, error) {
	if c.Arg("on") == false {
		return "POST", fill(c, E+"/teams/{team}/restore"), nil, nil
	}
	return "POST", fill(c, E+"/teams/{team}/takedown"), c.Pick("reason"), nil
}
