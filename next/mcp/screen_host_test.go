package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	"simplehost/app"
)

// All screens must admit a host-selected sandbox and retain the ChatGPT app origin.
// Set MCP_SCREEN_BROWSER=1 to exercise the returned HTML in a sandboxed Chromium frame.
func TestScreenHost(t *testing.T) {
	const origin = "https://screens.example"
	h := server{a: &app.App{Config: app.Config{AppDomain: "screens.example", Brand: app.HostBrand}}, t: HostTable, brand: app.HostBrand}
	list, _ := h.answer(nil, rpc{Method: "resources/list"})
	for _, item := range list.(map[string]any)["resources"].([]map[string]any) {
		uri := item["uri"].(string)
		t.Run(uri, func(t *testing.T) {
			params, _ := json.Marshal(map[string]string{"uri": uri})
			read, err := h.answer(nil, rpc{Method: "resources/read", Params: params})
			if err != nil {
				t.Fatal(err)
			}
			resource := read.(map[string]any)["contents"].([]any)[0].(map[string]any)
			for _, entry := range []map[string]any{item, resource} {
				meta := entry["_meta"].(map[string]any)
				if domain, ok := meta["ui"].(map[string]any)["domain"]; ok {
					t.Errorf("screen requested dedicated sandbox domain %q", domain)
				}
				if meta["openai/widgetDomain"] != origin || entry["mimeType"] != "text/html;profile=mcp-app" {
					t.Fatal("missing ChatGPT app origin or MCP Apps HTML type")
				}
			}
			if os.Getenv("MCP_SCREEN_BROWSER") == "1" {
				b, err := json.Marshal(resource)
				if err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command("node", "testdata/screen-host.cjs")
				cmd.Stdin = bytes.NewReader(b)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("screen host: %v\n%s", err, out)
				}
				t.Logf("%s", out)
			}
		})
	}
}
