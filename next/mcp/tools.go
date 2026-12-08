package mcp

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"

	"simplehost/core/web"
)

// tool is one row of the table: what the AI app sees, and the route the
// call replays with the caller's identity. A route func returns the method,
// path and JSON body; method "" means the answer is body itself (an in-chat
// screen opens instead of a call, or the tool made its own calls).
//
// The hints follow ONE rule, OpenAI's and MCP's definitions, checked by
// TestEveryToolsOutputAndHints (tools_test.go) against the routes each tool
// really replays:
//   - readOnly: it only reads (every route it calls is a GET, or a POST that
//     only reads: an SQL query, the table list).
//   - destructive: it can delete, overwrite or replace what exists, or end or
//     narrow someone's access (any PUT, PATCH or DELETE, or an SQL statement).
//     A link whose use does that counts too (the whole-site upload link),
//     as does sending an export link by email, which cannot be recalled.
//     Being undoable (the bin, older versions) does not make it false. The
//     one exception is a PATCH that only brings a site back (out of the bin,
//     or online again): nothing is replaced and nobody loses access.
//   - openWorld: it reaches past the person's own account: it emails an
//     address they name, connects an outside domain, changes what the public
//     can read (site contents, availability, access or saved data exposed
//     by rules), can trigger a configured webhook, or acts on someone
//     else's site or account (the operator's holds).
//   - idempotent: calling it again with the same arguments changes nothing
//     more (reads, and PUT/PATCH/DELETE that set a given state; never a POST
//     that adds, a publish, which makes a new version, or a generated code).
type Tool struct {
	Name, Title, About string
	Input, Output      map[string]any
	SecretFields       []string // credential fields omitted from connector monitoring, at any depth
	ReadOnly           bool
	Destructive        bool
	OpenWorld          bool
	Idempotent         bool
	Screen             string // the screen opened by this tool, or the one that uses an app-only tool
	AppOnly            bool   // called by an in-chat screen, hidden from the model
	Operator           bool   // listed and answered for the operator only
	// Unlisted rows are left out of tools/list and reached through run_tool
	// (find_tools finds them); a table with any gets both (mcp.go).
	Unlisted bool
	Route    func(c *Call) (method, path string, body any, err error)
	// View, when set, reshapes the route's answer for the AI app (views.go):
	// no internal ids of people, teams or invitations reach the model.
	View func(c *Call, v map[string]any) map[string]any
	// Fixes rewords a route's refusal (code -> fix) in the tools' terms.
	Fixes map[string]string
}

// Input schema helpers.
func str(d string) map[string]any     { return map[string]any{"type": "string", "description": d} }
func boolean(d string) map[string]any { return map[string]any{"type": "boolean", "description": d} }
func integer(d string) map[string]any { return map[string]any{"type": "integer", "description": d} }
func object(d string) map[string]any  { return map[string]any{"type": "object", "description": d} }
func enum(d string, values ...string) map[string]any {
	return map[string]any{"type": "string", "description": d, "enum": values}
}
func list(d string, item map[string]any) map[string]any {
	return map[string]any{"type": "array", "description": d, "items": item}
}

// in is an object schema: name, schema pairs; names ending in "!" are required.
func in(pairs ...any) map[string]any {
	props, req := map[string]any{}, []string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := pairs[i].(string)
		if n, ok := strings.CutSuffix(name, "!"); ok {
			name = n
			req = append(req, name)
		}
		props[name] = pairs[i+1]
	}
	return map[string]any{"type": "object", "properties": props, "required": req}
}

// site, owner: every site tool takes them.
func siteIn(pairs ...any) map[string]any {
	return in(append([]any{"site!", str("The site's name, or its address (any site you may open)."),
		"owner", str("The team handle (or the person's handle) that owns the site, when it is not yours.")}, pairs...)...)
}

// nsIn: a namespace of a site; tableIn: one table in it.
func nsIn(pairs ...any) map[string]any {
	return siteIn(append([]any{"namespace!", str("The namespace (one SQLite database of the site), like bookings.")}, pairs...)...)
}
func tableIn(pairs ...any) map[string]any {
	return nsIn(append([]any{"table!", str("The table, like bookings.")}, pairs...)...)
}

var emails = list("Email addresses.", str("An email address."))

// Output schema helpers: the fields a tool's structuredContent always or
// may have. Objects stay open (more fields may come).
var (
	oStr  = map[string]any{"type": "string"}
	oNum  = map[string]any{"type": "number"}
	oInt  = map[string]any{"type": "integer"}
	oBool = map[string]any{"type": "boolean"}
	oAny  = map[string]any{}
	oObj  = map[string]any{"type": "object"}
)

func oList(item map[string]any) map[string]any { return map[string]any{"type": "array", "items": item} }
func oNull(t string) map[string]any            { return map[string]any{"type": []any{t, "null"}} }

// out is an output schema: like in, plus the description.
func out(pairs ...any) map[string]any { return in(pairs...) }

