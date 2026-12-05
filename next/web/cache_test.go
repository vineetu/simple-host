package web

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"simplehost/web/dist"
)

// The main app and a product's upload picker serve the same compiled files.
func TestOwnerAssetsMatchBuildAtBothMounts(t *testing.T) {
	for _, pattern := range []string{"app/*.js", "app/*.css"} {
		names, err := fs.Glob(dist.Files, pattern)
		if err != nil || len(names) == 0 {
			t.Fatalf("%s: expected built files, got %v (%v)", pattern, names, err)
		}
		for _, name := range names {
			want, err := fs.ReadFile(dist.Files, name)
			if err != nil {
				t.Fatal(err)
			}
			for _, under := range []string{"", uploadFiles} {
				h := handler{under: under}
				url := under + "/" + name
				w := httptest.NewRecorder()
				if err := h.appFile(w, httptest.NewRequest("GET", url, nil)); err != nil {
					t.Fatalf("%s: %v", url, err)
				}
				if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) {
					t.Fatalf("%s: response differs from the build (HTTP %d)", url, w.Code)
				}
			}
		}
	}
}

// A page's style sheets and scripts are checked with the server every time,
// and an unchanged one costs a 304: a new page never meets an old sheet.
func TestPageCodeIsRevalidated(t *testing.T) {
	for _, name := range []string{"assets/landing/host-ink.css", "assets/landing/site.css", "header.js"} {
		h := func(w http.ResponseWriter, r *http.Request) { _ = serve(w, r, name, "public, max-age=3600") }
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/"+name, nil))
		tag := w.Header().Get("ETag")
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || tag == "" {
			t.Fatalf("%s: %d cache %q etag %q", name, w.Code, w.Header().Get("Cache-Control"), tag)
		}
		again := httptest.NewRequest("GET", "/"+name, nil)
		again.Header.Set("If-None-Match", tag)
		w = httptest.NewRecorder()
		h(w, again)
		if w.Code != 304 {
			t.Fatalf("%s: unchanged copy answered %d, want 304", name, w.Code)
		}
	}
}
