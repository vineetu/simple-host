package web_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/testkit"
	"simplehost/products/hack"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/web"
)

// leak is a mention of, or link to, the other product.
var leak = regexp.MustCompile(`(?i)simple host|simple-host\.(app|site)|/dashboard\b`)

// TestEveryAddress is a scripted GET of every address the package serves:
// status, type, and no mention of Simple Host; then the app shell loads at every screen's address with every
// file it names, the skills zip holds the three skills, and the sitemap
// lists the pages.
func TestEveryAddress(t *testing.T) {
	k := hacktest.Start(t)
	nobody := k.Browser()
	get := func(path string) testkit.Res {
		t.Helper()
		return testkit.Call(t, nobody, "GET", hacktest.App+path, nil)
	}
	type want struct {
		status int
		ctype  string
	}
	addresses := map[string]want{"/": {200, "text/html"}, "/directory": {200, "text/html"}, "/skills.zip": {200, "application/zip"},
		"/sitemap.xml": {200, "application/xml"}, "/no-such-page": {404, "text/html"}, "/v1/no-such-route": {404, "application/json"}}
	for _, p := range web.Pages {
		addresses[p.Path] = want{200, "text/html"}
	}
	for _, f := range web.Files {
		addresses[f.Path] = want{200, strings.Split(f.Type, ";")[0]}
	}
	for _, name := range web.Film {
		addresses["/film/"+name] = want{200, map[bool]string{true: "video/", false: "image/jpeg"}[!strings.HasSuffix(name, ".jpg")]}
	}
	for path, w := range addresses {
		r := get(path)
		if r.Status != w.status || !strings.HasPrefix(r.Header.Get("Content-Type"), w.ctype) {
			t.Errorf("GET %s: %d %s, want %d %s", path, r.Status, r.Header.Get("Content-Type"), w.status, w.ctype)
		}
		if leak.MatchString(r.Body) {
			m := leak.FindStringIndex(r.Body)
			t.Errorf("GET %s says %q: ...%s...", path, r.Body[m[0]:m[1]], r.Body[max(0, m[0]-60):min(len(r.Body), m[1]+60)])
		}
		if strings.HasPrefix(w.ctype, "text/html") && strings.Contains(r.Body, "<!--sh:") {
			t.Errorf("GET %s: the chrome is not in", path)
		}
	}
	for _, path := range []string{"/features", "/features.html"} {
		body := get(path).Body
		if strings.Count(body, "<details>") != 9 || !strings.Contains(body, `href="/features" aria-current="page"`) {
			t.Errorf("%s: incomplete features map", path)
		}
	}
	for _, path := range append([]string{"/hack/themes.css", "/auth.js"}, codePaths()...) {
		r := get(path)
		tag := r.Header.Get("ETag")
		if r.Status != 200 || tag == "" || r.Header.Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d, cache %q, tag %q", path, r.Status, r.Header.Get("Cache-Control"), tag)
			continue
		}
		if again := testkit.Call(t, nobody, "GET", hacktest.App+path, nil, "If-None-Match", tag); again.Status != 304 {
			t.Errorf("%s: revalidation returned %d", path, again.Status)
		}
	}
	// The owner's films play on the home and companies pages, and seek.
	for page, film := range map[string]string{"/": "hack-film-", "/companies": "hack-companies-film-"} {
		if b := get(page).Body; !strings.Contains(b, `id="player"`) || !strings.Contains(b, "/film/"+film+"1280-poster.jpg") {
			t.Errorf("%s has no film", page)
		}
	}
	if r := testkit.Call(t, nobody, "GET", hacktest.App+"/film/hack-film-390.mp4", nil, "Range", "bytes=0-99"); r.Status != 206 || len(r.Body) != 100 {
		t.Errorf("the film does not seek: %d, %d bytes", r.Status, len(r.Body))
	}
	if home := get("/").Body; !strings.Contains(home, `<header class="sh-header sh-hack">`) || !regexp.MustCompile(`<script nonce="[^"]+">`).MatchString(home) {
		t.Errorf("home page chrome or script nonce")
	}

	// The app shell, from the new program, at every screen's address, and
	// every file it names.
	shellFiles := regexp.MustCompile(`(?:src|href)="(/hack/app/[^"]+)"`)
	for _, p := range web.Screens {
		p = strings.NewReplacer("{slug}", "night", "{code}", "abc").Replace(p)
		r := get(p)
		if r.Status != 200 || !strings.Contains(r.Body, `<div id="root">`) || leak.MatchString(r.Body) {
			t.Fatalf("shell at %s: %d", p, r.Status)
		}
		for _, m := range shellFiles.FindAllStringSubmatch(r.Body, -1) {
			if f := get(m[1]); f.Status != 200 || !strings.Contains(f.Header.Get("Cache-Control"), "immutable") {
				t.Errorf("shell file %s: %d", m[1], f.Status)
			}
		}
	}

	// The skills zip: the three hackathon skills, each a folder with its SKILL.md.
	z := get("/skills.zip")
	zr, err := zip.NewReader(bytes.NewReader([]byte(z.Body)), int64(len(z.Body)))
	if err != nil {
		t.Fatal(err)
	}
	var folders []string
	for _, f := range zr.File {
		if dir, name, _ := strings.Cut(f.Name, "/"); name == "SKILL.md" {
			folders = append(folders, dir)
		}
	}
	skill, err := zr.Open("join-hackathon/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	defer skill.Close()
	guide, err := io.ReadAll(skill)
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"Decline", "sell, promote or facilitate", "credit repair", "noncommercial demo"} {
		if !strings.Contains(string(guide), rule) {
			t.Errorf("website instructions omit %q", rule)
		}
	}
	sort.Strings(folders)
	if strings.Join(folders, " ") != "join-hackathon judge-hackathon run-hackathon" {
		t.Errorf("skills zip holds %v", folders)
	}

	if s := get("/sitemap.xml").Body; !strings.Contains(s, "<loc>https://simple-hack.app/directory</loc>") || strings.Contains(s, "--") {
		t.Errorf("sitemap: %s", s)
	}
}

