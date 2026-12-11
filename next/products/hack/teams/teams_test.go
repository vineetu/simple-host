package teams_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.600s, want %d with %q", what, status, body, wantStatus, has)
	}
}

const E = "/v1/hack/events/night"

// in makes each person a participant who is in the event.
func in(t *testing.T, k *hacktest.Kit, f hacktest.Fixture, people ...hacktest.Person) {
	k.Tx(t, func(tx *sql.Tx) error {
		for _, p := range people {
			if err := core.AddMember(context.Background(), tx, f.Event, p.ID, core.Participant, core.StatusIn); err != nil {
				return err
			}
		}
		return nil
	})
}

// Card 4: a solo person asks, the team accepts, and the person is on the
// team with their other requests gone. Fill teams places only people
// marked looking.
func TestAskAcceptAndFill(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Building)
	sol, oli, lou, nat := k.Person(t, "sol"), k.Person(t, "oli"), k.Person(t, "lou"), k.Person(t, "nat")
	in(t, k, f, sol, oli, lou, nat)
	r := k.Call(t, oli, "POST", E+"/teams", map[string]string{"name": "Other"})
	want(t, "oli starts a team", r.Status, r.Body, 200, `"slug":"other"`)

	r = k.Call(t, sol, "PUT", E+"/me/looking", map[string]any{"looking": true, "intro": "I draw"})
	want(t, "sol looks", r.Status, r.Body, 200, `"looking":true`)
	r = k.Call(t, sol, "POST", E+"/teams/other/requests", nil)
	want(t, "sol asks Other", r.Status, r.Body, 200, `"joined":false`)
	r = k.Call(t, sol, "POST", E+"/teams/team-ann/requests", nil)
	want(t, "sol asks Team Ann", r.Status, r.Body, 200, `"joined":false`)
	var ask struct{ Request struct{ ID string } }
	json.Unmarshal([]byte(r.Body), &ask)
	r = k.Call(t, f.Participant, "GET", E, nil)
	want(t, "request on Overview", r.Status, r.Body, 200, `"kind":"join_request"`)
	r = k.Call(t, f.Participant, "POST", E+"/requests/"+ask.Request.ID+"/accept", nil)
	want(t, "Ann accepts", r.Status, r.Body, 200, `"joined":true`)

	r = k.Call(t, sol, "GET", E+"/teams", nil)
	want(t, "sol's team", r.Status, r.Body, 200, `"email":"night-ann@example.com"`)
	if !strings.Contains(r.Body, `"requests":[]`) || !strings.Contains(r.Body, `"me_looking":false`) {
		t.Fatalf("sol's other request or looking mark is left: %s", r.Body)
	}
	r = k.Call(t, oli, "GET", E+"/teams", nil)
	want(t, "Other's requests", r.Status, r.Body, 200, `"requests":[]`)

	for _, teammate := range []hacktest.Person{f.Participant, oli} {
		r = k.Call(t, teammate, "GET", E, nil)
		want(t, "both teams' requests settled", r.Status, r.Body, 200, `"needs_you":[]`)
	}
	r = k.Call(t, lou, "PUT", E+"/me/looking", map[string]any{"looking": true})
	want(t, "lou looks", r.Status, r.Body, 200, `"looking":true`)
	r = k.Call(t, f.Organiser, "POST", E+"/teams/fill", map[string]any{"apply": true, "size": 2})
	want(t, "fill", r.Status, r.Body, 200, `"applied":true`)
	ctx := context.Background()
	if tm, err := core.TeamOf(ctx, k.App.DB, f.Event.ID, lou.ID); err != nil || tm.Slug != "other" {
		t.Fatalf("lou is on %q (%v), want other", tm.Slug, err)
	}
	if _, err := core.TeamOf(ctx, k.App.DB, f.Event.ID, nat.ID); !errors.Is(err, core.ErrTeamNotFound) {
		t.Fatalf("nat, not looking, was placed (%v)", err)
	}
	r = k.Call(t, f.Organiser, "DELETE", E+"/teams/team-ann/members/"+sol.ID, nil)
	want(t, "sol removed", r.Status, r.Body, 200, `"removed":true`)
	r = k.Call(t, sol, "GET", E, nil)
	want(t, "no acceptance notice after removal", r.Status, r.Body, 200, `"needs_you":[]`)
}

// Card 5: a person joins by the team link and can publish to the team site
// at once. A team emptied before the deadline is gone with its site.
func TestJoinByLinkAndEmptyTeamGoes(t *testing.T) {
	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Building)
	ben := k.Person(t, "ben")
	in(t, k, f, ben)
	link := "/v1/hack/team-links/" + f.Team.LinkCode
	r := k.Call(t, ben, "GET", link, nil)
	want(t, "link-only event", r.Status, r.Body, 200, `"applications_open":false`)
	r = k.Call(t, f.Organiser, "PATCH", E+"/directory", map[string]bool{"listed": true})
	want(t, "list the event", r.Status, r.Body, 200, `"listed":true`)
	outsider := k.Person(t, "outside")
	r = k.Call(t, outsider, "GET", link, nil)
	want(t, "apply first", r.Status, r.Body, 200, `"you":{"status":"not_in_event"}`)
	r = k.Call(t, outsider, "POST", E+"/teams/join", map[string]string{"code": f.Team.LinkCode})
	want(t, "team link alone cannot join the event", r.Status, r.Body, 404, "event_not_found")
	r = k.Call(t, ben, "GET", link, nil)
	want(t, "listed event takes applications", r.Status, r.Body, 200, `"applications_open":true`)
	want(t, "preview", r.Status, r.Body, 200, `"me":"no_team"`)
	r = k.Call(t, ben, "POST", E+"/teams/join", map[string]string{"code": f.Team.LinkCode})
	want(t, "ben joins", r.Status, r.Body, 200, `"slug":"team-ann"`)
	site := "/v1/sites/team-ann?owner=night"
	r = k.Call(t, ben, "PUT", site, map[string]any{"files": map[string]string{"index.html": "<h1>hi</h1>"}})
	want(t, "ben publishes", r.Status, r.Body, 200, "team-ann--night.simple-hack.app")

	r = k.Call(t, ben, "POST", E+"/teams/leave", nil)
	want(t, "ben leaves", r.Status, r.Body, 200, `"team_deleted":false`)
	r = k.Call(t, f.Participant, "POST", E+"/teams/leave", nil)
	want(t, "ann leaves last", r.Status, r.Body, 200, `"team_deleted":true`)
	ctx := context.Background()
	if _, err := core.TeamBySlug(ctx, k.App.DB, f.Event.ID, "team-ann"); !errors.Is(err, core.ErrTeamNotFound) {
		t.Fatalf("the emptied team is still there (%v)", err)
	}
	if n, err := k.App.Sites.Count(ctx, f.Team.ID); err != nil || n != 0 {
		t.Fatalf("the team's site is still there: %d (%v)", n, err)
	}
}
