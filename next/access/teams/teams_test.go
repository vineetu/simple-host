package teams_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	access "simplehost/access/core"
	"simplehost/access/teams"
	"simplehost/core/testkit"
	"simplehost/sites/publish"
)

func call(t *testing.T, k *testkit.Kit, who testkit.Who, method, path string, body any) testkit.Res {
	t.Helper()
	return testkit.Call(t, k.Browser(), method, "https://simple-host.app"+path, body, "X-API-Key", who.Key, "Content-Type", "application/json")
}

// page is a one-page site, as the publish route takes it.
var page = map[string]any{"files": map[string]string{"index.html": "by member"}}

// newTeam makes the team crew for ana and invites email.
func newTeam(t *testing.T, k *testkit.Kit, ana testkit.Who, email string) (teamID, inviteID string) {
	t.Helper()
	r := call(t, k, ana, "POST", "/v1/teams", map[string]string{"handle": "crew", "display_name": "The crew"})
	var team struct{ ID string }
	if json.Unmarshal([]byte(r.Body), &team); r.Status != 201 {
		t.Fatalf("create team: %d %s", r.Status, r.Body)
	}
	r = call(t, k, ana, "POST", "/v1/teams/crew/invites", map[string]string{"email": email})
	var inv struct{ ID string }
	if json.Unmarshal([]byte(r.Body), &inv); r.Status != 201 || len(k.Mail.To(email)) != 1 {
		t.Fatalf("invite: %d %s", r.Status, r.Body)
	}
	return team.ID, inv.ID
}

// SPEC test 7 (F5): an invitation makes nobody a member until accepted. Then
// the member publishes to a team site.
func TestInviteThenMemberPublishes(t *testing.T) {
	k := testkit.Start(t, teams.Mount, publish.Mount)
	ana, ben := k.Person(t, "ana"), k.Person(t, "ben")
	teamID, invite := newTeam(t, k, ana, ben.Email)
	k.Publish(t, testkit.Who{ID: teamID}, "home", map[string]string{"index.html": "first"})

	if r := call(t, k, ben, "PUT", "/v1/sites/home?owner=crew", page); r.Status != 403 {
		t.Fatalf("invited, not accepted, publishes: %d %s", r.Status, r.Body)
	}
	if r := call(t, k, ben, "POST", "/v1/invites/"+invite+"/accept", nil); r.Status != 200 {
		t.Fatalf("accept: %d %s", r.Status, r.Body)
	}
	if r := call(t, k, ben, "PUT", "/v1/sites/home?owner=crew", page); r.Status != 200 {
		t.Fatalf("member publishes: %d %s", r.Status, r.Body)
	}
	s, err := k.App.Sites.Get(context.Background(), teamID, "home")
	if err != nil || s.LiveVersion != 2 {
		t.Fatalf("team site after member publish: %+v %v", s, err)
	}
}

// SPEC test 8 (F5): an invitation cannot be accepted by a different email.
func TestInviteOnlyForItsEmail(t *testing.T) {
	k := testkit.Start(t, teams.Mount, publish.Mount)
	ana, ben, cat := k.Person(t, "ana"), k.Person(t, "ben"), k.Person(t, "cat")
	teamID, invite := newTeam(t, k, ana, ben.Email)
	k.Publish(t, testkit.Who{ID: teamID}, "home", map[string]string{"index.html": "first"})

	if r := call(t, k, cat, "POST", "/v1/invites/"+invite+"/accept", nil); r.Status != 403 {
		t.Fatalf("another email accepts: %d %s", r.Status, r.Body)
	}
	if r := call(t, k, cat, "PUT", "/v1/sites/home?owner=crew", page); r.Status != 403 {
		t.Fatalf("non-member publishes: %d %s", r.Status, r.Body)
	}
	if r := call(t, k, ben, "POST", "/v1/invites/"+invite+"/accept", nil); r.Status != 200 {
		t.Fatalf("the invited email accepts: %d %s", r.Status, r.Body)
	}
}

// An invitation names a team: a person's id is refused by Invite, and an
// invitation row pointing at a person adds nobody on Accept.
func TestInviteOnlyToATeam(t *testing.T) {
	k := testkit.Start(t, teams.Mount)
	ana, ben := k.Person(t, "ana"), k.Person(t, "ben")
	ctx := context.Background()
	if _, err := teams.Invite(ctx, k.App, ana.ID, "ana", ana.ID, ana.Email, ben.Email, "https://simple-host.app/dashboard"); !errors.Is(err, access.ErrNotTeam) {
		t.Fatalf("invite to a person: %v", err)
	}
	k.Exec(t, `INSERT INTO team_invites (team_id, email, invited_by) VALUES ($1, $2, $1)`, ana.ID, ben.Email)
	open, _ := teams.Pending(ctx, k.App.DB, ben.Email)
	if len(open) != 1 {
		t.Fatalf("pending %v", open)
	}
	if _, err := teams.Accept(ctx, k.App.DB, open[0].ID, ben.ID, ben.Email); !errors.Is(err, access.ErrNotTeam) {
		t.Fatalf("accept into a person: %v", err)
	}
}
