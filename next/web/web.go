// Package web serves the service's own pages (route 61): home, install,
// docs, terms, privacy and support as static files; sign-in, the dashboard
// and admin from the owner app (../web/host, built into web/dist); plus
// llms.txt, the one skill set, the page helper /auth.js (also on every site
// address as /_sh/page.js), the photo picker behind an upload link, the
// spam-check frame and the first-run setup of a self-hosted install.
// Pages are static files; they call the /v1 routes from the browser.
package web

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strings"
	texttemplate "text/template"
	"time"

	"simplehost/access/signin"
	"simplehost/app"
	cw "simplehost/core/web"
	"simplehost/web/dist"
)

//go:embed static skill
var files embed.FS

var static, _ = fs.Sub(files, "static")

type handler struct {
	a        *app.App
	skills   []byte
	firstRun setupCode
	under    string // where the owner app's files are served from ("": /app/, MountUploadPage)
}

// Mount adds the pages to the platform host and the page helper to every site address.
func Mount(a *app.App) {
	h := &handler{a: a, skills: zipSkills()}
	p := a.Routes.Platform
	p.Handle("GET /{$}", cw.Func(h.page))
	p.Handle("GET /{page}", cw.Func(h.page))
	p.Handle("GET /dashboard/{rest...}", cw.Func(h.appPage)) // a site's page, the account, a new site
	p.Handle("GET /assets/{file...}", cw.Func(h.asset))
	p.Handle("GET /app/{file...}", cw.Func(h.appFile))
	p.Handle("GET /index.html", cw.Func(h.appPage)) // the offline copy the app's service worker keeps
	p.Handle("GET /sw.js", cw.Func(h.appFile))
	p.Handle("GET /manifest.webmanifest", cw.Func(h.appFile))
	p.Handle("GET /pages.css", cw.Func(h.appFile))
	// The old service's docs were many pages under /docs/; old skills and
	// search results still link there. They are one page now.
	p.Handle("GET /docs/{rest...}", http.RedirectHandler("/docs", http.StatusMovedPermanently))
	p.Handle("GET /skills.zip", cw.Func(h.skillSet))
	p.Handle("GET /setup", cw.Func(h.setupPage))
	p.Handle("POST /setup", cw.Func(h.setup))
	h.siteHelper()
	h.uploadPage()
	if a.Config.SelfHosted {
		h.setupCode() // printed to the log at the first start
	}
}

// MountSiteHelper adds only the page helper: /_sh/page.js on every site
// address, /auth.js on the program's own, and the spam-check frame the
// helper shows. A product that hides Simple Host's pages mounts this.
func MountSiteHelper(a *app.App) {
	h := &handler{a: a}
	h.siteHelper()
	a.Routes.Platform.Handle("GET /spam-check", cw.Func(h.spamCheck))
}

// MountUploadPage adds only the photo and archive picker behind an upload
// link (GET /upload/{token}, which create_upload_link answers with), with
// the app files and the photo shrinker it loads under /_sh/upload/, so a
// product keeps /app/ and /assets/ for its own. The owner app's wordmark
// draws the brand's name.
func MountUploadPage(a *app.App) {
	h := &handler{a: a, under: uploadFiles}
	h.uploadPage()
	p := a.Routes.Platform
	p.Handle("GET "+uploadFiles+"/app/{file...}", cw.Func(h.appFile))
	p.Handle("GET "+uploadFiles+"/assets/photo-process.js", cw.Func(func(w http.ResponseWriter, r *http.Request) error {
		return serve(w, r, "assets/photo-process.js", "public, max-age=3600")
	}))
	p.Handle("GET "+uploadFiles+"/assets/photo-codecs/{file...}", cw.Func(func(w http.ResponseWriter, r *http.Request) error {
		return serve(w, r, "assets/photo-codecs/"+r.PathValue("file"), "public, max-age=3600")
	}))
}

// uploadFiles is where MountUploadPage serves the owner app's files.
const uploadFiles = "/_sh/upload"

func (h *handler) siteHelper() {
	h.a.Routes.Platform.Handle("GET /auth.js", cw.Func(h.helper))
	h.a.Routes.Site.Handle("GET /_sh/page.js", cw.Func(h.helper))
}

func (h *handler) uploadPage() {
	h.a.Routes.Platform.Handle("GET /upload/{token}", cw.Func(h.picker))
}

// pages are the static pages under /{page}; appPages are the owner app's.
var pages = map[string]bool{"home": true, "install": true, "docs": true, "terms": true, "privacy": true,
	"support": true, "features": true}
var appPages = map[string]bool{"signin": true, "admin": true, "dashboard": true}

// page answers /{page}: a page's .html file, or a file at the root
// (llms.txt, push-sw.js). The home page is home.html.
func (h *handler) page(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("page")
	switch name {
	case "":
		name = "home"
	case "spam-check":
		return h.spamCheck(w, r)
	case "robots.txt", "sitemap.xml":
		return h.seo(w, name)
	}
	if name == "llms.txt" || name == "push-sw.js" || name == "header.js" {
		return serve(w, r, name, "public, max-age=300")
	}
	if appPages[name] {
		return h.appPage(w, r)
	}
	if !pages[name] {
		return cw.NotFound
	}
	return serve(w, r, name+".html", "no-cache")
}

