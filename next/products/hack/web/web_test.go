package web_test

import (
	"archive/zip"
	"bytes"
	"context"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
	"simplehost/products/hack/web"
)

// leak is a mention of, or link to, the other product.
var leak = regexp.MustCompile(`(?i)simple host|simple-host\.(app|site)|/dashboard\b`)

// legal are the joint legal texts, served unchanged until the owner rules
// on them: their mentions are counted, not refused.
var legal = map[string]bool{"/terms": true, "/privacy": true, "/privacy.html": true}

// TestEveryAddress is a scripted GET of every address the package serves:
// status, type, and no mention of Simple Host (the legal pages' mentions
// counted); then the app shell loads at every screen's address with every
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
	mentions := map[string]int{}
	for path, w := range addresses {
		r := get(path)
		if r.Status != w.status || !strings.HasPrefix(r.Header.Get("Content-Type"), w.ctype) {
			t.Errorf("GET %s: %d %s, want %d %s", path, r.Status, r.Header.Get("Content-Type"), w.status, w.ctype)
		}
		if n := len(leak.FindAllString(r.Body, -1)); legal[path] {
			mentions[path] = n
		} else if n > 0 {
			m := leak.FindStringIndex(r.Body)
			t.Errorf("GET %s says %q: ...%s...", path, r.Body[m[0]:m[1]], r.Body[max(0, m[0]-60):min(len(r.Body), m[1]+60)])
		}
		if strings.HasPrefix(w.ctype, "text/html") && strings.Contains(r.Body, "<!--sh:") {
			t.Errorf("GET %s: the chrome is not in", path)
		}
	}
	t.Logf("Simple Host mentions in the legal pages, served unchanged: %v", mentions)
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
			if f := get(m[1]); f.Status != 200 {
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
	sort.Strings(folders)
	if strings.Join(folders, " ") != "join-hackathon judge-hackathon run-hackathon" {
		t.Errorf("skills zip holds %v", folders)
	}

	if s := get("/sitemap.xml").Body; !strings.Contains(s, "<loc>https://simple-hack.app/directory</loc>") || strings.Contains(s, "--") {
		t.Errorf("sitemap: %s", s)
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
	if r := testkit.Call(t, off.Browser(), "GET", hacktest.App+"/signin", nil); !strings.Contains(r.Body, `<meta name="sh-google" content=""><meta name="sh-company" content="">`) {
		t.Errorf("nothing configured: %s", r.Body)
	}
	on := hacktest.Start(t, func(c *app.Config) {
		c.GoogleClientID, c.CompanyClientID, c.CompanyLabel = "g", "c", "your company account"
	})
	if r := testkit.Call(t, on.Browser(), "GET", hacktest.App+"/signin", nil); !strings.Contains(r.Body, `<meta name="sh-google" content="1"><meta name="sh-company" content="your company account">`) {
		t.Errorf("both configured: %s", r.Body)
	}
}
