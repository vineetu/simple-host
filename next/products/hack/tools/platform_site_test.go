package tools_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	platform "simplehost/mcp"
	"simplehost/products/hack/tools"
)

func TestHackSiteInputs(t *testing.T) {
	snapshot := func() []byte {
		var inputs []any
		for _, r := range platform.HostTools {
			inputs = append(inputs, r.Input, r.About)
		}
		b, err := json.Marshal(inputs)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := snapshot()
	count := 0
	for _, r := range tools.Table("help@example.test").Rows {
		if !slices.Contains(tools.Platform, r.Name) || r.Operator || r.Name == "get_recipe" {
			continue
		}
		props := r.Input["properties"].(map[string]any)
		if _, ok := props["site"]; !ok {
			continue
		}
		count++
		site := props["site"].(map[string]any)["description"].(string)
		owner := props["owner"].(map[string]any)["description"].(string)
		if !strings.Contains(site, "team or event site name") || !strings.Contains(site, "full site address") ||
			owner != "The event slug returned as owner by hack_get_team_site or the event website read. Required with a bare site name; omit when site is the full site address." ||
			slices.Contains(r.Input["required"].([]string), "owner") {
			t.Errorf("%s: site %q; owner %q", r.Name, site, owner)
		}
		if r.Name == "allow_only_named_people" && !strings.Contains(props["emails"].(map[string]any)["description"].(string), "named viewer") {
			t.Error("allow_only_named_people: describe which list the emails replace")
		}
		for _, stale := range []string{"so its address shows the site again", "It replaces what visitors see now", "domain status", "behind a passcode", "by browser push", "any site you may open", "anyone with the address can open a new site", "of their site"} {
			if strings.Contains(r.About, stale) {
				t.Errorf("%s: %q", r.Name, stale)
			}
		}
	}
	if count != 27 {
		t.Errorf("checked %d inherited site schemas, want 27", count)
	}
	if !bytes.Equal(before, snapshot()) {
		t.Error("Hack changed shared platform rows")
	}
}
