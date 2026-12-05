package tools

import (
	"testing"

	"simplehost/mcp"
)

// A Simple Hack tool answers only what its output schema declares: sending a
// team message must not hand an AI app the new message's internal id.
func TestToolsAnswerOnlyDeclaredFields(t *testing.T) {
	var row mcp.Tool
	for _, r := range Table("").Rows {
		if r.Name == "hack_message_team" {
			row = r
		}
	}
	if row.View == nil {
		t.Fatal("hack_message_team has no projection")
	}
	got := row.View(nil, map[string]any{"sent": 1, "message": map[string]any{"id": "x"}, "messages": []any{map[string]any{"id": "y"}}})
	if len(got) != 1 || got["sent"] != 1 {
		t.Fatalf("answer carries undeclared fields: %v", got)
	}
	for _, r := range Table("").Rows {
		if r.Name == "hack_get_entry_screenshot" && r.View != nil {
			t.Fatal("a file answer must be left whole")
		}
	}
}