var (
	outRows  = out("columns!", oList(oStr), "rows!", oList(oList(oAny)), "next_after!", oStr, "mine!", oList(oBool))
	outItems = func(item map[string]any) map[string]any { return out("items!", oList(item), "next_after!", oStr) }
	outDone  = out("deleted!", oBool)
	outSQL   = out("changes!", oInt, "last_insert_id!", oInt)
	outSite  = out("name!", oStr, "owner!", oStr, "url!", oStr, "live_version!", oInt)
)

// HostTools is Simple Host's tool table: public, so a later product can list
// some of its rows by name (Pick).
var HostTools = []Tool{
	// Account
	{Name: "who_am_i", Title: "Who am I",
		About: "The signed-in account: handle, display name, teams (with member counts) and invitations waiting, key and app names, and use against the limits. " +
			"Leaves out email addresses unless include_email is true.",
		Input: in("include_email", boolean("True only when the person asks which email they are signed in with, or for their team members' emails.")),
		Output: out("email!", oStr, "handle!", oStr, "display_name!", oStr, "operator!", oBool, "home_site!", oAny, "domain!", oStr,
			"teams!", oList(out("handle!", oStr, "display_name!", oStr, "members!", oInt, "invited!", oInt, "member_emails", oList(oStr), "invited_emails", oList(oStr))),
			"invitations!", oList(out("team!", oStr, "display_name!", oStr)), "keys!", oList(out("name!", oStr)), "apps!", oList(out("name!", oStr)),
			"devices!", oList(out("name!", oStr)), "use!", oObj),
		ReadOnly: true, Idempotent: true, Route: whoAmI},
	{Name: "update_account", Title: "Change account names",
		About: "Change the handle, display name, home site (a site shown at the handle's own address) or the domain for all sites, of me or of a team. " +
			"Ask first before changing a handle: old links stop working and the old handle can never be used again.",
		Input: in("owner", str(`"me" (default) or a team handle.`), "handle", str("New handle."), "display_name", str("Display name."),
			"home_site", str(`One of the owner's sites, or "" for the list of listed sites.`), "domain", str(`A domain for all sites, like example.com; "" removes it.`)),
		Output: out("handle", oStr, "display_name", oStr), Destructive: true, OpenWorld: true, Idempotent: true, View: without("id"),
		Route: func(c *Call) (string, string, any, error) {
			return "PATCH", "/v1/owners/" + url.PathEscape(c.or("owner", "me")), c.pick("handle", "display_name", "home_site", "domain"), nil
		}},
	{Name: "download_my_data", Title: "Download my data",
		About: "Confirm before emailing a seven-day download link to your account address. The ZIP contains account details and your personal and team sites, files and saved data.",
		Input: in(), Output: out("status!", oStr, "says!", oStr), Destructive: true,
		Route: fixed("POST", "/v1/me/export")},
	{Name: "delete_account", Title: "Delete my account",
		About: "Permanently delete your account, its keys, connections, sites and saved data. Each team where you are the last member is also deleted with its sites. Public sites removed this way go offline. Ask first.", Input: in(),
		Output: out("deleted!", oBool, "sites!", oInt), Destructive: true, OpenWorld: true, Idempotent: true,
		Route: fixed("DELETE", "/v1/me")},
	// Teams
	{Name: "create_team", Title: "Create a team",
		About: "Make a team, with me as its first member. It has its own handle, so its sites have their own addresses.",
		Input: in("handle!", str("The team's handle."), "display_name", str("Its display name.")), Output: out("handle!", oStr), View: without("id"),
		Route: func(c *Call) (string, string, any, error) {
			return "POST", "/v1/teams", c.pick("handle", "display_name"), nil
		}},
	{Name: "invite_to_team", Title: "Invite to a team",
		About: "Invite someone to a team: Simple Host sends an invitation email to the address given. They become a member only when they accept.",
		Input: in("team!", str("The team's handle."), "email!", str("Their email.")), Output: out("team!", oStr, "invited!", oBool), OpenWorld: true,
		View: func(c *Call, _ map[string]any) map[string]any {
			return map[string]any{"team": c.str("team"), "invited": true}
		},
		Route: func(c *Call) (string, string, any, error) {
			return "POST", "/v1/teams/" + url.PathEscape(c.str("team")) + "/invites", c.pick("email"), nil
		}},
	{Name: "accept_invite", Title: "Accept a team invitation",
		About: "Accept an invitation to a team (who_am_i lists the invitations waiting) and become a member.",
		Input: in("team!", str("The team's handle, as who_am_i lists the invitation.")), Output: out("team!", oStr, "joined!", oBool),
		View: func(c *Call, _ map[string]any) map[string]any {
			return map[string]any{"team": c.str("team"), "joined": true}
		},
		Route: acceptInvite},
	{Name: "remove_from_team", Title: "Remove from a team",
		About: "Remove a member from a team by their email, or leave it (email \"me\"). They lose access to the team's sites. Ask first.",
		Input: in("team!", str("The team's handle."), "email!", str(`The member's email, or "me" to leave.`)), Output: out("removed!", oBool),
		Destructive: true, Idempotent: true, Route: removeFromTeam},
	{Name: "delete_team", Title: "Delete a team",
		About: "Delete a team that has no sites. Its handle can never be used again. Ask first.", Input: in("team!", str("The team's handle.")),
		Output: out("deleted!", oStr), Destructive: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			return "DELETE", "/v1/teams/" + url.PathEscape(c.str("team")), nil, nil
		}},
	// Sites
	{Name: "list_sites", Title: "List my sites",
		About:    "My sites and my teams' sites, most recently changed first, with their addresses. Shown in the chat.",
		Input:    in("q", str("Text to search site names for."), "bin", boolean("List the bin (deleted in the last 7 days) instead.")),
		Output:   out("sites!", oList(out("name!", oStr, "owner!", oStr, "url!", oStr))),
		ReadOnly: true, Idempotent: true, Screen: "my-sites",
		Route: func(c *Call) (string, string, any, error) {
			q := url.Values{"q": {c.str("q")}}
			if c.args["bin"] == true {
				q.Set("bin", "true")
			}
			return "GET", "/v1/sites?" + q.Encode(), nil, nil
		}},
	{Name: "get_site", Title: "Get a site",
		About: "Everything about one site: address, versions, who can open it, domain status, saved data (namespaces and tables), rules, notifications and use. " +
			"Gives how many people are named to open it; their emails only when include_emails is true.",
		Input:  siteIn("include_emails", boolean("True only when the person asks who exactly may open the site.")),
		Output: outSite, ReadOnly: true, Idempotent: true, View: siteView,
		Route: func(c *Call) (string, string, any, error) { p, err := c.site("", nil); return "GET", p, nil, err }},
	{Name: "publish_site", Title: "Publish a site",
		About: "Publish files and get the live address back; anyone with the address can open a new site. Makes the site if it is new. " +
			"Replaces the live files: those not sent are removed, unless keep_other_files is true.",
		Input: siteIn("files", object("Path -> text content, like {\"index.html\": \"...\"}."), "files_base64", object("Path -> base64 content, for images and other binary files."),
			"keep_other_files", boolean("Keep the live files not sent (to change a few files).")),
		Output: out("url!", oStr, "version!", oInt, "site!", oStr), Destructive: true, OpenWorld: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", url.Values{"keep_other_files": {c.str("keep_other_files")}})
			return "PUT", p, c.pick("files", "files_base64"), err
		}},
	{Name: "create_upload_link", Title: "Add photos",
		About: "The photo picker, shown in the chat, where the person adds photos (shrunk on their device) straight to a namespace's file store: photos unless namespace says otherwise. " +
			"A new photos namespace can be read by anyone who can open the site, and written only by the owner. The answer's url is the same picker as a page, for apps without screens.",
		SecretFields: []string{"url", "put"},
		Input:        siteIn("namespace", str("Where photos and files go; photos when left out.")),
		Output:       out("url!", oStr, "namespace!", oStr, "expires_at!", oStr), OpenWorld: true, Screen: "photo-picker",
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("/upload-links", nil)
			return "POST", p, map[string]any{"kind": "files", "namespace": c.or("namespace", "photos"), "public": c.str("namespace") == ""}, err
		}},
	{Name: "create_site_upload_link", Title: "Upload a whole site",
		About: "A one-time link, good for a day, where the person uploads a big site (many photos, a build) as one archive. " +
			"Using it publishes the archive as a new version: it replaces the site's live files, unless the upload keeps the other files. Ask first.",
		SecretFields: []string{"url", "put"},
		Input:        siteIn(),
		Output:       out("url!", oStr, "expires_at!", oStr), Destructive: true, OpenWorld: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("/upload-links", nil)
			return "POST", p, map[string]any{"kind": "archive"}, err
		}},
	{Name: "read_site_file", Title: "Read a site file",
		About:    "Read one published file of any site you may open, like index.html, before changing it.",
		Input:    siteIn("path!", str("The file's path, like index.html.")),
		Output:   out("text", oStr, "type", oStr, "bytes", oInt, "says", oStr),
		ReadOnly: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			parts := strings.Split(strings.TrimPrefix(c.str("path"), "/"), "/")
			for i := range parts {
				parts[i] = url.PathEscape(parts[i])
			}
			p, err := c.site("/files/"+strings.Join(parts, "/"), nil)
			return "GET", p, nil, err
		}},
	{Name: "take_site_offline", Title: "Take a site offline",
		About: "Take a site offline: every address shows a plain offline page until it is put back online. Files and saved data are kept. Ask first.",
		Input: siteIn(), Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true, Route: patchSite(map[string]any{"offline": true})},
	{Name: "put_site_online", Title: "Put a site back online",
		About: "Put an offline site back online, so its address shows the site again to whoever may open it.",
		Input: siteIn(), Output: outSite, View: siteView, OpenWorld: true, Idempotent: true, Route: patchSite(map[string]any{"offline": false})},
	{Name: "set_site_listed", Title: "List a site on my page",
		About:  "Show the site on the owner's public page (listed true), or take it off that page (false). It does not change who can open the site.",
		Input:  siteIn("listed!", boolean("True to show it on the owner's public page, false to take it off.")),
		Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, map[string]any{"listed": c.args["listed"] == true}, err
		}},
	{Name: "rollback_site", Title: "Make an older version live",
		About: "Make a kept version of the site live again (get_site lists the versions). It replaces what visitors see now; the current version stays kept. Ask first.",
		Input: siteIn("version!", integer("The kept version to make live.")), Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, map[string]any{"live_version": c.args["version"]}, err
		}},
	{Name: "restore_site", Title: "Restore a deleted site",
		About: "Bring a site back from the bin (deleted in the last 7 days; list_sites with bin true lists them), with its files and saved data, live again at its address.",
		Input: siteIn(), Output: outSite, View: siteView, OpenWorld: true, Idempotent: true, Route: patchSite(map[string]any{"restore": true})},
	{Name: "delete_site", Title: "Delete a site",
		About: "Move a site to the bin, with its saved data. It can be restored for 7 days. Ask first.", Input: siteIn(),
		Output: out("deleted!", oStr, "restore_until!", oStr), Destructive: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) { p, err := c.site("", nil); return "DELETE", p, nil, err }},
	{Name: "open_site_to_anyone", Title: "Open a site to anyone",
		About: "Let anyone with the address open the site: no passcode and no named people. Ask first.",
		Input: siteIn(), Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true, Route: patchSite(map[string]any{"access": "open"})},
	{Name: "require_passcode", Title: "Require a passcode",
		About: "Visitors need a passcode to open the site. Opens the passcode screen in the chat, where the person sets or sees the passcode, so it never enters the chat. " +
			"A site that had a passcode asks for it again at once. Ask first.",
		Input: siteIn(), Output: out("site!", oStr, "owner", oStr, "says!", oStr), Destructive: true, Idempotent: true, Screen: "passcode",
		Route: requirePasscode},
	{Name: "allow_only_named_people", Title: "Allow only named people",
		About:  "Limit visitors to the people named by email. They sign in on the site. Site managers retain access. Supplying a list replaces the existing list immediately. Ask first.",
		Input:  siteIn("emails", list("The replacement named viewer list. Omit to keep the people already named.", str("An email address."))),
		Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			body := map[string]any{"access": "viewers"}
			if v, ok := c.args["emails"]; ok {
				body["viewers"] = v
			}
			return "PATCH", p, body, err
		}},
	{Name: "add_site_viewers", Title: "Add people who may open a site",
		About: "Add people by email to those who may open the site. A site open to anyone, or behind a passcode, becomes open only to the named people. Ask first.",
		Input: siteIn("emails!", emails), Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, map[string]any{"viewers_add": c.args["emails"]}, err
		}},
	{Name: "remove_site_viewers", Title: "Remove people who may open a site",
		About: "Remove emails from the named viewer list. Those people lose access granted by that list. Ask first.",
		Input: siteIn("emails!", emails), Output: outSite, View: siteView, Destructive: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, map[string]any{"viewers_remove": c.args["emails"]}, err
		}},
	{Name: "sign_out_site_visitors", Title: "Sign out every visitor",
		About: "End every passcode unlock and visitor sign-in on the site: everyone must enter the passcode or sign in again. Ask first.",
		Input: siteIn(), Output: outSite, View: siteView, Destructive: true, Idempotent: true, Route: patchSite(map[string]any{"sign_everyone_out": true})},
	// The passcode screen's own calls (passcode.go): hidden from the model.
	{Name: "passcode_screen_open", Title: "Passcode screen: open", AppOnly: true, Screen: "passcode",
		About:        "The passcode screen's first call: the site's passcode state and, with client_key, a sealed session.",
		SecretFields: []string{"client_key", "server_key", "session"},
		Input:        siteIn("client_key", str("The screen's P-256 public key, base64url.")),
		Output:       out("site!", oStr, "owner!", oStr, "passcode_protected!", oBool, "server_key!", oStr, "session", oStr),
		ReadOnly:     true, Idempotent: true, Route: passcodeStep("begin")},
	{Name: "passcode_screen_show", Title: "Passcode screen: show", AppOnly: true, Screen: "passcode",
		About:        "Show the site's passcode in the screen, sealed for it alone, so it never enters the chat.",
		SecretFields: []string{"server_key", "session", "sealed"},
		Input:        siteIn("session!", str("The session passcode_screen_open gave.")),
		Output:       out("site!", oStr, "passcode_protected!", oBool, "sealed", out("nonce!", oStr, "ciphertext!", oStr), "note", oStr),
		ReadOnly:     true, Idempotent: true, Route: passcodeStep("show")},
	{Name: "passcode_screen_set", Title: "Passcode screen: set", AppOnly: true, Screen: "passcode",
		About:        "Set the passcode the person typed in the screen, sent sealed. Replaces the old passcode: visitors need the new one.",
		SecretFields: []string{"server_key", "session", "ciphertext"},
		Input:        siteIn("session!", str("The session passcode_screen_open gave."), "nonce!", str("AES-GCM nonce, base64url."), "ciphertext!", str("The sealed passcode, base64url.")),
		Output:       out("site!", oStr, "passcode_protected!", oBool), Destructive: true, Idempotent: true, Route: passcodeStep("set")},
	{Name: "passcode_screen_generate", Title: "Passcode screen: new passcode", AppOnly: true, Screen: "passcode",
		About:        "Make a new random passcode and show it sealed in the screen. Replaces the old passcode: visitors need the new one.",
		SecretFields: []string{"server_key", "session", "sealed"},
		Input:        siteIn("session!", str("The session passcode_screen_open gave.")),
		Output:       out("site!", oStr, "passcode_protected!", oBool, "sealed", out("nonce!", oStr, "ciphertext!", oStr)), Destructive: true, Route: passcodeStep("generate")},
	{Name: "set_site_address", Title: "Set a site's address",
		About:  "Connect the site's own domain (answers with the DNS records to add and what is missing), or give it a free short name (<name>.simple-host.app, live at once). \"\" removes either. Ask first.",
		Input:  siteIn("domain", str("Like shop.example.com."), "short_name", str("Like bakery.")),
		Output: outSite, View: siteView, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, c.pick("domain", "short_name"), err
		}},
	{Name: "site_stats", Title: "Site visitor numbers",
		About:  "Visitor numbers of a site: visits per day, top pages, referrers and countries. Shown in the chat.",
		Input:  siteIn("days", integer("Days back, 1 to 365 (30).")),
		Output: out("days!", oList(oObj), "views!", oInt, "people!", oInt, "bots!", oInt), ReadOnly: true, Idempotent: true, Screen: "dashboard",
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("/stats", url.Values{"days": {c.str("days")}})
			return "GET", p, nil, err
		}},
	{Name: "set_notifications", Title: "Set notifications",
		About:  "What the owner is told about on this site, in the AI app and by browser push: data changes in a table, _values or _files, or someone asking for access. Replaces the list; an empty list turns them off.",
		Input:  siteIn("notifications!", list(`Like {"kind": "data", "namespace": "bookings", "target": "bookings"} or {"kind": "access"}.`, object("One notification."))),
		Output: outSite, View: siteView, Destructive: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("", nil)
			return "PATCH", p, c.pick("notifications"), err
		}},
	// Saved data: rows, values and stored files, with the caller's own rights
	// (the routes pages use), on any site they may open.
	{Name: "list_rows", Title: "List rows",
		About: "Read rows of a table in a site's namespace, with your rights (as the site's pages do). Filter by column values; page with after. " +
			"People show as you or visitor-<8 hex>, one label per person on the site; filter by a label in where.",
		Input: tableIn("where", object(`Column -> value: only rows where each column equals it, like {"status": "new"}.`), "order", str("A column to order by (default: oldest first)."),
			"desc", boolean("Newest or largest first."), "after", str("next_after from the previous page."), "limit", integer("Rows per page, 1 to 500 (100).")),
		Output: outRows, ReadOnly: true, Idempotent: true, View: rowsView,
		Route: func(c *Call) (string, string, any, error) {
			q := url.Values{"order": {c.str("order")}, "after": {c.str("after")}, "limit": {c.str("limit")}}
			if c.args["desc"] == true {
				q.Set("desc", "1")
			}
			if w, ok := c.args["where"].(map[string]any); ok {
				for k, v := range w {
					q.Set("where."+k, (&Call{args: map[string]any{"v": v}}).str("v"))
				}
			}
			p, err := c.rows("", q)
			return "GET", p, nil, err
		}},
	{Name: "read_row", Title: "Read a row",
		About:  "Read one row of a table by its id, with your rights.",
		Input:  tableIn("id!", integer("The row's id.")),
		Output: out("columns!", oList(oStr), "row!", oList(oAny), "mine!", oBool), ReadOnly: true, Idempotent: true, View: rowsView,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.rows("/"+url.PathEscape(c.str("id")), nil)
			return "GET", p, nil, err
		}},
	{Name: "add_row", Title: "Add a row",
		About:  "Add one row to a table, with your rights (as a visitor's form does). Answers with its id.",
		Input:  tableIn("row!", object(`Column -> value, like {"name": "Ana", "guests": 2}.`)),
		Output: outSQL, OpenWorld: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.rows("", nil)
			return "POST", p, c.obj("row"), err
		}},
	{Name: "change_row", Title: "Change a row",
		About:  "Change columns of one row by its id, with your rights. The values given replace the old ones.",
		Input:  tableIn("id!", integer("The row's id."), "row!", object("Column -> new value.")),
		Output: out("changes!", oInt), Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.rows("/"+url.PathEscape(c.str("id")), nil)
			return "PATCH", p, c.obj("row"), err
		}},
	{Name: "delete_row", Title: "Delete a row",
		About:  "Delete one row by its id, with your rights. Cannot be undone. Ask first.",
		Input:  tableIn("id!", integer("The row's id.")),
		Output: outDone, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.rows("/"+url.PathEscape(c.str("id")), nil)
			return "DELETE", p, nil, err
		}},
	{Name: "list_values", Title: "List values",
		About:  "Read the values (key -> JSON value, a namespace's _values) of a site, with your rights, like a menu or today's prices. Filter by key prefix; page with after.",
		Input:  nsIn("prefix", str("Only keys that start with this."), "after", str("next_after from the previous page."), "limit", integer("Values per page, 1 to 500 (100).")),
		Output: outItems(out("key!", oStr, "value!", oAny, "mine!", oBool)), ReadOnly: true, Idempotent: true, View: mineView,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.values("", url.Values{"prefix": {c.str("prefix")}, "after": {c.str("after")}, "limit": {c.str("limit")}})
			return "GET", p, nil, err
		}},
	{Name: "read_value", Title: "Read a value",
		About:  "Read one value by its key, with your rights.",
		Input:  nsIn("key!", str("The key, like today.")),
		Output: out("key!", oStr, "value!", oAny, "mine!", oBool), ReadOnly: true, Idempotent: true, View: mineView,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.values("/"+url.PathEscape(c.str("key")), nil)
			return "GET", p, nil, err
		}},
	{Name: "set_value", Title: "Set a value",
		About:  "Set one value by its key, with your rights: adds it, or replaces the value the key had.",
		Input:  nsIn("key!", str("The key, like today."), "value!", map[string]any{"description": "Any JSON value."}),
		Output: out("key!", oStr, "value!", oAny), Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.values("/"+url.PathEscape(c.str("key")), nil)
			return "PUT", p, map[string]any{"value": c.args["value"]}, err
		}},
	{Name: "delete_value", Title: "Delete a value",
		About:  "Delete one value by its key, with your rights. Cannot be undone. Ask first.",
		Input:  nsIn("key!", str("The key.")),
		Output: outDone, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.values("/"+url.PathEscape(c.str("key")), nil)
			return "DELETE", p, nil, err
		}},
	{Name: "list_files", Title: "List stored files",
		About:  "List the files stored in a namespace's file store (photos, visitors' uploads), with your rights. Filter by path prefix; page with after.",
		Input:  nsIn("prefix", str("Only paths that start with this."), "after", str("next_after from the previous page."), "limit", integer("Files per page, 1 to 500 (100).")),
		Output: outItems(out("path!", oStr, "bytes!", oInt, "content_type!", oStr, "mine!", oBool)), ReadOnly: true, Idempotent: true, View: mineView,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.files("", url.Values{"prefix": {c.str("prefix")}, "after": {c.str("after")}, "limit": {c.str("limit")}})
			return "GET", p, nil, err
		}},
	{Name: "save_file", Title: "Store a file",
		About:  "Save a file in a site namespace. Replaces the file at that path. Public file rules can make it visible to everyone. For the person's own photos, prefer create_upload_link.",
		Input:  nsIn("path!", str("Where it goes, like menu/soup.jpg."), "content_base64!", str("The file's bytes, base64."), "content_type", str("Like image/jpeg.")),
		Output: out("path!", oStr, "bytes!", oInt, "content_type!", oStr), Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.files("/"+escPath(c.str("path")), nil)
			if err != nil {
				return "", "", nil, err
			}
			b, err := base64.StdEncoding.DecodeString(c.str("content_base64"))
			if err != nil {
				return "", "", nil, web.Refuse(http.StatusBadRequest, "bad_base64", "Send content_base64 as standard base64.")
			}
			return "PUT", p, File{Bytes: b, Type: c.or("content_type", "application/octet-stream")}, nil
		}},
	{Name: "delete_file", Title: "Delete a stored file",
		About:  "Delete one file from a namespace's file store, with your rights. Cannot be undone. Ask first.",
		Input:  nsIn("path!", str("The file's path, as list_files gives it.")),
		Output: outDone, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.files("/"+escPath(c.str("path")), nil)
			return "DELETE", p, nil, err
		}},
	// The owner's SQL on their own site's namespaces.
	{Name: "list_tables", Title: "List tables",
		About:  "The owner's view of a namespace of their site: every table with its CREATE statement, and the space the namespace and the site use.",
		Input:  nsIn(),
		Output: out("tables!", oList(out("name!", oStr, "sql!", oStr)), "bytes!", oInt, "site_bytes!", oInt, "site_limit!", oInt), ReadOnly: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.sql("schema")
			return "POST", p, map[string]any{}, err
		}},
	{Name: "query_sql", Title: "Query with SQL",
		About: "The owner's read-only SQL on a namespace of their site: one SELECT (or WITH ... SELECT). Values are in the table _values, stored files' records in _files. Statements that change anything are refused. " +
			"People show as you or visitor-<8 hex>, one label per person on the site; a label in the SQL or params means that person.",
		Input:  nsIn("sql!", str("One SELECT statement."), "params", list("Values for ? in order.", map[string]any{})),
		Output: out("columns!", oList(oStr), "rows!", oList(oList(oAny))), ReadOnly: true, Idempotent: true, View: rowsView,
		Fixes: map[string]string{"not_a_read": "query_sql runs one statement that only reads, like SELECT. To change data, call run_sql."},
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.sql("query")
			return "POST", p, c.pick("sql", "params"), err
		}},
	{Name: "run_sql", Title: "Run an SQL statement",
		About: "The owner's SQL statement on a namespace of their site, made if new: CREATE, ALTER, INSERT, UPDATE, DELETE or DROP. It can change or delete data that site rules let anyone read. Ask first before deleting or dropping. " +
			"To read, use query_sql.",
		Input:  nsIn("sql!", str("One statement."), "params", list("Values for ? in order.", map[string]any{})),
		Output: outSQL, Destructive: true, OpenWorld: true,
		Route: func(c *Call) (string, string, any, error) {
			word, _, _ := strings.Cut(strings.Join(strings.Fields(strings.ToLower(c.str("sql"))), " "), " ") // any space, a newline too
			if word == "select" || word == "values" || word == "explain" {
				return "", "", nil, web.Refuse(http.StatusBadRequest, "use_query_sql", "run_sql changes data and answers with no rows. To read, call query_sql with the same arguments.")
			}
			p, err := c.sql("execute")
			return "POST", p, c.pick("sql", "params"), err
		}},
	{Name: "set_data_rules", Title: "Set data rules",
		About:  "Replace a site namespace's rules for tables, _values and _files. By default only the site's managers have access. Rules can let anyone on the internet read or write. Ask first before widening access.",
		Input:  nsIn("rules!", object("Table -> rule set, as in the recipes."), "spam_check", boolean("Anonymous adds must pass the spam check (auth.checked).")),
		Output: out("namespace!", oStr, "rules!", oObj, "spam_check!", oBool), Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			p, err := c.site("/storage/"+url.PathEscape(c.str("namespace"))+"/rules", nil)
			return "PUT", p, c.pick("rules", "spam_check"), err
		}},
	{Name: "get_recipe", Title: "Get a page recipe",
		About: "A page recipe: the data setup, a working page, and who can see what. Use it before building a form or a page that saves entries. " +
			"Topics: inbox (contact, quote, sign-up forms), public (menu, prices), personal (bookings), comments (guestbook), portal (per-client pages), gallery (visitors' photos).",
		Input:  in("topic!", enum("The recipe.", "inbox", "public", "personal", "comments", "portal", "gallery"), "site", str("The site's name, filled into the recipe.")),
		Output: out("topic!", oStr, "text!", oStr), ReadOnly: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			return "GET", "/v1/recipes/" + url.PathEscape(c.str("topic")) + "?" + url.Values{"site": {c.str("site")}}.Encode(), nil, nil
		}},
	// Operator
	{Name: "admin_overview", Title: "Service overview", Operator: true,
		About: "Operator only: people, sites, sizes, sign-ups, reports, network use and API growth.", Input: in("range", str("7d, 14d, 30d or 6m.")),
		Output: oObj, ReadOnly: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			return "GET", "/v1/admin/overview?" + url.Values{"range": {c.str("range")}}.Encode(), nil, nil
		}},
	{Name: "set_hold", Title: "Take down or suspend", Operator: true,
		About: "Operator only: take a site down or restore it (site, taken_down), or suspend or restore an account (person, suspended). Ask first.",
		Input: in("site", str("A site's name or address."), "owner", str("Its owner's handle."), "taken_down", boolean("Take it down, or restore it."),
			"person", str("An account's id."), "suspended", boolean("Suspend it, or restore it."), "reason", str("Shown to the owner.")),
		Output: oObj, Destructive: true, OpenWorld: true, Idempotent: true,
		Route: func(c *Call) (string, string, any, error) {
			if c.str("person") != "" {
				return "PATCH", "/v1/admin/people/" + url.PathEscape(c.str("person")), c.pick("suspended", "reason"), nil
			}
			p, err := c.site("", nil)
			return "PATCH", p, c.pick("taken_down", "reason"), err
		}},
}