// seo answers robots.txt (allow all, and where the sitemap is) and
// sitemap.xml (the service's own public pages), as the live service does.
func (h *handler) seo(w http.ResponseWriter, name string) error {
	base := "https://" + h.a.Config.AppDomain
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if name == "robots.txt" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("User-agent: *\nAllow: /\nSitemap: " + base + "/sitemap.xml\n"))
		return nil
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range []string{"/", "/install", "/docs", "/features", "/terms", "/privacy", "/support"} {
		b.WriteString("  <url><loc>" + base + p + "</loc></url>\n")
	}
	b.WriteString("</urlset>\n")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Write([]byte(b.String()))
	return nil
}

// Immutable app files are served directly. Only the shell is a template.
var appShell = template.Must(template.ParseFS(dist.Files, "index.html"))
var helperScript = texttemplate.Must(texttemplate.New("auth.js").Funcs(texttemplate.FuncMap{"js": func(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}}).ParseFS(static, "auth.js"))

// appPage is the owner app's one page; it reads its screen from the address.
// It is told whether this install offers Google sign-in.
func (h *handler) appPage(w http.ResponseWriter, r *http.Request) error {
	return h.app(w, r, "no-cache")
}

func (h *handler) app(w http.ResponseWriter, r *http.Request, cache string) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", cache)

	// The service worker reuses the generic shell for different browser URLs.
	// Its client checks the destination when it displays the sign-in screen.
	review := signin.OfferReviewer(h.a.Config, r)
	if r.URL.Path != "/signin" {
		review = signin.ReviewOn(h.a.Config)
	}
	return appShell.Execute(w, struct {
		Brand          app.Brand
		Mark           template.HTML
		Under          string
		Google, Review bool
	}{h.a.Config.Brand, template.HTML(h.a.Config.Brand.Mark), h.under, h.a.Config.GoogleClientID != "", review})
}

// appFile is a file of the owner app's build. Names with a content hash
// (app/index-<hash>.js) never change, so they are kept for a year.
func (h *handler) appFile(w http.ResponseWriter, r *http.Request) error {
	name := path.Clean(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, h.under), "/"))
	body, err := fs.ReadFile(dist.Files, name)
	if err != nil {
		return cw.NotFound
	}
	cache := "public, max-age=3600"
	if strings.HasSuffix(name, ".webmanifest") {
		w.Header().Set("Content-Type", "application/manifest+json")
	}
	cw.ServeAsset(w, r, name, cache, time.Time{}, body)
	return nil
}

func (h *handler) asset(w http.ResponseWriter, r *http.Request) error {
	return serve(w, r, "assets/"+r.PathValue("file"), "public, max-age=3600")
}

// picker is the photo and file picker behind a one-time upload link: the
// owner app's upload screen, which reads the token from its own address and
// sends to PUT /v1/uploads/{token}. The token never leaves in a Referer.
func (h *handler) picker(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Referrer-Policy", "no-referrer")
	return h.app(w, r, "no-store")
}

// serve writes one embedded file. Anything missing is "not found".
func serve(w http.ResponseWriter, r *http.Request, name, cache string) error {
	name = path.Clean(name)
	body, err := fs.ReadFile(static, name)
	if err != nil {
		return cw.NotFound
	}
	cw.ServeAsset(w, r, name, cache, time.Time{}, body)
	return nil
}

// helper is the page helper with this service's own address filled in, so
// sign-in and the spam check reach the platform from any site address.
func (h *handler) helper(w http.ResponseWriter, r *http.Request) error {
	scheme := "https://"
	if !cw.HTTPS(r) {
		scheme = "http://"
	}
	var body bytes.Buffer
	if err := helperScript.Execute(&body, struct{ Origin, Name string }{scheme + h.a.Config.AppDomain, h.a.Config.Brand.Name}); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	cw.ServeAsset(w, r, "auth.js", "", time.Time{}, body.Bytes())
	return nil
}

func (h *handler) skillSet(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="simple-host-skill.zip"`)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Write(h.skills)
	return nil
}

// zipSkills packs the embedded skill folder into one zip, once at start.
func zipSkills() []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	fs.WalkDir(files, "skill", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, _ := fs.ReadFile(files, name)
		f, err := z.Create(strings.TrimPrefix(name, "skill/"))
		if err == nil {
			_, err = f.Write(body)
		}
		return err
	})
	z.Close()
	return buf.Bytes()
}

// spamCheck is the Turnstile frame a page shows before an anonymous post.
// The widget runs here, on the service's own address, with the platform's
// one site key (a key lists only a few host names); the frame posts its
// token back to the page, which sends it as X-SH-Turnstile.
func (h *handler) spamCheck(w http.ResponseWriter, r *http.Request) error {
	key := h.a.Config.TurnstileSiteKey
	if key == "" {
		return cw.NotFound
	}
	body, err := fs.ReadFile(static, "spam-check.html")
	if err != nil {
		return err
	}
	k, _ := json.Marshal(key)
	body = bytes.Replace(body, []byte(`"__SITE_KEY__"`), k, 1)
	w.Header().Del("X-Frame-Options")
	w.Header().Set("Content-Security-Policy", "frame-ancestors *")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Write(body)
	return nil
}
