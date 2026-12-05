package mcp

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"simplehost/app"
	"simplehost/core/web"
)

func TestMountedRowsRequireTheirScreen(t *testing.T) {
	table := Table{
		Screens: []Screen{{Name: "dashboard"}},
		Rows: []Tool{
			{Name: "read"},
			{Name: "open", Screen: "dashboard"},
			{Name: "inside", AppOnly: true, Screen: "dashboard"},
			{Name: "hidden", Screen: "other"},
			{Name: "hidden_helper", AppOnly: true, Screen: "other"},
			{Name: "unattached_helper", AppOnly: true},
			{Name: "discoverable", Unlisted: true, Screen: "other"},
		},
	}
	a := &app.App{Routes: web.NewRoutes(), Config: app.Config{Brand: app.HostBrand}}
	Mount(a, table)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	rec := httptest.NewRecorder()
	a.Routes.Platform.ServeHTTP(rec, web.WithCaller(req, web.Caller{ID: "owner"}))
	var response struct {
		Result struct{ Tools []struct{ Name string } }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, row := range response.Result.Tools {
		names = append(names, row.Name)
	}
	if !slices.Equal(names, []string{"read", "open", "inside"}) {
		t.Errorf("mounted rows: %v", names)
	}
}