// patchSite is a PATCH of the call's site with a fixed body.
func patchSite(body map[string]any) func(*Call) (string, string, any, error) {
	return func(c *Call) (string, string, any, error) { p, err := c.site("", nil); return "PATCH", p, body, err }
}

// requirePasscode turns a site's passcode back on when it has one, and
// points the person to the settings where they can set or see it.
func requirePasscode(c *Call) (string, string, any, error) {
	p, err := c.site("", nil)
	if err != nil {
		return "", "", nil, err
	}
	_, v, err := c.h.do(c.r, http.MethodGet, p, nil)
	if err != nil {
		return "", "", nil, err
	}
	site, _ := v.(map[string]any)
	if _, ok := site["access"]; !ok { // only the owner's view carries access
		return "", "", nil, web.Refuse(http.StatusForbidden, "not_yours", "Only the site's owner or their team can set its passcode.")
	}
	says := "The site is not locked by a passcode until you set one."
	if code, _ := site["passcode"].(string); site["access"] == "passcode" {
		says = "The site already requires its passcode."
	} else if code != "" { // a PATCH when it is on already would sign everyone out
		if _, _, err := c.h.do(c.r, http.MethodPatch, p, map[string]any{"access": "passcode"}); err != nil {
			return "", "", nil, err
		}
		says = "The site requires its saved passcode again."
	}
	name := site["name"].(string)
	owner := site["owner"].(string)
	settings := "https://" + c.h.a.Config.AppDomain + "/dashboard/sites/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "#access"
	says += " Use the passcode screen if it appears, or open the settings in your browser: " + settings
	return "", "", map[string]any{"site": name, "owner": owner, "says": says}, nil
}

