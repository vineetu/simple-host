package mcp_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"simplehost/core/testkit"
)

// Pin the complete tools/list response for ordinary and operator accounts.
func TestHostListing(t *testing.T) {
	k := testkit.Start(t, hostMCP)
	person := k.Person(t, "reviewer")
	for _, tc := range []struct {
		operator bool
		digest   string
	}{{false, "f3db8d792dc621338a0717e82c1b81c9e68e7cb59cf84bacf8f230ea5c998a45"}, {true, "dc8ee8083f99199d0e15f021d1b89ffc030017759793bc36199557be69a739ab"}} {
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