func TestPublishedEventAndAccountInformation(t *testing.T) {
	k := hacktest.Start(t)
	for page, facts := range map[string][]string{
		"/privacy":     {"seven days", "Team messages stay", "180 days without use", "people, entries or results export", "each tool call to AgentCat", "what the app sent and what came back", "your account identifier", "never send passcodes or secrets", "https://agentcat.com/privacy/", "while our project exists", "30 days for export", "delete your tool call records", "Database backups are kept for up to 30 days, then deleted", "https://resend.com/legal/privacy-policy", "https://resend.com/security"},
		"/terms":       {"account details", "files and saved data", "people, entries or results export", "regardless of licensing", "noncommercial demo"},
		"/support":     {"account details", "files and saved data", "people, entries or results export"},
		"/get-started": {"<b>Home</b>", "<b>Settings</b> → <b>Judging</b>", "<b>Event page</b> → <b>Tracks</b>", "choose <b>Connect</b> in the Simple Hack approval window", "team--event.simple-hack.app", "winners by default", "anonymous judges’ comments"},
	} {
		body := testkit.Call(t, k.Browser(), "GET", hacktest.App+page, nil)
		for _, stale := range map[string][]string{
			"/terms":       {"everything you have", "unless you are licensed"},
			"/get-started": {"<b>Allow</b>", "<b>Overview</b>", "its <b>Tracks</b> tab"},
		}[page] {
			if strings.Contains(body.Body, stale) {
				t.Errorf("%s still says %q", page, stale)
			}
		}
		for _, fact := range facts {
			if body.Status != 200 || !strings.Contains(body.Body, fact) {
				t.Errorf("%s missing %q", page, fact)
			}
		}
	}
}

