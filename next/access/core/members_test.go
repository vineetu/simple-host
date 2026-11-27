package access_test

import (
	"context"
	"errors"
	"testing"

	access "simplehost/access/core"
	"simplehost/core/testkit"
)

// Team membership for products: only a team takes members, and its last
// member stays until the product removes the team, or empties it on purpose
// and adds someone later.
func TestMembers(t *testing.T) {
	k := testkit.Start(t)
	ctx, q := context.Background(), k.App.DB
	ann, bob := k.Person(t, "ann"), k.Person(t, "bob")
	if err := access.AddMember(ctx, q, ann.ID, bob.ID); !errors.Is(err, access.ErrNotTeam) {
		t.Fatalf("a person took a member: %v", err)
	}
	team, err := access.NewTeam(ctx, q, "Crumbs")
	for _, p := range []string{ann.ID, bob.ID, bob.ID} {
		if err == nil {
			err = access.AddMember(ctx, q, team, p)
		}
	}
	if err == nil {
		err = access.RemoveMember(ctx, q, team, bob.ID)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := access.RemoveMember(ctx, q, team, ann.ID); !errors.Is(err, access.ErrLastMember) {
		t.Fatalf("the last member left: %v", err)
	}
	if ms, _ := access.Members(ctx, q, team); len(ms) != 1 || ms[0] != ann.ID {
		t.Fatalf("members %v", ms)
	}
	if err := access.RemoveMemberAllowEmpty(ctx, q, team, ann.ID); err != nil {
		t.Fatal(err)
	}
	if ms, _ := access.Members(ctx, q, team); len(ms) != 0 {
		t.Fatalf("members after the last left %v", ms)
	}
	if err := access.AddMember(ctx, q, team, bob.ID); err != nil {
		t.Fatalf("an emptied team took no member: %v", err)
	}
}
