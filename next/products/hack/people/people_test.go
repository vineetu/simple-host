package people_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.500s, want %d with %q", what, status, body, wantStatus, has)
	}
}

func field(t *testing.T, body, name string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	s, _ := m[name].(string)
	return s
}

// Card 3: with approval on, a new person waits and the organiser's approval
// lets them in. A join link cannot be used without accepting the code of
// conduct.
func TestApprovalAndConduct(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Open)
	E := "/v1/hack/events/night"
	r := k.Call(t, f.Organiser, "PUT", E+"/registration", map[string]any{"approval_required": true,
		"questions": []map[string]any{{"id": "idea", "prompt": "What will you build?", "required": true}}})
	want(t, "approval on", r.Status, r.Body, 200, `"approval_required":true`)
	code := field(t, r.Body, "join_code")

	ben := k.Person(t, "ben")
	r = k.Call(t, ben, "GET", "/v1/hack/join/"+code, nil)
	want(t, "preview", r.Status, r.Body, 200, `"waits":true`)
	r = k.Call(t, ben, "POST", "/v1/hack/join/"+code, map[string]any{"answers": map[string]string{"idea": "A map"}})
	want(t, "no code of conduct", r.Status, r.Body, 400, "accept_code_of_conduct")
	r = k.Call(t, ben, "POST", "/v1/hack/join/"+code, map[string]any{"accept_coc": true, "answers": map[string]string{"idea": "A map"}})
	want(t, "sign up", r.Status, r.Body, 200, `"status":"waiting"`)
	r = k.Call(t, ben, "GET", E+"/teams", nil)
	want(t, "waiting person sees no teams", r.Status, r.Body, 403, "application_waiting")

	r = k.Call(t, f.Organiser, "GET", E+"/applications", nil)
	want(t, "waiting list", r.Status, r.Body, 200, "A map")
	r = k.Call(t, f.Organiser, "POST", E+"/applications/"+ben.ID+"/decision", map[string]string{"decision": "approved"})
	want(t, "approve", r.Status, r.Body, 200, `"status":"in"`)
	r = k.Call(t, ben, "GET", E+"/teams", nil)
	want(t, "ben is in", r.Status, r.Body, 200, `"teams"`)
	for _, open := range []bool{true, false} {
		r = k.Call(t, f.Organiser, "PUT", E+"/registration", map[string]bool{"applications_open": open})
		want(t, "change sign-up", r.Status, r.Body, 200, "applications_open")
		r = k.Call(t, ben, "GET", E+"/leave", nil)
		if r.Status != 200 || (field(t, r.Body, "rejoin") == "join") != open {
			t.Fatalf("leave preview with applications open=%v: %s", open, r.Body)
		}
	}
}

// PLAN 2A: an unlisted event refuses public sign-up; once listed, an
// application waits even with approval off, and the event is in Find a
// hackathon.
func TestApplyOnlyListedAndAlwaysWaits(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "open-day", core.Open)
	E := "/v1/hack/events/open-day"
	cat := k.Person(t, "cat")
	body := map[string]any{"accept_coc": true}
	r := k.Call(t, cat, "POST", E+"/apply", body)
	want(t, "unlisted", r.Status, r.Body, 403, "not_listed")

	r = k.Call(t, f.Organiser, "PATCH", E+"/directory", map[string]bool{"listed": true})
	want(t, "list", r.Status, r.Body, 200, `"listed":true`)
	r = k.Call(t, cat, "GET", "/v1/hack/directory", nil)
	want(t, "directory", r.Status, r.Body, 200, `"slug":"open-day"`)
	r = k.Call(t, cat, "POST", E+"/apply", body)
	want(t, "apply waits with approval off", r.Status, r.Body, 200, `"status":"waiting"`)
}

// PLAN 2A: a co-organiser is invited by email and accepts; they then run
// the event. There is no revoke.
func TestCoOrganiserInvite(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "duo", core.Draft)
	dee := k.Person(t, "dee")
	r := k.Call(t, f.Organiser, "POST", "/v1/hack/events/duo/organisers", map[string]string{"email": dee.Email})
	want(t, "invite", r.Status, r.Body, 200, `"invited"`)
	id := field(t, r.Body, "id")
	m := k.Mail.To(dee.Email)
	if len(m) == 0 || !strings.Contains(m[len(m)-1].Subject, "Simple Hack") || strings.Contains(m[len(m)-1].Text, "Simple Host") {
		t.Fatalf("invitation mail: %+v", m)
	}
	r = k.Call(t, f.Judge, "POST", "/v1/hack/invites/"+id+"/accept", nil)
	want(t, "another email", r.Status, r.Body, 404, "invitation_not_found")
	r = k.Call(t, dee, "POST", "/v1/hack/invites/"+id+"/accept", nil)
	want(t, "accept", r.Status, r.Body, 200, `"role":"organiser"`)
	r = k.Call(t, dee, "GET", "/v1/hack/events/duo/registration", nil)
	want(t, "dee organises", r.Status, r.Body, 200, "join_url")
	if org, err := core.IsOrganiser(context.Background(), k.App.DB, f.Event.ID, dee.ID); err != nil || !org {
		t.Fatalf("dee is not an organiser: %v", err)
	}
}