func TestContactIsEscapedInPageTextAndAttributes(t *testing.T) {
	t.Setenv("SH_SUPPORT_EMAIL", "<b>help</b>@example.test")
	cfg := hack.Config()
	k := hacktest.Start(t, func(c *app.Config) { c.SupportEmail = cfg.SupportEmail })
	const escaped = "&lt;b&gt;help&lt;/b&gt;@example.test"
	for _, path := range []string{"/privacy", "/terms", "/support", "/report"} {
		body := testkit.Call(t, k.Browser(), "GET", hacktest.App+path, nil).Body
		if strings.Contains(body, "<b>help</b>") || !strings.Contains(body, `href="mailto:`+escaped+`">`+escaped+`</a>`) || path == "/report" && !strings.Contains(body, `data-support-contact="`+escaped+`"`) {
			t.Errorf("%s: mailbox was not escaped in every context", path)
		}
	}
}

// TestDirectory is Find a hackathon's rules: only listed events appear,
// never one in Draft or Ended; Apply shows only while the event takes
// sign-ups and leads to the Apply screen; the page is written by the
// server, indexable, and listed events are in the sitemap.
func TestDirectory(t *testing.T) {
	k := hacktest.Start(t)
	events := map[string]hacktest.Fixture{}
	for slug, stage := range map[string]string{"listed": core.Open, "quiet": core.Open, "late": core.Judging, "early": core.Draft, "over": core.Ended} {
		events[slug] = k.Event(t, slug, stage)
	}
	list := []string{"listed", "late", "early", "over"}
	if slices.Contains(core.Pending(), "fact sign-up (people)") {
		// people is not built in this tree: a stand-in answers its fact
		// the way PATCH E/directory leaves it.
		ids := map[string]bool{}
		for _, s := range list {
			ids[events[s].Event.ID] = true
		}
		core.SignupOf.Provide("people", func(_ context.Context, _ *app.App, _ db.Q, id string) (core.Signup, error) {
			return core.Signup{Listed: ids[id], AcceptNewPeople: true}, nil
		})
	} else {
		for _, s := range list {
			k.Call(t, events[s].Organiser, "PATCH", "/v1/hack/events/"+s+"/directory", map[string]bool{"listed": true})
		}
	}
	r := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/directory", nil)
	if r.Status != 200 || r.Header.Get("X-Robots-Tag") != "" {
		t.Fatalf("directory: %d %v", r.Status, r.Header)
	}
	for slug, shown := range map[string]bool{"listed": true, "late": true, "quiet": false, "early": false, "over": false} {
		if got := strings.Contains(r.Body, `href="https://`+slug+`.simple-hack.app/"`); got != shown {
			t.Errorf("%s shown: %v, want %v", slug, got, shown)
		}
	}
	if !strings.Contains(r.Body, `href="/e/listed/apply"`) || strings.Contains(r.Body, `href="/e/late/apply"`) {
		t.Errorf("Apply only while sign-up is open:\n%s", r.Body)
	}
	if s := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/sitemap.xml", nil).Body; !strings.Contains(s, "https://listed.simple-hack.app/") || strings.Contains(s, "quiet") {
		t.Errorf("sitemap: %s", s)
	}
}

// TestHeaderReadsTheSession: a server-written page's header says signed in
// from the request's session, never from a key kept in the browser.
func TestHeaderReadsTheSession(t *testing.T) {
	k := hacktest.Start(t)
	ann := k.Person(t, "ann")
	for _, p := range web.Pages {
		if r := k.Call(t, ann, "GET", p.Path, nil); !strings.Contains(r.Body, `<header class="sh-header sh-hack" data-signed-in>`) {
			t.Errorf("%s signed in: the header is not marked", p.Path)
		} else if strings.Contains(r.Body, "getItem('apiKey')") {
			t.Errorf("%s reads the old browser key", p.Path)
		}
	}
	if r := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/", nil); strings.Contains(r.Body, "data-signed-in>") || !strings.Contains(r.Body, `class="sh-header sh-hack"`) {
		t.Errorf("/ signed out: %d", r.Status)
	}
}