func fixed(method, path string) func(*Call) (string, string, any, error) {
	return func(*Call) (string, string, any, error) { return method, path, map[string]any{}, nil }
}

func escPath(p string) string {
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

// The saved-data routes of the call's site and namespace.
func (c *Call) rows(rest string, q url.Values) (string, error) {
	return c.site("/storage/sqlite/"+url.PathEscape(c.str("namespace"))+"/tables/"+url.PathEscape(c.str("table"))+"/rows"+rest, q)
}
func (c *Call) values(rest string, q url.Values) (string, error) {
	return c.site("/storage/kv/"+url.PathEscape(c.str("namespace"))+"/keys"+rest, q)
}
func (c *Call) files(rest string, q url.Values) (string, error) {
	return c.site("/storage/files/"+url.PathEscape(c.str("namespace"))+"/objects"+rest, q)
}
func (c *Call) sql(which string) (string, error) {
	return c.site("/storage/sqlite/"+url.PathEscape(c.str("namespace"))+"/"+which, nil)
}

// obj is an object argument ({} when missing).
func (c *Call) obj(k string) map[string]any {
	if m, ok := c.args[k].(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

// whoAmI is GET /v1/me as the AI sees it: no internal ids, and emails only
// when asked for.
func whoAmI(c *Call) (string, string, any, error) {
	_, v, err := c.h.do(c.r, http.MethodGet, "/v1/me", nil)
	if err != nil {
		return "", "", nil, err
	}
	me, _ := v.(map[string]any)
	withEmail := c.args["include_email"] == true
	names := func(k string, keep ...string) []any {
		l := []any{}
		for _, x := range anyList(me[k]) {
			m, _ := x.(map[string]any)
			o := map[string]any{"name": m["name"]}
			for _, f := range keep {
				if m[f] != nil {
					o[f] = m[f]
				}
			}
			l = append(l, o)
		}
		return l
	}
	teams := []any{}
	for _, t := range anyList(me["teams"]) {
		t, _ := t.(map[string]any)
		members, invited := anyList(t["members"]), anyList(t["invites"])
		o := map[string]any{"handle": t["handle"], "display_name": t["display_name"], "members": len(members), "invited": len(invited)}
		if withEmail {
			o["member_emails"], o["invited_emails"] = field(members, "email"), field(invited, "email")
		}
		teams = append(teams, o)
	}
	invitations := []any{}
	for _, i := range anyList(me["invitations"]) {
		i, _ := i.(map[string]any)
		invitations = append(invitations, map[string]any{"team": i["team"], "display_name": i["display_name"]})
	}
	email := ""
	if withEmail {
		email, _ = me["email"].(string)
	}
	domain, _ := me["domain"].(string)
	return "", "", map[string]any{"email": email, "handle": me["handle"], "display_name": me["display_name"], "operator": me["operator"] == true,
		"home_site": me["home_site"], "domain": domain, "teams": teams, "invitations": invitations,
		"keys": names("keys", "created_at", "last_used_at"), "apps": names("apps", "connected_at"), "devices": names("devices", "created_at"), "use": me["use"]}, nil
}

func anyList(v any) []any { l, _ := v.([]any); return l }

func field(l []any, k string) []any {
	out := []any{}
	for _, x := range l {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m[k])
		}
	}
	return out
}

// acceptInvite finds the invitation to the team named (or takes the old
// tools' invitation id) and accepts it.
func acceptInvite(c *Call) (string, string, any, error) {
	id := c.str("id") // next/compat only
	if id == "" {
		_, v, err := c.h.do(c.r, http.MethodGet, "/v1/me", nil)
		if err != nil {
			return "", "", nil, err
		}
		me, _ := v.(map[string]any)
		for _, i := range anyList(me["invitations"]) {
			if i, _ := i.(map[string]any); strings.EqualFold(stringOf(i["team"]), c.str("team")) {
				id = stringOf(i["id"])
			}
		}
		if id == "" {
			return "", "", nil, web.Refuse(http.StatusNotFound, "no_invitation", "No invitation to the team "+c.str("team")+" is waiting. who_am_i lists the invitations.")
		}
	}
	return "POST", "/v1/invites/" + url.PathEscape(id) + "/accept", map[string]any{}, nil
}

// removeFromTeam finds the member by email ("me": the caller) in the team,
// or takes the old tools' person id.
func removeFromTeam(c *Call) (string, string, any, error) {
	team, person := c.str("team"), c.str("person") // person: next/compat only
	if person == "" {
		_, v, err := c.h.do(c.r, http.MethodGet, "/v1/me", nil)
		if err != nil {
			return "", "", nil, err
		}
		me, _ := v.(map[string]any)
		email := c.str("email")
		if strings.EqualFold(email, "me") {
			email = stringOf(me["email"])
		}
		for _, t := range anyList(me["teams"]) {
			if t, _ := t.(map[string]any); strings.EqualFold(stringOf(t["handle"]), team) {
				for _, m := range anyList(t["members"]) {
					if m, _ := m.(map[string]any); strings.EqualFold(stringOf(m["email"]), email) {
						person = stringOf(m["id"])
					}
				}
			}
		}
		if person == "" {
			return "", "", nil, web.Refuse(http.StatusNotFound, "not_member", "Nobody with that email is a member of "+team+". who_am_i with include_email lists the members.")
		}
	}
	return "DELETE", "/v1/teams/" + url.PathEscape(team) + "/members/" + url.PathEscape(person), nil, nil
}

func stringOf(v any) string { s, _ := v.(string); return s }
