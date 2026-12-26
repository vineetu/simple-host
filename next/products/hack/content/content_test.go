package content_test

import (
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.600s, want %d with %q", what, status, body, wantStatus, has)
	}
}

// Card 2: a draft event's page shows the organiser's sections (to them
// only); switching to custom serves the organisers' own site at the same
// address, and back to built-in serves the page again, the same page for
// the same content.
func TestEventPage(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Draft)
	E := "/v1/hack/events/night"
	r := k.Call(t, f.Organiser, "PATCH", E, map[string]any{"about": "Build lamps for the village.", "theme": "garden", "tagline": "One night, many lamps"})
	want(t, "the page's words", r.Status, r.Body, 200, `"theme":"garden"`)
	r = k.Call(t, f.Organiser, "PUT", E+"/content", map[string]any{"faq": []map[string]string{{"question": "Who can join?", "answer": "Anyone."}}})
	want(t, "the FAQ", r.Status, r.Body, 200, "Who can join?")
	r = k.Call(t, f.Organiser, "PUT", E+"/tracks", map[string]any{"tracks": []map[string]string{{"slug": "light", "name": "Light"}}})
	want(t, "the tracks", r.Status, r.Body, 200, `"name":"Light"`)

	r = k.Call(t, f.Organiser, "GET", "/e/night", nil)
	want(t, "the draft page for its organiser", r.Status, r.Body, 200, "Build lamps for the village.")
	for _, s := range []string{"Who can join?", "Light", `data-theme="garden"`, "Not open yet"} {
		want(t, "the draft page shows "+s, r.Status, r.Body, 200, s)
	}
	if r.Header.Get("X-Robots-Tag") != "noindex" {
		t.Fatal("a draft page is indexed")
	}
	stranger := k.Person(t, "zed")
	r = k.Call(t, stranger, "GET", "/e/night", nil)
	want(t, "the draft page for anyone else", r.Status, r.Body, 404, "This event isn’t open yet.")
	host := "https://night." + hacktest.Domain + "/"
	r = testkit.Call(t, k.Browser(), "GET", host, nil)
	want(t, "public draft address", r.Status, r.Body, 404, "This event isn’t open yet.")
	if strings.Contains(r.Body, "Build lamps") || strings.Contains(r.Body, "One night, many lamps") || r.Header.Get("X-Robots-Tag") != "noindex" {
		t.Fatal("draft page exposes event details or permits indexing")
	}

	// Open: the page is public, at both addresses, and the same each time.
	r = k.Call(t, f.Organiser, "POST", E+"/stage", map[string]string{"stage": "open"})
	want(t, "open", r.Status, r.Body, 200, `"stage":"open"`)
	a := testkit.Call(t, k.Browser(), "GET", host, nil)
	want(t, "the page on its own address", a.Status, a.Body, 200, "Build lamps for the village.")
	b := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/e/night", nil)
	if b.Body != a.Body || a.Header.Get("ETag") == "" {
		t.Fatal("the same content gave two pages")
	}

	// Custom: the organisers' own site at the same address.
	r = k.Call(t, f.Organiser, "PATCH", E+"/website", map[string]string{"mode": "custom"})
	want(t, "custom before publishing", r.Status, r.Body, 409, "website_not_published")
	r = k.Call(t, f.Organiser, "PUT", "/v1/sites/night?owner=night", map[string]any{"files": map[string]string{"index.html": "<h1>Our own night</h1>"}})
	want(t, "publish the event site", r.Status, r.Body, 200, `"version":1`)
	r = k.Call(t, f.Organiser, "PATCH", E+"/website", map[string]string{"mode": "custom"})
	want(t, "switch to custom", r.Status, r.Body, 200, `"mode":"custom"`)
	r = testkit.Call(t, k.Browser(), "GET", host, nil)
	want(t, "the organisers' own site", r.Status, r.Body, 200, "Our own night")
	r = testkit.Call(t, k.Browser(), "GET", hacktest.App+E+"/public", nil)
	want(t, "the public facts for it", r.Status, r.Body, 200, `"about":"Build lamps for the village."`)
	r = k.Call(t, f.Organiser, "PATCH", E+"/website", map[string]string{"mode": "builtin"})
	want(t, "back to built-in", r.Status, r.Body, 200, `"mode":"builtin"`)
	r = testkit.Call(t, k.Browser(), "GET", host, nil)
	want(t, "the built-in page again", r.Status, r.Body, 200, "Build lamps for the village.")
}

// The same public address follows the organiser's admission settings.
func TestEventAdmission(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "makers", core.Open)
	host := "https://makers." + hacktest.Domain + "/"
	path := "/v1/hack/events/makers"
	check := func(instruction string, apply bool) {
		t.Helper()
		r := testkit.Call(t, k.Browser(), "GET", host, nil)
		if !strings.Contains(r.Body, instruction) || strings.Contains(r.Body, `href="`+hacktest.App+`/e/makers/apply"`) != apply {
			t.Errorf("expected %q, application link %v", instruction, apply)
		}
	}
	check("Join with your invitation", false)
	k.Call(t, f.Organiser, "PATCH", path+"/directory", map[string]bool{"listed": true})
	check("Apply to join", true)
	k.Call(t, f.Organiser, "PUT", path+"/registration", map[string]bool{"applications_open": false})
	check("Sign-up closed", false)
}