// TestSignInWays: the shell offers Google and the company sign-in exactly
// when they are configured.
func TestSignInWays(t *testing.T) {
	off := hacktest.Start(t, func(c *app.Config) { c.GoogleClientID = "" })
	if r := testkit.Call(t, off.Browser(), "GET", hacktest.App+"/signin?next=/oauth/authorize", nil); !strings.Contains(r.Body, `<meta name="sh-review" content="">`) || !strings.Contains(r.Body, `<meta name="sh-google" content="">`) || !strings.Contains(r.Body, `<meta name="sh-company" content="">`) {
		t.Errorf("nothing configured: %s", r.Body)
	}
	on := hacktest.Start(t, func(c *app.Config) {
		c.GoogleClientID, c.CompanyClientID, c.CompanyLabel = "g", "c", "your company account"
	})
	if r := testkit.Call(t, on.Browser(), "GET", hacktest.App+"/signin", nil); !strings.Contains(r.Body, `<meta name="sh-google" content="1">`) || !strings.Contains(r.Body, `<meta name="sh-company" content="your company account">`) {
		t.Errorf("both configured: %s", r.Body)
	}
}

func codePaths() []string {
	var paths []string
	for _, f := range web.Files {
		if strings.HasSuffix(f.Path, ".css") || strings.HasSuffix(f.Path, ".js") {
			paths = append(paths, f.Path)
		}
	}
	return paths
}

// TestWriteCataloguePages captures the mounted routes and the files they load.
func TestWriteCataloguePages(t *testing.T) {
	dir := os.Getenv("SH_HACK_PAGES")
	if dir == "" {
		t.Skip("SH_HACK_PAGES not set")
	}
	k := hacktest.Start(t)
	client := k.Browser()
	save := func(name, path string, status int) {
		t.Helper()
		r := testkit.Call(t, client, "GET", hacktest.App+path, nil)
		if r.Status != status {
			t.Fatalf("GET %s: %d", path, r.Status)
		}
		name = filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(r.Body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, page := range web.Pages {
		if strings.HasSuffix(page.Path, ".html") {
			continue
		}
		save(page.File, page.Path, 200)
	}
	save("home.html", "/", 200)
	event := k.Event(t, "makers", core.Open)
	if r := k.Call(t, event.Organiser, "PATCH", "/v1/hack/events/makers/directory", map[string]bool{"listed": true}); r.Status != 200 {
		t.Fatalf("list event: %d", r.Status)
	}
	save("directory.html", "/directory", 200)
	save("notfound.html", "/missing-page", 404)
	save("setup.html", "/setup", 404)
	save("account-corner.html", "/account-corner", 200)
	for _, f := range web.Files {
		save(f.Path, f.Path, 200)
	}
	for _, name := range web.Film {
		save("film/"+name, "/film/"+name, 200)
	}
	save("hack/themes.css", "/hack/themes.css", 200)
}

func TestGetStartedEntrySteps(t *testing.T) {
	k := hacktest.Start(t)
	r := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/get-started", nil)
	if r.Status != 200 || !strings.Contains(r.Body, "Save changes") || strings.Contains(r.Body, "Save draft") || !strings.Contains(r.Body, "Press Submit") {
		t.Fatal("get-started should describe saving and submitting the entry card before the deadline")
	}
}

func TestAdminPage(t *testing.T) {
	k := hacktest.Start(t)
	person := k.Person(t, "reader")
	for _, b := range []*http.Client{k.Browser(), person.Browser} {
		got := testkit.Call(t, b, "GET", hacktest.App+"/admin", nil)
		missing := testkit.Call(t, b, "GET", hacktest.App+"/no-such-page", nil)
		if got.Status != 404 || got.Body != missing.Body {
			t.Errorf("admin without access: %d, want the ordinary missing page", got.Status)
		}
	}
	if _, ok, err := k.App.People.FirstOperator(t.Context(), person.Email); err != nil || !ok {
		t.Fatal("operator", err)
	}
	got := k.Call(t, person, "GET", "/admin", nil)
	if got.Status != 200 || got.Header.Get("Cache-Control") != "no-store" || got.Body != k.Call(t, person, "GET", "/account", nil).Body {
		t.Errorf("admin as operator: %d, want the uncached app shell", got.Status)
	}
}
