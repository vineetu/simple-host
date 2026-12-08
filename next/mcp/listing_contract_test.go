package mcp_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"simplehost/core/testkit"
)

// Pin ChatGPT's complete tools/list response for ordinary and operator accounts.
func TestHostListing(t *testing.T) {
	k := testkit.Start(t, hostMCP)
	person := k.Person(t, "reviewer")
	bearer := appBearer(t, k, person.ID, chatGPTCallback)
	for _, tc := range []struct {
		operator bool
		digest   string
	}{{false, "c5564a778c95cdabcf11a3fe7e095880fa76295283a4578e2387155021b65836"}, {true, "22bc85d4731deea57193f81b06dc309af2e454b44bdb47c3adb52461a8da226c"}} {
		k.Exec(t, "UPDATE people SET operator=$1 WHERE id=$2", tc.operator, person.ID)
		res := testkit.Call(t, k.Browser(), "POST", "https://simple-host.app/mcp", map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "tools/list",
		}, "Authorization", bearer)
		if res.Status != 200 {
			t.Fatalf("tools/list returned %d", res.Status)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(res.Body))); got != tc.digest {
			t.Errorf("operator=%t: tools/list SHA256 %s", tc.operator, got)
		}
	}
}
