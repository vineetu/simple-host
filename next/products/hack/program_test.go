package hack_test

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"simplehost/access/teams"
	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/ops/export"
	"simplehost/ops/idle"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	hackweb "simplehost/products/hack/web"
	"simplehost/products/hack/web/dist"
)

var leak = regexp.MustCompile(`(?i)simple[ -]?host|simple-host\.(app|site)|/dashboard`)

// TestNothingSaysSimpleHost crawls what the Simple Hack program serves and
// mails, from an empty database: its app shell and every file of it, the
// API (built and not built), the AI connection and its discovery
// documents, an event's and a team's addresses (live, taken down, missing),
// and the mails it sends (sign-in code, co-organiser invitation, download
// link, idle-site warning). Nothing may say Simple Host, simple-host.app or
// .site, or /dashboard; and Simple Host's own surfaces are not there.
func TestNothingSaysSimpleHost(t *testing.T) {
	t.Run("public pages with shared mail sender", func(t *testing.T) {
		k := hacktest.Start(t, func(c *app.Config) { c.MailFrom = "Mail <noreply@simple-host.app>" })
		for _, page := range hackweb.Pages {
			r := testkit.Call(t, k.Browser(), "GET", hacktest.App+page.Path, nil)
			if r.Status != 200 || strings.Contains(strings.ToLower(r.Body), "simple-host.app") {
				t.Errorf("%s: missing page or Simple Host address", page.Path)
			}
			switch page.Path {
			case "/support", "/privacy", "/terms", "/report":
				if !strings.Contains(r.Body, "mailto:hello@simple-hack.app") {
					t.Errorf("%s lacks the support mailbox", page.Path)
				}
			}
		}
	})
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	seen := map[string]string{}
	get := func(p hacktest.Person, method, url string, body any, header ...string) testkit.Res {
		t.Helper()
		if !strings.HasPrefix(url, "https://") {
			url = hacktest.App + url
		}
		if method != "GET" {
			header = append(header, "X-SH-CSRF", "1")
		}
		r := testkit.Call(t, p.Browser, method, url, body, header...)
		text := r.Body
		for name, v := range r.Header {
			text += "\n" + name + ": " + strings.Join(v, ", ")
		}
		seen[fmt.Sprintf("%s %s #%d", method, url, len(seen))] = text
		return r
	}
	org, ann := f.Organiser, f.Participant
	nobody := hacktest.Person{Browser: k.Browser()}

	// The app shell at every screen's address, and every file it is built of.
	for _, p := range []string{"/signin?hop=x", "/events", "/events/new", "/account", "/e/night/manage", "/e/night/team", "/e/night/judge",
		"/e/night/vote", "/e/night/apply", "/join/abc", "/judge/abc", "/team/abc"} {
		if r := get(nobody, "GET", p, nil); r.Status != 200 || !strings.Contains(r.Body, `<div id="root">`) {
			t.Errorf("shell at %s: %d", p, r.Status)
		}
	}
	fs.WalkDir(dist.Files, "files/hack/app", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if r := get(nobody, "GET", "/"+strings.TrimPrefix(p, "files/"), nil); r.Status != 200 {
				t.Errorf("%s: %d", p, r.Status)
			}
		}
		return nil
	})

	// The API: Hack's and the platform's, signed in and not; an unknown
	// address answers the platform's not found.
	r := get(org, "GET", "/v1/hack/not-a-route", nil)
	if r.Status != 404 {
		t.Errorf("an unknown route: %d %s", r.Status, r.Body)
	}
	get(org, "PATCH", "/v1/hack/events/night", map[string]any{"name": "x"})
	get(nobody, "GET", "/v1/hack/events/night", nil)
	get(org, "GET", "/v1/me", nil)
	get(org, "GET", "/v1/keys", nil)
	get(nobody, "GET", "/v1/me", nil)
	get(org, "GET", "/v1/nothing-here", nil)
	// The platform's account words under Simple Hack's brand: a key that does
	// not work, a download that ran out, the retired agent sign-in.
	for _, c := range []struct{ method, path, header, says string }{
		{"GET", "/v1/me", "X-API-Key", "Make a new key in the Account page"},
		{"GET", "/v1/exports/nothing", "", "Ask for a new one in the Account page."},
		{"POST", "/v1/auth", "", "https://simple-hack.app/account#keys"},
	} {
		h := []string{}
		if c.header != "" {
			h = append(h, c.header, "sh_live_not_a_key")
		}
		if r := get(nobody, c.method, c.path, map[string]any{}, h...); !strings.Contains(r.Body, c.says) {
			t.Errorf("%s %s: %d %s", c.method, c.path, r.Status, r.Body)
		}
	}
	get(ann, "PUT", "/v1/sites/mine", map[string]any{"files": map[string]string{"index.html": "x"}}, "Content-Type", "application/json")
	if r := get(ann, "PUT", "/v1/sites/team-ann?owner=night", map[string]any{"files": map[string]string{"index.html": "<h1>Ann</h1>"}},
		"Content-Type", "application/json"); r.Status != 200 {
		t.Fatalf("publish: %d %s", r.Status, r.Body)
	}
	get(ann, "GET", "/v1/sites/team-ann?owner=night", nil)
	get(ann, "GET", "/v1/sites", nil)

	// The AI connection.
	mcp := func(method string, params any) {
		get(org, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, "X-API-Key", org.Key)
	}
	mcp("initialize", map[string]any{})
	mcp("tools/list", nil)
	mcp("resources/list", nil)
	mcp("tools/call", map[string]any{"name": "hack_get_event", "arguments": map[string]any{"slug": "night"}})
	mcp("tools/call", map[string]any{"name": "who_am_i", "arguments": map[string]any{}})
	mcp("tools/call", map[string]any{"name": "list_tables", "arguments": map[string]any{"site": "team-ann", "owner": "night"}})
	mcp("tools/call", map[string]any{"name": "publish_site", "arguments": map[string]any{"site": "mine", "files": map[string]string{"index.html": "x"}}})
	for _, p := range []string{"/.well-known/oauth-authorization-server", "/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		if r := get(nobody, "GET", p, nil); r.Status != 200 || !strings.Contains(r.Body, "simple-hack.app") {
			t.Errorf("%s: %d %s", p, r.Status, r.Body)
		}
	}

	// The addresses: the team site live, then taken down; the event's
	// address; one that does not exist; the page helper.
	if r := get(nobody, "GET", "https://team-ann--night.simple-hack.app/", nil); r.Status != 200 || !strings.Contains(r.Body, "Ann") {
		t.Errorf("team site: %d %s", r.Status, r.Body)
	}
	get(nobody, "GET", "https://team-ann--night.simple-hack.app/_sh/page.js", nil)
	get(nobody, "GET", "https://night.simple-hack.app/", nil, "Accept", "text/html")
	if r := get(nobody, "GET", "https://nope--night.simple-hack.app/", nil, "Accept", "text/html"); r.Status != 404 {
		t.Errorf("a missing team site: %d", r.Status)
	}
	get(nobody, "GET", "https://team-ann.night.simple-hack.app/", nil, "Accept", "text/html")
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.TakeDownTeamSite(ctx, k.App, tx, f.Team, true, "Spam")
		return err
	})
	if r := get(nobody, "GET", "https://team-ann--night.simple-hack.app/", nil, "Accept", "text/html"); r.Status != 410 {
		t.Errorf("a taken-down team site: %d", r.Status)
	}

	// Simple Hack's own home and llms.txt; Simple Host's own surfaces are not served.
	for _, p := range []string{"/", "/llms.txt"} {
		if r := get(org, "GET", p, nil); r.Status != 200 {
			t.Errorf("GET %s: %d, want Simple Hack's own", p, r.Status)
		}
	}
	for _, p := range []string{"/dashboard", "/install", "/setup", "/admin", "/manifest.webmanifest"} {
		if r := get(org, "GET", p, nil); r.Status != 404 {
			t.Errorf("GET %s: %d, want 404", p, r.Status)
		}
	}
	if r := get(org, "POST", "/v1/teams", map[string]string{"handle": "mine"}); r.Status != 404 {
		t.Errorf("platform teams are open on Simple Hack: %d", r.Status)
	}

	// The mails: sign-in codes (made above), a co-organiser invitation, the
	// download link, the idle-site warning.
	if _, err := teams.Invite(ctx, k.App, f.Event.ID, f.Event.Name, org.ID, org.Email, "cara@example.com", core.EventsURL(k.App)); err != nil {
		t.Fatal(err)
	}
	if m := k.Mail.To("cara@example.com"); len(m) != 1 || !strings.Contains(m[0].Text, "on Simple Hack") || !strings.Contains(m[0].Text, "https://simple-hack.app/events") {
		t.Errorf("invitation: %+v", m)
	}
	get(ann, "POST", "/v1/me/export", nil)
	if _, err := export.Next(ctx, k.App); err != nil {
		t.Fatal(err)
	}
	k.Exec(t, `UPDATE sites SET changed_at = now() - interval '200 days', last_visit_at = NULL, created_at = now() - interval '200 days'`)
	if err := idle.Sweep(ctx, k.App); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, m := range k.Mail.All() {
		seen["mail to "+m.To+": "+m.Subject] = m.From + "\n" + m.Subject + "\n" + m.Text + "\n" + m.HTML
		switch {
		case strings.Contains(m.Subject, "code"):
			kinds["code"] = true
		case strings.Contains(m.Subject, "invited"):
			kinds["invite"] = true
		case strings.Contains(m.Subject, "removed in 30 days"):
			kinds["idle"] = true
			if !strings.HasPrefix(m.Subject, "Your Simple Hack site ") {
				t.Errorf("idle subject: %s", m.Subject)
			}
		default:
			kinds["download"] = true
		}
	}
	if len(kinds) != 4 {
		t.Errorf("mails crawled: %v", kinds)
	}

	for what, text := range seen {
		if m := leak.FindStringIndex(text); m != nil {
			t.Errorf("%s says %q: ...%s...", what, text[m[0]:m[1]], text[max(0, m[0]-80):min(len(text), m[1]+80)])
		}
	}
	if len(seen) < 60 {
		t.Errorf("the crawl saw only %d answers", len(seen))
	}
}
