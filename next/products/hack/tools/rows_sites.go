package tools

import (
	"net/url"

	"simplehost/mcp"
)

// sites' rows (SPEC b1 sites: 2 tools), and the webhooks' three: what a
// person does on the Website and Notifications screens an AI app does too
// (the owner's rule: AI apps and people are the same).
func init() {
	site := object("The site: name (for publish_site), owner (the event, for publish_site's owner), url, exists, live_version, " +
		"frozen (stopped taking changes), deadline, taken_down and taken_down_reason.")
	handle("hack_get_team_site", Read, "Find my team's site", "Your team's site: its name, owner, address, live version, deadline and whether it is frozen. Publish it with publish_site.",
		in("slug!", slug), out("site", site), at("GET", E+"/site"))
	handle("hack_take_down_team_site", Destructive, "Take a team site down", "Organisers: take a team's site down with a reason (bad content), or restore it. Ask first.",
		in("slug!", slug, "team!", str("The team's name in its address."), "on!", boolean("Take down (true) or restore (false)."), "reason", str("Why, shown to the team.")),
		out("team", str("The team."), "taken_down", boolean("Its state after."), "reason", str("The reason.")), takeDown)
}

func init() {
	site := str("The site: the team's name in its address for a team site; leave it out for the event's own site.")
	hook := object("A webhook: id, site, url, events, storage, label, state (active or paused), created_at, last_attempt_at, last_success_at, last_result.")
	handle("hack_get_webhooks", Read, "List webhooks", "The webhooks of your team's site, or (organisers) the event's own site: each address called when a visitor saves something.",
		in("slug!", slug, "site", site), out("notifications", list("The webhooks.", hook), "limits", object("enabled, per_site, history_days, can_manage, can_create.")), hooks(""))
	handle("hack_add_webhook", Change, "Add a webhook", "Have a site call your own server's address (https) when a visitor adds or changes a record or uploads a file. Answers the signing secret once: keep it.",
		in("slug!", slug, "site", site, "url!", str("The https address to call."), "events!", list("What calls it.", enum("An event.", "record.added", "record.changed", "file.uploaded")),
			"storage", str("Only this saved-data collection (all when left out)."), "label", str("A name for it.")),
		out("notification", hook, "secret", str("The signing secret, shown this once.")), hooks("POST", "url", "events", "storage", "label"))
	handle("hack_remove_webhook", Destructive, "Remove a webhook", "Stop a site calling a webhook's address, and drop its history. Ask first.",
		in("slug!", slug, "site", site, "id!", str("The webhook's id, from hack_get_webhooks.")), out("deleted", boolean("Done.")), hooks("DELETE"))
}

// hooks is a route to the site's webhooks: the list (method ""), one added
// (POST, with fields) or one removed (DELETE, by id). The site is the
// team's, or the event's own when none is named.
func hooks(method string, fields ...string) Route {
	return func(c *mcp.Call) (string, string, any, error) {
		site := c.Str("site")
		if site == "" {
			site = c.Str("slug")
		}
		path := "/v1/sites/" + url.PathEscape(site) + "/notifications"
		q := "?event=" + url.QueryEscape(c.Str("slug"))
		switch method {
		case "":
			return "GET", path + q, nil, nil
		case "DELETE":
			return "DELETE", path + "/" + url.PathEscape(c.Str("id")) + q, nil, nil
		}
		return method, path + q, c.Pick(fields...), nil
	}
}

func takeDown(c *mcp.Call) (string, string, any, error) {
	if c.Arg("on") == false {
		return "POST", fill(c, E+"/teams/{team}/restore"), nil, nil
	}
	return "POST", fill(c, E+"/teams/{team}/takedown"), c.Pick("reason"), nil
}
