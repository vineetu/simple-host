package tools_test

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"simplehost/products/hack/core/hacktest"
)

// Compare the portal kit to the tools an ordinary account can see.
func TestHackSubmissionToolsMatchChatGPTListing(t *testing.T) {
	k := hacktest.Start(t)
	rows := mcp(t, k, k.Person(t, "reviewer"), "tools/list", nil)["tools"].([]any)
	if len(rows) != 111 {
		t.Fatalf("Scan Tools returned %d tools, want 111", len(rows))
	}
	if path := os.Getenv("EXPORT_HACK_TOOLS"); path != "" {
		data, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var kit struct {
		Tools map[string]struct {
			Annotations    map[string]any
			Justifications map[string]string
		}
	}
	b, err := os.ReadFile("../../../../plugins/openai-hack/chatgpt-app-submission.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &kit); err != nil {
		t.Fatal(err)
	}
	for _, item := range rows {
		row := item.(map[string]any)
		meta, _ := row["_meta"].(map[string]any)
		ui, _ := meta["ui"].(map[string]any)
		visibility, _ := ui["visibility"].([]any)
		if len(visibility) > 0 && !slices.Contains(visibility, any("model")) {
			continue
		}
		name := row["name"].(string)
		if name == "find_tools" || name == "run_tool" {
			t.Errorf("%s: the listing must expose each operation directly", name)
		}
		want := row["annotations"].(map[string]any)
		delete(want, "title")
		entry := kit.Tools[name]
		if !maps.Equal(entry.Annotations, want) {
			t.Errorf("%s: kit %v, server %v", name, entry.Annotations, want)
		}
		for _, key := range []string{"read_only", "open_world", "destructive", "idempotent"} {
			if entry.Justifications[key+"_justification"] == "" {
				t.Errorf("%s: missing %s justification", name, key)
			}
		}
		delete(kit.Tools, name)
	}
	for n := range kit.Tools {
		t.Errorf("kit lists extra tool %s", n)
	}
}
