package mcp_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"simplehost/core/testkit"
)

// These hashes are the unmodified HTTP response bodies from commit 3aacd1d5f.
func TestHostListingAtSubmissionReview(t *testing.T) {
	k := testkit.Start(t, hostMCP)
	person := k.Person(t, "reviewer")
	for _, tc := range []struct {
		operator bool
		digest   string
	}{{false, "e9fbf1a69b5906b20264ce9f3b4f031b5a85eddba5d734bc18b50f0b7969d811"}, {true, "894777dc0034743c053ae5667ef6174f99ad0fddbed32d338200bb2f4b13216e"}} {
		k.Exec(t, "UPDATE people SET operator=$1 WHERE id=$2", tc.operator, person.ID)
		res := testkit.Call(t, k.Browser(), "POST", "https://simple-host.app/mcp", map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "tools/list",
		}, "X-API-Key", person.Key)
		if res.Status != 200 {
			t.Fatalf("tools/list returned %d", res.Status)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(res.Body))); got != tc.digest {
			t.Errorf("operator=%t: tools/list SHA256 %s", tc.operator, got)
		}
	}
}
