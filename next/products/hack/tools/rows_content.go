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
		in("slug!", slug, "sponsors", list("Sponsors.", object("name, tier, url, logo_data (a data: image).")),
			"faq", list("Questions.", object("question, answer.")),
			"schedule", list("Schedule rows.", object("title, description, start_at, end_at, in the event's time zone."))),
		page, at("PUT", E+"/content", "sponsors", "faq", "schedule"))
	handle("hack_set_tracks", Destructive|External|Repeatable, "Set the tracks", "Set the event's tracks, in order. A team whose track goes picks again.",
		in("slug!", slug, "tracks!", list("The tracks.", object("slug, name, challenge, prize."))),
		out("items", list("The tracks after.", object("A track."))), at("PUT", E+"/tracks", "tracks"))
	handle("hack_set_event_icon", Destructive|External, "Set the event icon", "Set the event's icon from an image; an empty image clears it.",
		in("slug!", slug, "image_base64", str("The image, base64; empty clears the icon."), "content_type", str("image/png, image/jpeg or image/webp.")),
		out("icon_url", str("The icon's address, or empty when cleared.")), icon)
	handle("hack_set_event_website_mode", Destructive|External|Repeatable, "Choose the event website", "Use the built-in event page, or the organisers' own site at the same address.",
		in("slug!", slug, "mode!", enum("Which page the address shows.", "builtin", "custom")),
		out("mode", str("The mode after."), "url", str("The event's address."), "has_custom_page", boolean("The organisers' own site is published.")),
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
