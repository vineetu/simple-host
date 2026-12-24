package publish_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"simplehost/core/testkit"
	"simplehost/core/web"
	sites "simplehost/sites/core"
	"simplehost/sites/manage"
	"simplehost/sites/publish"
	"simplehost/sites/serve"
)

func TestPublishedFiles(t *testing.T) {
	k := testkit.Start(t, publish.Mount, serve.Mount)
	bob := k.Person(t, "bob")
	k.Publish(t, bob, "blog", map[string]string{"index.html": "home", "a/note": "two", "a.txt": "1"})
	url := "https://simple-host.app/v1/sites/blog/files?owner=bob"
	if res := get(t, k, url); res.Status != 401 {
		t.Fatalf("visitor list: %d", res.Status)
	}
	res := testkit.Call(t, k.Browser(), "GET", url, nil, "X-API-Key", bob.Key)
	var list struct {
		Version int
		Files   []struct {
			Path  string
			Bytes int
		}
	}
	if json.Unmarshal([]byte(res.Body), &list) != nil || list.Version != 1 || len(list.Files) != 3 || list.Files[0].Path != "a.txt" || list.Files[1].Path != "a/note" || list.Files[1].Bytes != 3 || list.Files[2].Path != "index.html" {
		t.Fatalf("list: %d %s", res.Status, res.Body)
	}
}

func TestRemoveFile(t *testing.T) {
	k := testkit.Start(t, publish.Mount, serve.Mount)
	bob := k.Person(t, "bob")
	k.Publish(t, bob, "blog", map[string]string{"index.html": "home", "sub/index.html": "inside"})
	k.Publish(t, bob, "one", map[string]string{"only.txt": "alone"})
	remove := func(path, key string, want int) string {
		t.Helper()
		res := testkit.Call(t, k.Browser(), "DELETE", "https://simple-host.app/v1/sites/"+path+"?owner=bob", nil, "X-API-Key", key)
		if res.Status != want {
			t.Fatalf("%s: %d %s", path, res.Status, res.Body)
		}
		return res.Body
	}
	remove("blog/files/sub/index.html", k.Person(t, "eve").Key, 403)
	remove("blog/files/index.html", bob.Key, 400)
	remove("one/files/only.txt", bob.Key, 400)
	remove("blog/files/no.txt", bob.Key, 404)
	if body := remove("blog/files/sub/index.html", bob.Key, 200); !strings.Contains(body, `"version":2`) {
		t.Fatal(body)
	}
	if get(t, k, "https://blog--bob.simple-host.site/sub/").Status != 404 || get(t, k, "https://blog--bob.simple-host.site/").Body != "home" {
		t.Fatal("wrong live files")
	}
	site, _ := k.App.Sites.Get(t.Context(), bob.ID, "blog")
	r := web.WithCaller(httptest.NewRequest("PATCH", "/", nil), web.Caller{ID: bob.ID})
	if err := manage.Rollback(r, k.App, site, 1); err != nil || get(t, k, "https://blog--bob.simple-host.site/sub/").Body != "inside" {
		t.Fatalf("undo removal: %v", err)
	}
}

// A product names sites itself and may close publishing even after Resolve.
func TestFileAndVersionRoutesRespectResolveAndClose(t *testing.T) {
	k := testkit.Start(t, publish.Mount, manage.Mount)
	bob := k.Person(t, "bob")
	for range 2 {
		k.Publish(t, bob, "blog", map[string]string{"index.html": "home", "a": "a"})
	}
	site, _ := k.App.Sites.Get(context.Background(), bob.ID, "blog")
	if err := k.App.Sites.ClosePublishing(t.Context(), k.App.DB, site, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	k.App.Sites.Resolve = func(r *http.Request, name, owner string, write bool) (*sites.Site, error) {
		if name != "alias" || owner != "group" || write != (r.Method == "DELETE") {
			return nil, web.NotFound
		}
		s := *site
		s.Managed = true
		return &s, nil
	}
	other := k.Person(t, "eve")
	for _, tc := range []struct {
		method, path string
		want         int
	}{{"GET", "files", 200}, {"DELETE", "files/a", 403}, {"DELETE", "versions/1", 403}} {
		for _, name := range []string{"blog", "alias"} {
			res := testkit.Call(t, k.Browser(), tc.method, "https://simple-host.app/v1/sites/"+name+"/"+tc.path+"?owner=group", nil, "X-API-Key", other.Key)
			if name == "blog" && res.Status != 404 || name == "alias" && (res.Status != tc.want || tc.want == 403 && !strings.Contains(res.Body, "publishing_closed")) {
				t.Errorf("%s %s %s: %d %s", tc.method, name, tc.path, res.Status, res.Body)
			}
		}
	}
}
