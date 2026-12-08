package mcp_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	"github.com/lib/pq"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/testkit"
)

// appBearer connects one test client to the person through a normal access token and grant.
func appBearer(t *testing.T, k *testkit.Kit, personID string, redirects ...string) string {
	t.Helper()
	client, token := access.NewSecret("client"), access.NewSecret("token")
	k.Exec(t, "INSERT INTO oauth_clients (id, redirect_uris) VALUES ($1, $2)", client, pq.Array(redirects))
	k.Exec(t, `WITH grant_row AS (
		INSERT INTO oauth_grants (person_id, client_id) VALUES ($1, $2) RETURNING id, person_id
	) INSERT INTO oauth_tokens (hash, kind, grant_id, person_id, expires_at)
	SELECT $3, 'access', id, person_id, now() + interval '1 hour' FROM grant_row`, personID, client, access.Hash(token))
	return "Bearer " + token
}

const chatGPTCallback = "https://chatgpt.com/connector_platform_oauth_redirect"

// Set MCP_SCREEN_BROWSER=1 to load each Claude resource in a sandboxed Chromium frame.
func TestScreenHost(t *testing.T) {
	const origin = "https://screens.example"
	k := testkit.StartProduct(t, func(c *app.Config) { c.AppDomain = "screens.example" }, nil, hostMCP)
	p := k.Person(t, "reviewer")
	for _, tc := range []struct {
		name, header, credential string
		domain                   bool
	}{
		{"ChatGPT", "Authorization", appBearer(t, k, p.ID, chatGPTCallback), true},
		{"ChatGPT review", "Authorization", appBearer(t, k, p.ID, "https://platform.openai.com/apps-manage/oauth"), true},
		{"Claude", "Authorization", appBearer(t, k, p.ID, "https://claude.ai/api/mcp/auth_callback"), false},
		{"Unknown", "Authorization", appBearer(t, k, p.ID, "https://chatgpt.com.example/callback"), false},
		{"Mixed callbacks", "Authorization", appBearer(t, k, p.ID, chatGPTCallback, "https://other.example/callback"), false},
		{"API key", "X-API-Key", p.Key, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := func(method string, params any, key string) []map[string]any {
				t.Helper()
				res := testkit.Call(t, k.Browser(), "POST", origin+"/mcp", map[string]any{
					"jsonrpc": "2.0", "id": 1, "method": method, "params": params,
				}, tc.header, tc.credential)
				var out struct{ Result map[string][]map[string]any }
				if err := json.Unmarshal([]byte(res.Body), &out); err != nil || res.Status != 200 || len(out.Result[key]) == 0 {
					t.Fatalf("%s: status %d, missing %s or invalid response: %v", method, res.Status, key, err)
				}
				return out.Result[key]
			}
			for _, item := range call("resources/list", nil, "resources") {
				uri := item["uri"].(string)
				resource := call("resources/read", map[string]string{"uri": uri}, "contents")[0]
				for _, entry := range []map[string]any{item, resource} {
					meta := entry["_meta"].(map[string]any)
					domain, ok := meta["ui"].(map[string]any)["domain"]
					if ok != tc.domain || ok && domain != origin {
						t.Errorf("%s: ui.domain = %v, present = %t", uri, domain, ok)
					}
					if meta["openai/widgetDomain"] != origin || entry["mimeType"] != "text/html;profile=mcp-app" {
						t.Errorf("%s: missing ChatGPT alias or MCP Apps HTML type", uri)
					}
				}
				if tc.name == "Claude" && os.Getenv("MCP_SCREEN_BROWSER") == "1" {
					b, err := json.Marshal(resource)
					if err != nil {
						t.Fatal(err)
					}
					cmd := exec.Command("node", "testdata/screen-host.cjs")
					cmd.Stdin = bytes.NewReader(b)
					out, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("%s: %v\n%s", uri, err, out)
					}
					t.Logf("%s", out)
				}
			}
		})
	}
}
