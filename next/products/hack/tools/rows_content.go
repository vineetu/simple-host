package tools

import "simplehost/mcp"

// content's rows (SPEC b1 content: 5 tools). Phase 4B fills the schemas.
func init() {
	handle("hack_get_content", Read, "Read the event page", "The event page: its sections, look, tracks and website mode.",
		in("slug!", slug), out("sections", object("The page's sections."), "look", object("Theme, colour, icon."),
			"tracks", list("The tracks, in order.", object("A track.")), "website_mode", str("builtin or custom.")),
		at("GET", E+"/content"))
	handle("hack_set_content", Change, "Change the event page", "Set the event page's sections.",
		in("slug!", slug, "sections!", object("The sections to set.")), out("sections", object("The sections after.")),
		at("PUT", E+"/content", "sections"))
	handle("hack_set_tracks", Change, "Set the tracks", "Set the event's tracks, in order.",
		in("slug!", slug, "tracks!", list("The tracks.", object("A track: name, challenge, prize."))), out("tracks", list("The tracks after.", object("A track."))),
		at("PUT", E+"/tracks", "tracks"))
	handle("hack_set_event_icon", Change, "Set the event icon", "Set the event's icon from an image; an empty image clears it.",
		in("slug!", slug, "image_base64", str("The image, base64; empty clears the icon."), "content_type", str("image/png, image/jpeg or image/webp.")),
		out("icon_url", str("The icon's address, or empty when cleared.")), icon)
	handle("hack_set_event_website_mode", Change, "Choose the event website", "Use the built-in event page, or the organisers' own site at the same address.",
		in("slug!", slug, "mode!", enum("Which page the address shows.", "builtin", "custom")), out("mode", str("The mode after.")),
		at("PATCH", E+"/website", "mode"))
}

// icon sets or clears the event icon (E/icon).
func icon(c *mcp.Call) (string, string, any, error) {
	if c.Str("image_base64") == "" {
		return "DELETE", fill(c, E+"/icon"), nil, nil
	}
	return "PUT", fill(c, E+"/icon"), c.Pick("image_base64", "content_type"), nil
}
