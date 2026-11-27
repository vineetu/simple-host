package mcp

import (
	"net/http"
	"sort"
	"strings"

	"simplehost/core/web"
)

// find_tools and run_tool: a table with unlisted rows lists only its short
// list, and the app finds and runs the others through these two.

// withDiscovery gives the table its find_tools and run_tool when any row is
// unlisted. A row of that name without a route keeps its own listing (name,
// texts, schemas, hints) and gets the behaviour; otherwise brand-worded rows
// are added.
func withDiscovery(t Table, brand string) Table {
	unlisted := false
	for _, r := range t.Rows {
		unlisted = unlisted || r.Unlisted
	}
	if !unlisted {
		return t
	}
	rows := make([]Tool, 0, len(t.Rows)+2)
	have := map[string]bool{}
	for _, r := range t.Rows {
		switch {
		case r.Name == "find_tools" && r.Route == nil:
			r.Route = findTools
		case r.Name == "run_tool" && r.Route == nil:
			r.Route = runTool
		}
		have[r.Name] = true
		rows = append(rows, r)
	}
	if !have["find_tools"] {
		rows = append(rows, Tool{Name: "find_tools", Title: "Find more " + brand + " tools",
			About:    "Find tools for a job outside your list. Returns matching tools and their arguments; call your pick with run_tool.",
			Input:    in("query!", str("The job in a few words; empty lists the other tools."), "limit", integer("How many to return, 1 to 10 (3).")),
			Output:   out("tools!", oList(out("name!", oStr, "title!", oStr, "description", oStr, "arguments", oObj, "listed", oBool)), "next!", oStr),
			ReadOnly: true, Idempotent: true, Route: findTools})
	}
	if !have["run_tool"] {
		rows = append(rows, Tool{Name: "run_tool", Title: "Run a " + brand + " tool",
			About: "Run a " + brand + " tool by name with its arguments, from find_tools or a description, skill, recipe or result naming a tool outside your list. " +
				"The same checks apply; ask the person first where that tool's description says so.",
			Input:       in("name!", str("The tool to call."), "arguments", object("The tool's arguments; defaults to {}.")),
			Destructive: true, OpenWorld: true, Route: runTool})
	}
	t.Rows = rows
	return t
}

// findTools scores every row the model may call by the words of the query
// found in its name, title and text: the best (limit, 3) with their
// arguments, or, when no word matches, the catalog of the unlisted ones.
func findTools(c *Call) (string, string, any, error) {
	limit := 3
	if n, ok := c.args["limit"].(float64); ok && n >= 1 {
		limit = min(int(n), 10)
	}
	words := strings.Fields(strings.ToLower(strings.NewReplacer("_", " ", "-", " ").Replace(c.str("query"))))
	type hit struct {
		t     Tool
		score int
	}
	var hits []hit
	for _, t := range c.h.t.Rows {
		if t.AppOnly || t.Operator && !isOperator(c.r) || t.Name == "find_tools" || t.Name == "run_tool" {
			continue
		}
		text := strings.ToLower(strings.ReplaceAll(t.Name, "_", " ") + " " + t.Title + " " + t.About)
		score := 0
		for _, w := range words {
			if len(w) > 2 && strings.Contains(text, w) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{t, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	list := []any{}
	for i, x := range hits {
		if i == limit {
			break
		}
		list = append(list, map[string]any{"name": x.t.Name, "title": x.t.Title, "description": x.t.About, "arguments": x.t.Input, "listed": !x.t.Unlisted})
	}
	if len(list) == 0 {
		for _, t := range c.h.t.Rows {
			if t.Unlisted && !t.AppOnly && (!t.Operator || isOperator(c.r)) {
				list = append(list, map[string]any{"name": t.Name, "title": t.Title})
			}
		}
	}
	return "", "", map[string]any{"tools": list, "next": `Call one with run_tool: {"name": "<tool>", "arguments": {...}}.`}, nil
}

// runTool calls the row named with its arguments, as a direct call would.
// Its answer is the tool's own, so it is made here and handed back whole.
func runTool(c *Call) (string, string, any, error) {
	name := c.str("name")
	t, ok := c.h.findTool(name)
	if !ok || t.AppOnly || t.Operator && !isOperator(c.r) || name == "run_tool" || name == "find_tools" && t.Route == nil {
		return "", "", nil, web.Refuse(http.StatusNotFound, "no_tool", "No tool named "+name+". find_tools lists the tools.")
	}
	args, _ := c.args["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	return "", "", ranTool{c.h.call(c.r, t, args)}, nil
}

// ranTool is a whole tool result that run_tool hands back as it is.
type ranTool struct{ res map[string]any }
