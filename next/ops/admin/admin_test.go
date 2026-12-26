package admin_test

import (
	"encoding/json"
	"testing"

	"simplehost/core/testkit"
	"simplehost/ops/admin"
)

func TestReportSiteID(t *testing.T) {
	k := testkit.Start(t, admin.Mount)
	op := k.Person(t, "operator")
	if _, ok, err := k.App.People.FirstOperator(t.Context(), op.Email); err != nil || !ok {
		t.Fatal("operator", err)
	}
	s, err := k.App.Sites.Create(t.Context(), op.ID, "shop")
	if err != nil {
		t.Fatal(err)
	}
	k.Exec(t, "INSERT INTO reports (url, reason, site_id) VALUES ('https://example.org', 'spam', $1), ('https://example.net', 'spam', NULL)", s.ID)
	r := testkit.Call(t, k.Browser(), "GET", "https://"+k.App.Config.AppDomain+"/v1/admin/overview", nil, "X-API-Key", op.Key)
	var body struct{ Reports []map[string]any }
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil || len(body.Reports) != 2 {
		t.Fatal(r.Body, err)
	}
	if id, ok := body.Reports[0]["site_id"]; !ok || id != nil || body.Reports[1]["site_id"] != s.ID {
		t.Fatal(body.Reports)
	}
}
