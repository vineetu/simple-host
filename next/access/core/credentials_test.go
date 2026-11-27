package access_test

import (
	"net/http/httptest"
	"testing"

	"simplehost/core/testkit"
)

// A long-open request (the MCP event stream) re-checks its key: once the
// key is revoked it no longer counts.
func TestStillValid(t *testing.T) {
	k := testkit.Start(t)
	ann := k.Person(t, "ann")
	r := httptest.NewRequest("GET", "https://simple-host.app/mcp", nil)
	r.Header.Set("X-API-Key", ann.Key)
	if ok, err := k.App.People.StillValid(r, ann.ID); err != nil || !ok {
		t.Fatalf("a live key: %v %v", ok, err)
	}
	k.Exec(t, `DELETE FROM keys WHERE person_id = $1`, ann.ID)
	if ok, err := k.App.People.StillValid(r, ann.ID); err != nil || ok {
		t.Fatalf("a revoked key: %v %v", ok, err)
	}
}
