package web_test

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"simplehost/core/testkit"
	"simplehost/web"
)

func TestPublicPages(t *testing.T) {
	k := testkit.Start(t, web.Mount)
	b := k.Browser()
	base := "https://" + k.App.Config.AppDomain
	sitemap := testkit.Call(t, b, "GET", base+"/sitemap.xml", nil)
	if sitemap.Status != 200 {
		t.Fatalf("sitemap returned %d", sitemap.Status)
	}
	image := testkit.Call(t, b, "GET", base+"/og.png", nil)
	if image.Status != 200 || image.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("share image returned %d %s", image.Status, image.Header.Get("Content-Type"))
	}
	description := regexp.MustCompile(`<meta name="description" content="([^"]+)">`)
	seen := map[string]string{}
	for _, path := range []string{"/", "/install", "/docs", "/features", "/support", "/terms", "/privacy", "/for-business", "/for-agencies", "/for-sellers", "/client-site-with-claude"} {
		url := base + path
		if !strings.Contains(sitemap.Body, "<loc>"+url+"</loc>") {
			t.Errorf("sitemap missing %s", url)
		}
		r := testkit.Call(t, b, "GET", url, nil)
		if r.Status != 200 || !strings.Contains(r.Body, `<link rel="canonical" href="`+url+`">`) {
			t.Errorf("%s: got HTTP %d, expected public page with its canonical URL", path, r.Status)
		}
		match := description.FindAllStringSubmatch(r.Body, -1)
		if len(match) != 1 || utf8.RuneCountInString(match[0][1]) >= 155 {
			t.Errorf("%s needs one short description", path)
			continue
		}
		desc := match[0][1]
		if other := seen[desc]; other != "" {
			t.Errorf("%s and %s share a description", path, other)
		}
		seen[desc] = path
	}
}
