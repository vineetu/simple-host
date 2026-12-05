package tools

import (
	"encoding/base64"
	"net/http"

	"simplehost/core/web"
	"simplehost/mcp"
	"simplehost/products/hack/core/rules/hackentries"
)

// entries' rows (SPEC b1 entries: 7 tools).
func init() {
	team := str("The team's name in its address.")
	cardIn := fields("title", chars("Project name.", 0, 80), "tagline", chars("One-line solution.", 0, 160),
		"problem", chars("Problem.", 0, 140), "audience", chars("Audience.", 0, 100), "description", chars("Description.", 0, 5000),
		"video_url", chars("Video URL.", 0, 500), "code_url", chars("Code URL.", 0, 500), "track", str("Track slug."),
		"tools", items("Tools used.", 0, 10, chars("Tool name.", 1, 30)), "maturity", enum("What works today.", "", "working", "partial", "concept"))
	ruleFields := fields()
	for _, name := range hackentries.RuleFields {
		values := []string{"required", "optional", "off"}
		if hackentries.OneOfFields[name] {
			values = append(values, "one_of")
		}
		ruleFields["properties"].(map[string]any)[name] = enum("Entry requirement.", values...)
	}
	card := object("The card: title, tagline, problem, audience, tools, maturity, description, video_url, code_url, track, site_url, has_screenshot.")
	rules := object("The entry rules: fields (each item required, optional, off or one_of), summary (what to show, in words), has_tracks.")
	status := enum("ready, missing (before the deadline), incomplete (after it) or excluded.", "ready", "missing", "incomplete", "excluded")
	entry := out("team", str("Your team."), "entry", card, "rules", rules, "status", status,
		"missing", list("Required items not there.", str("An item.")), "missing_text", str("What is missing, in words."),
		"complete", boolean("Nothing required is missing."), "editable", boolean("The team can still change it."), "deadline", nullable(str("The team's deadline.")),
		"site", object("The team site: exists, live_version."), "refusal", str("Why it cannot change, when it cannot."))
	handle("hack_get_entry", Read, "Read my team's entry", "Your team's summary card, the entry rules, what is missing, and its status.",
		in("slug!", slug), entry, at("GET", E+"/entry"))
	handle("hack_update_entry", Destructive|External, "Change my team's entry", "Fill or change your team's card and screenshot, until the deadline. There is no submit: the entry is what is there at the deadline.",
		in("slug!", slug, "card", cardIn, "screenshot_base64", str("A PNG, JPEG or WebP screenshot of at most 2 MB, as base64.")), entry, updateEntry)
	handle("hack_get_entries", Read, "List entries", "Organisers: every entry with its status (ready, missing, incomplete, excluded), the counts and the entry rules.",
		in("slug!", slug), out("entries", list("Entries.", object("An entry: team, the card, status, missing, excluded, deadline.")),
			"counts", object("How many entries have each status."), "rules", rules), at("GET", E+"/entries"))
	handle("hack_set_entry_rules", Destructive|Repeatable, "Set entry rules", "Organisers: set items as required, optional, off or one_of. Run with dry_run first to see which teams a tighter rule affects.",
		in("slug!", slug, "fields!", ruleFields,
			"dry_run", boolean("Only show which teams it affects; save nothing.")),
		out("rules", rules, "affected", list("Teams the change leaves short of an item.", str("A team.")), "saved", boolean("Saved.")), setRules)
	handle("hack_set_entry_excluded", Destructive|External|Repeatable, "Exclude an entry", "Organisers: take a team's entry out of judging, or put it back.",
		in("slug!", slug, "team!", team, "excluded!", boolean("Out (true) or back in (false).")),
		out("team", str("The team."), "excluded", boolean("After.")), exclude)
	handle("hack_set_team_deadline", Destructive|External|Repeatable, "Give a team more time", "Organisers: set one team's own deadline; empty gives it the event's again. Extra time ends when Judging starts.",
		in("slug!", slug, "team!", team, "deadline", str("The new time, RFC 3339; empty for the event's.")),
		out("team", str("The team."), "deadline", nullable(str("The team's deadline after.")), "extended", boolean("It has its own deadline.")),
		at("PUT", E+"/teams/{team}/deadline", "deadline"))
	handle("hack_get_entry_screenshot", Read, "Read an entry screenshot", "Read one team's submitted screenshot for judging. Organisers may read it; judges may read it once the entry is judgeable.",
		in("slug!", slug, "team!", team), out("name", str("Filename if supplied."), "content_type!", str("Image media type."), "content_base64!", str("Image bytes as base64.")), file(E+"/teams/{team}/screenshot"))
	handle("hack_list_submissions", Read, "See every entry", "From Judging on: every team's card and site address. No scores.",
		in("slug!", slug), out("submissions", list("Entries.", object("An entry: team, team_name, the card, site_url."))), at("GET", E+"/submissions"))
}

// updateEntry sends the screenshot first, when there is one, then the card.
func updateEntry(c *mcp.Call) (string, string, any, error) {
	if raw := c.Str("screenshot_base64"); raw != "" {
		b, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return "", "", nil, web.Refuse(http.StatusBadRequest, "bad_image", "Send the screenshot as standard base64.")
		}
		if _, err := c.Do("PUT", fill(c, E+"/entry/screenshot"), mcp.File{Bytes: b, Type: "application/octet-stream"}); err != nil {
			return "", "", nil, err
		}
	}
	card, _ := c.Arg("card").(map[string]any)
	if card == nil {
		card = map[string]any{}
	}
	return "PUT", fill(c, E+"/entry"), card, nil
}

func setRules(c *mcp.Call) (string, string, any, error) {
	path := fill(c, E+"/entry-rules")
	if c.Arg("dry_run") == true {
		path += "?dry_run=1"
	}
	return "PUT", path, c.Pick("fields"), nil
}

func exclude(c *mcp.Call) (string, string, any, error) {
	if c.Arg("excluded") == false {
		return "POST", fill(c, E+"/teams/{team}/entry/include"), nil, nil
	}
	return "POST", fill(c, E+"/teams/{team}/entry/exclude"), nil, nil
}
