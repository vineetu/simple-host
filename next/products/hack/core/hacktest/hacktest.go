// Package hacktest starts the Simple Hack program for a test, on the
// throwaway Postgres of core/testkit with its fakes (mail, DNS, Google),
// composed exactly as cmd/simple-hack composes it (hack.Compose), and makes
// the people and events a test needs in one call. People sign in as a
// person does on simple-hack.app: an emailed code, then the platform's
// browser session (no key in the browser).
//
//	k := hacktest.Start(t)
//	f := k.Event(t, "night", core.Building) // an organiser, a participant on a team, a judge
//	r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night", nil)
package hacktest

import (
	"context"
	"database/sql"
	"net/http"
	"regexp"
	"testing"

	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/products/hack"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// Domain is the program's domain in tests, and App its address.
const (
	Domain = hack.Domain
	App    = "https://" + Domain
)

// Kit is a started Simple Hack program and its fakes.
type Kit struct{ *testkit.Kit }

// Start runs Simple Hack on a fresh database with Hack's default settings.
// change, when given, adjusts the platform config first.
func Start(t *testing.T, change ...func(*app.Config)) *Kit {
	t.Helper()
	core.Configure(core.Defaults())
	k := testkit.StartProduct(t, func(c *app.Config) {
		c.Brand, c.AppDomain, c.SiteDomain, c.MailFrom = hack.Brand(Domain), Domain, "", "Simple Hack <hello@"+Domain+">"
		for _, f := range change {
			f(c)
		}
	}, hack.Schema, hack.Compose)
	return &Kit{k}
}

// Person is someone signed in on simple-hack.app in their own Browser (the
// platform's session cookie), with a key for the AI connection.
type Person struct {
	testkit.Who
	Browser *http.Client
}

var codeIn = regexp.MustCompile(`\b(\d{6})\b`)

// Person signs name@example.com in with an emailed code, as the sign-in
// screen does, and makes them a key.
func (k *Kit) Person(t *testing.T, name string) Person {
	t.Helper()
	b, email := k.Browser(), name+"@example.com"
	if r := testkit.Call(t, b, "POST", App+"/v1/auth/code", map[string]string{"email": email}); r.Status != 200 {
		t.Fatalf("sign-in code for %s: %d %s", email, r.Status, r.Body)
	}
	mails := k.Mail.To(email)
	code := codeIn.FindStringSubmatch(mails[len(mails)-1].Text)
	if code == nil {
		t.Fatalf("no code in %q", mails[len(mails)-1].Text)
	}
	if r := testkit.Call(t, b, "POST", App+"/v1/auth/verify", map[string]string{"email": email, "code": code[1]}); r.Status != 200 {
		t.Fatalf("verify %s: %d %s", email, r.Status, r.Body)
	}
	ctx := context.Background()
	p, err := k.App.People.Ensure(ctx, email)
	var key string
	if err == nil {
		_, key, err = k.App.People.NewKey(ctx, p.ID, "test")
	}
	if err != nil {
		t.Fatal(err)
	}
	return Person{Who: testkit.Who{ID: p.ID, Email: p.Email, Key: key}, Browser: b}
}

// Call is a request to path on simple-hack.app as p, with their browser
// session (and the X-SH-CSRF header the web app sends on writes).
func (k *Kit) Call(t *testing.T, p Person, method, path string, body any, header ...string) testkit.Res {
	t.Helper()
	if method != "GET" && method != "HEAD" {
		header = append(header, "X-SH-CSRF", "1")
	}
	if body != nil {
		header = append(header, "Content-Type", "application/json")
	}
	return testkit.Call(t, p.Browser, method, App+path, body, header...)
}

// Fixture is an event at a stage with one person in each role: Organiser
// (its creator), Participant (in, and on Team from Sign-up open on) and
// Judge.
type Fixture struct {
	Event                         core.Event
	Organiser, Participant, Judge Person
	Team                          core.Team
}

// Event makes the event slug and moves it through the stages up to stage,
// with its organiser, a participant on a team and a judge, through core's
// own functions.
func (k *Kit) Event(t *testing.T, slug, stage string) Fixture {
	t.Helper()
	ctx := context.Background()
	f := Fixture{Organiser: k.Person(t, slug+"-org"), Participant: k.Person(t, slug+"-ann"), Judge: k.Person(t, slug+"-jo")}
	k.Tx(t, func(tx *sql.Tx) error {
		var err error
		f.Event, err = core.CreateEvent(ctx, k.App, tx, core.NewEvent{Slug: slug, Name: "Event " + slug, CreatorID: f.Organiser.ID})
		if err == nil {
			err = core.AddMember(ctx, tx, f.Event, f.Participant.ID, core.Participant, core.StatusIn)
		}
		if err == nil {
			err = core.AddMember(ctx, tx, f.Event, f.Judge.ID, core.Judge, core.StatusIn)
		}
		return err
	})
	for hackevents.StageIndex(f.Event.Stage) < hackevents.StageIndex(stage) {
		next := core.Stages[hackevents.StageIndex(f.Event.Stage)+1]
		k.Tx(t, func(tx *sql.Tx) error {
			var err error
			f.Event, err = core.MoveStage(ctx, k.App, tx, f.Event.ID, next)
			if err == nil && next == core.Open {
				f.Team, err = core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: "Team Ann", CreatorID: f.Participant.ID})
			}
			return err
		})
	}
	return f
}

// Tx runs fn in one transaction, failing the test on an error.
func (k *Kit) Tx(t *testing.T, fn func(*sql.Tx) error) {
	t.Helper()
	tx, err := k.App.DB.Begin()
	if err == nil {
		err = fn(tx)
	}
	if err == nil {
		err = tx.Commit()
	} else {
		tx.Rollback()
	}
	if err != nil {
		t.Fatal(err)
	}
}
