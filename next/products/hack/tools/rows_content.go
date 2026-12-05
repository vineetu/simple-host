package tools

import (
	"encoding/base64"
	"net/http"

	"simplehost/core/web"
	"simplehost/mcp"
)

// content's rows (SPEC b1 content: 5 tools), each replaying its route.
func init() {
	page := out("sponsors", list("Sponsors.", object("name, tier, url, logo_data.")), "faq", list("Questions.", object("question, answer.")),
		"schedule", list("The organisers' schedule.", object("title, description, start_at, end_at, prompt.")),
		"fixed_schedule", list("Rows from the event's own times.", object("A row.")),
		"tracks", list("The tracks, in order.", object("A track.")), "look", object("theme, accent_color, color, icon_url."),
		"website_mode", str("builtin or custom."))
	handle("hack_get_content", Read, "Read the event page", "The event page: sponsors, FAQ, schedule, tracks, look and website mode. Its words (about, rules, prizes) are in hack_get_event.",
		in("slug!", slug), page, at("GET", E+"/content"))
	handle("hack_set_content", Destructive|External|Repeatable, "Change the event page", "Set the event page's sponsors, FAQ or schedule; a part you leave out stays. Set about, rules and prizes with hack_update_event.",
		in("slug!", slug, "sponsors", items("Sponsors.", 0, 20, fields("name!", chars("Sponsor.", 1, 100), "tier", chars("Tier.", 0, 60), "url", str("Website."), "logo_data", chars("Image data URL.", 0, 180000))),
			"faq", items("FAQ.", 0, 30, fields("question!", chars("Question.", 1, 200), "answer!", chars("Answer.", 1, 2000))),
			"schedule", items("Schedule in the event time zone.", 0, 100, fields("title!", chars("Title.", 1, 120), "description", chars("Description.", 0, 500), "start_at!", str("Start."), "end_at!", str("End after start."), "prompt", enum("Stage prompt.", "", "open", "building", "judging", "results", "publish_results")))),
		page, at("PUT", E+"/content", "sponsors", "faq", "schedule"))
	handle("hack_set_tracks", Destructive|External|Repeatable, "Set the tracks", "Set the event's tracks, in order. A team whose track goes picks again.",
		in("slug!", slug, "tracks!", items("Tracks.", 0, 12, fields("slug!", chars("Unique lowercase address name.", 1, 80), "name!", chars("Track name.", 1, 80), "challenge", chars("Challenge.", 0, 3000), "prize", chars("Prize.", 0, 1000)))),
		out("items", list("The tracks after.", object("A track."))), at("PUT", E+"/tracks", "tracks"))
	handle("hack_set_event_icon", Destructive|External, "Set the event icon", "Set the event's icon from an image; an empty image clears it.",
		in("slug!", slug, "image_base64", str("The image, base64; empty clears the icon."), "content_type", str("image/png, image/jpeg or image/webp.")),
		out("icon_url", str("The icon's address, or empty when cleared.")), icon)
	handle("hack_set_event_website_mode", Destructive|External|Repeatable, "Choose the event website", "Use the built-in event page, or the organisers' own site at the same address.",
		in("slug!", slug, "mode!", enum("Which page the address shows.", "builtin", "custom")),
		out("mode", str("The mode after."), "url", str("The event's address."), "builtin_url", str("The built-in event page."),
			"site", str("The event site name."), "owner", str("The event site owner for site tools."), "active_version", integer("The live version of the custom site, when one exists."), "has_custom_page", boolean("The organisers' own site is published.")),
		at("PATCH", E+"/website", "mode"))
}

// icon sets or clears the event icon (E/icon).
func icon(c *mcp.Call) (string, string, any, error) {
	if c.Str("image_base64") == "" {
		return "DELETE", fill(c, E+"/icon"), nil, nil
	}
	b, err := base64.StdEncoding.DecodeString(c.Str("image_base64"))
	if err != nil {
		return "", "", nil, web.Refuse(http.StatusBadRequest, "bad_icon", "Send the image as base64.")
	}
	return "PUT", fill(c, E+"/icon"), mcp.File{Bytes: b, Type: c.Str("content_type")}, nil
}
