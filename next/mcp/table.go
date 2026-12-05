package mcp

import (
	"net/http"

	"simplehost/app"
	"simplehost/compat"
)

// Table is what one program's AI connection offers: its tool rows, its
// in-chat screens and the instructions an app reads at the start. Old and
// OldArgs, when set, answer names and argument shapes the table does not
// have (Simple Host: next/compat's old tool names, until it goes).
type Table struct {
	Rows         []Tool
	Screens      []Screen
	Instructions string
	MetricsOnly  bool // monitor tool outcomes without task content or an account identifier
	Old          func(a *app.App, r *http.Request, name string, args map[string]any, listed string, run func(string, map[string]any) (map[string]any, bool)) (map[string]any, bool)
	OldArgs      func(name string, args map[string]any) bool
}

// HostTable is Simple Host's connection: its tools, its four screens and
// its instructions, with the old tool names through next/compat.
var HostTable = Table{Rows: HostTools, Screens: HostScreens, Instructions: instructions, Old: compat.Tool, OldArgs: compat.OldArgs}

// MountedRows are the tools whose in-chat screen is available in this composition,
// along with the tools that need no screen.
func (t Table) MountedRows() []Tool {
	available := map[string]bool{}
	for _, s := range t.Screens {
		available[s.Name] = true
	}
	var rows []Tool
	for _, row := range t.Rows {
		if available[row.Screen] || row.Screen == "" && !row.AppOnly {
			rows = append(rows, row)
		}
	}
	return rows
}

// Pick is the rows of a table named, in the order named: a product listing
// some of Simple Host's tools.
func Pick(rows []Tool, names ...string) []Tool {
	out := []Tool{}
	for _, n := range names {
		for _, r := range rows {
			if r.Name == n {
				out = append(out, r)
			}
		}
	}
	return out
}
