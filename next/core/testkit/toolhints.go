// Route-derived checks shared by the connector tests. A product supplies the
// effects of its own routes alongside the platform routes below.
package testkit

import (
	"encoding/json"
	"strings"
	"testing"
)

// ToolRoute is one route a tool call replayed.
type ToolRoute struct {
	Method, Pattern string
	Body            string
}

// The hint rule (tools.go), as the routes show it.
func reads(s ToolRoute) bool {
	return s.Method == "GET" || s.Method == "POST" && (strings.HasSuffix(s.Pattern, "/query") || strings.HasSuffix(s.Pattern, "/schema"))
}
func destroys(s ToolRoute) bool {
	return s.Pattern == "POST /v1/me/export" || s.Method == "PUT" || archiveLink(s) || s.Method == "PATCH" && !bringsBack(s) || s.Method == "DELETE" || s.Method == "POST" && strings.HasSuffix(s.Pattern, "/execute")
}

// bringsBack: a PATCH that only brings a site back, out of the bin or online.
func bringsBack(s ToolRoute) bool {
	return s.Pattern == "PATCH /v1/sites/{site}" && (s.Body == `{"restore":true}` || s.Body == `{"offline":false}`)
}

// archiveLink: a link whose upload publishes a whole site, replacing the live files.
func archiveLink(s ToolRoute) bool {
	return s.Pattern == "POST /v1/sites/{site}/upload-links" && strings.Contains(s.Body, `"kind":"archive"`)
}
func adds(s ToolRoute) bool      { return s.Method == "POST" && !reads(s) && !destroys(s) } // a POST that makes something new
func publishes(s ToolRoute) bool { return s.Method == "PUT" && s.Pattern == "PUT /v1/sites/{site}" }
func reachesOut(s ToolRoute) bool {
	var body map[string]any
	json.Unmarshal([]byte(s.Body), &body)
	_, domain := body["domain"]
	_, short := body["short_name"]
	_, listed := body["listed"]
	switch {
	case s.Pattern == "POST /v1/teams/{team}/invites": // an email to any address
		return true
	case s.Pattern == "DELETE /v1/me": // removes public sites, including a sole member’s team sites
		return true
	case !reads(s) && strings.Contains(s.Pattern, " /v1/sites/{site}/storage/"): // public data, access rules or a configured webhook
		return true
	case publishes(s):
		return true
	case s.Pattern == "POST /v1/sites/{site}/upload-links":
		return body["public"] == true || archiveLink(s)
	case s.Pattern == "PATCH /v1/owners/{owner}":
		return domain
	case s.Pattern == "PATCH /v1/sites/{site}":
		_, version := body["live_version"] // an older version's pages become the public ones
		_, hold := body["taken_down"]      // the operator, on someone else's site
		_, offline := body["offline"]
		_, addViewers := body["viewers_add"]
		return domain || short || listed || version || hold || offline || addViewers ||
			body["access"] == "open" || body["access"] == "viewers" || bringsBack(s)
	case s.Pattern == "PATCH /v1/admin/people/{id}": // the operator, on someone else's account
		return true
	}
	return false
}

// ToolHints describes the possible effects of one route or a whole tool.
type ToolHints struct{ ReadOnly, Destructive, OpenWorld, Idempotent bool }

func PlatformRouteHints(s ToolRoute) ToolHints {
	return ToolHints{reads(s), destroys(s), reachesOut(s), !(adds(s) || publishes(s) || destroys(s) && s.Method == "POST")}
}

// Include accumulates the most permissive effects across all argument variants.
func (f *ToolHints) Include(h ToolHints) {
	f.ReadOnly = f.ReadOnly && h.ReadOnly
	f.Destructive = f.Destructive || h.Destructive
	f.OpenWorld = f.OpenWorld || h.OpenWorld
	f.Idempotent = f.Idempotent && h.Idempotent
}

func (f ToolHints) Check(t *testing.T, name string, hints map[string]any) {
	t.Helper()
	for key, want := range map[string]bool{"readOnlyHint": f.ReadOnly, "destructiveHint": f.Destructive, "openWorldHint": f.OpenWorld, "idempotentHint": f.Idempotent} {
		if got, ok := hints[key].(bool); !ok || got != want {
			t.Errorf("%s %s is %v; its routes require %v", name, key, hints[key], want)
		}
	}
}
