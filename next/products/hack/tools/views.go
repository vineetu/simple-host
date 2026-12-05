package tools

import "simplehost/mcp"

// The two show tools' answers: what the screen opens on, read through the
// same routes a person's AI reads, so a screen adds no powers and refuses
// whom its routes refuse.

func eventView(_ *mcp.Call, v map[string]any) map[string]any {
	if me, ok := v["me"].(map[string]any); ok {
		delete(me, "user_id")
	}
	omitNoticeIDs(v)
	return v
}

func omitNoticeIDs(event map[string]any) {
	notices, _ := event["needs_you"].([]any)
	for _, item := range notices {
		notice, _ := item.(map[string]any)
		if notice["kind"] == "news" {
			delete(notice, "id")
		}
	}
}

func eventListView(_ *mcp.Call, v map[string]any) map[string]any {
	events, _ := v["events"].([]any)
	for _, item := range events {
		event, _ := item.(map[string]any)
		omitNoticeIDs(event)
	}
	return v
}

func readEvent(c *mcp.Call) (map[string]any, error) {
	data, err := c.Do("GET", fill(c, E), nil)
	if err != nil {
		return nil, err
	}
	ev, _ := data.(map[string]any)
	return eventView(c, ev), nil
}

// showOrganiser is hack_show_organiser: the event as GET E gives it, and the
// view to open (overview, people or judging). GET E answers every role (each
// sees their own view of the event), so the screen first reads the people
// list, which only organisers may read: its refusal is the screen's.
func showOrganiser(c *mcp.Call) (string, string, any, error) {
	if _, err := c.Do("GET", fill(c, E+"/people"), nil); err != nil {
		return "", "", nil, err
	}
	ev, err := readEvent(c)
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
	ev, err := readEvent(c)
	out := map[string]any{"slug": c.Str("slug"), "view": "queue", "event": ev, "queue": queue}
	if team := c.Str("team"); team != "" {
		out["view"], out["team"] = "score", team
	}
	return "", "", out, err
}
