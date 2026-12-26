package web_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core/hacktest"
)

func TestWriteCataloguePagesPublic(t *testing.T) {
	k := hacktest.Start(t)
	r := testkit.Call(t, k.Browser(), "GET", hacktest.App+"/directory", nil)
	if r.Status != 200 || strings.Contains(r.Body, "<section") || !strings.Contains(r.Body, `href="/events"`) {
		t.Fatal("an empty directory should lead to your events without empty time groups")
	}
	dir := os.Getenv("SH_HACK_PAGES")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	member := k.Person(t, "sam")
	for name, page := range map[string]testkit.Res{
		"directory-empty":   r,
		"home-signed-in":    k.Call(t, member, "GET", "/", nil),
		"account-signed-in": k.Call(t, member, "GET", "/account-corner", nil),
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".html"), []byte(page.Body), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