// A removed co-organiser cannot come back through an open invitation
// (security M2): removing one cancels the invitations to them and those
// they sent.
func TestRemovedOrganiserInvitationsEnd(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "trio", core.Draft)
	dee, spare := k.Person(t, "dee"), k.Person(t, "spare")
	invite := func(by hacktest.Person, email string) string {
		r := k.Call(t, by, "POST", "/v1/hack/events/trio/organisers", map[string]string{"email": email})
		want(t, "invite "+email, r.Status, r.Body, 200, `"invited"`)
		return field(t, r.Body, "id")
	}
	first, again := invite(f.Organiser, dee.Email), invite(f.Organiser, dee.Email)
	r := k.Call(t, dee, "POST", "/v1/hack/invites/"+first+"/accept", nil)
	want(t, "accept", r.Status, r.Body, 200, `"role":"organiser"`)
	toSpare := invite(dee, spare.Email)
	r = k.Call(t, f.Organiser, "DELETE", "/v1/hack/events/trio/organisers/"+dee.ID, nil)
	want(t, "remove dee", r.Status, r.Body, 200, `"removed":true`)
	for who, id := range map[string]string{"dee's second invitation": again, "the one dee sent": toSpare} {
		p := dee
		if id == toSpare {
			p = spare
		}
		r = k.Call(t, p, "POST", "/v1/hack/invites/"+id+"/accept", nil)
		want(t, who, r.Status, r.Body, 404, "invitation_not_found")
	}
}

// An event's title is one line of at most 120 characters, and organiser
// invitations are rate limited (security M3).
func TestTitleLineAndInviteLimit(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "spam", core.Draft)
	for _, title := range []string{"Buy now\nhttps://example.com", strings.Repeat("x", 121), "Tab\tthere"} {
		r := k.Call(t, f.Organiser, "PATCH", "/v1/hack/events/spam", map[string]string{"title": title})
		want(t, "title "+title[:5], r.Status, r.Body, 400, "bad_title")
	}
	for i := 0; i < 20; i++ {
		r := k.Call(t, f.Organiser, "POST", "/v1/hack/events/spam/organisers", map[string]string{"email": "p" + string(rune('a'+i)) + "@example.com"})
		want(t, "invitation", r.Status, r.Body, 200, `"invited"`)
	}
	r := k.Call(t, f.Organiser, "POST", "/v1/hack/events/spam/organisers", map[string]string{"email": "one-more@example.com"})
	want(t, "the 21st invitation in an hour", r.Status, r.Body, 429, "limit_hack_organiser_invites")
}

func TestOrganiserDisplayNames(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Open)
	registration := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night/registration", nil)
	check := func(want string) {
		t.Helper()
		for _, kind := range []string{"join", "judge"} {
			r := k.Call(t, f.Participant, "GET", "/v1/hack/"+kind+"/"+field(t, registration.Body, kind+"_code"), nil)
			if r.Status != 200 || field(t, r.Body, "organiser_name") != want {
				t.Errorf("%s preview: %s", kind, r.Body)
			}
		}
		page := k.Call(t, f.Participant, "GET", "/e/night", nil)
		if page.Status != 200 || strings.Contains(page.Body, "Organised by ") != (want != "") ||
			(want != "" && !strings.Contains(page.Body, "Organised by "+want+"</p>")) {
			t.Errorf("public byline, want %q", want)
		}
		home := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night", nil)
		if home.Status != 200 || strings.Contains(home.Body, `"id":"o.name"`) != (want == "") {
			t.Errorf("name prompt with organiser names %q: %s", want, home.Body)
		}
	}
	check("")
	name := func(p hacktest.Person, display string) {
		r := k.Call(t, p, "PATCH", "/v1/owners/me", map[string]string{"display_name": display})
		want(t, "set name", r.Status, r.Body, 200, display)
	}

	for _, guest := range []struct{ login, display string }{{"budi", "Budi"}, {"unnamed", ""}, {"jo", "Jo"}} {
		person := k.Person(t, guest.login)
		k.Tx(t, func(tx *sql.Tx) error { return core.AddOrganiser(context.Background(), k.App, tx, f.Event, person.ID) })
		if guest.display != "" {
			name(person, guest.display)
		}
	}
	check("Budi and Jo")
	name(f.Organiser, "Ayu")
	check("Ayu, Budi and Jo")
}
