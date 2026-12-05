// Package web is Simple Hack's own pages and files on simple-hack.app (HK3
// SPEC b1 "web"): the web app's shell at every screen's address, the
// server-written pages (static/pages, with the shared chrome of
// static/chrome put in at start), Find a hackathon (/directory, written from
// the listed events on every request), the page files, the three hackathon
// skills in one zip, llms.txt, the sitemap and the not-found page. Nothing
// here names another service.
package web

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"html"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/web/dist"
)

//go:embed all:static
var static embed.FS

// Schema: web owns no table.
var Schema = "-- products/hack/web owns no table.\n"

// Screens are the web app's own addresses (web/hack/src/routes/resolve.ts).
var Screens = []string{"/signin", "/account", "/events", "/events/new", "/e/{slug}/manage", "/e/{slug}/team", "/e/{slug}/judge",
	"/e/{slug}/vote", "/e/{slug}/apply", "/join/{code}", "/judge/{code}", "/team/{code}"}

// supportContact is the support address the built shell names.
var supportContact = regexp.MustCompile(`data-support-contact="[^"]*"`)

// started is the Last-Modified of the files: the program's start.
var started = time.Now().UTC().Truncate(time.Second)

// Mount serves the app shell, the pages, the files and the skills.
func Mount(a *app.App, r *core.Router) {
	mountApp(a, r)
	mountPages(a, r)
	mountFiles(a, r)
	mountDirectory(a, r)
}

// mountApp serves the app shell and its files: every screen's address
// answers the built index.html, which routes on location.pathname.
func mountApp(a *app.App, r *core.Router) {
	// The built shell names a support address; it is Simple Hack's sender.
	// Its sign-in screen offers Google and the company sign-in when they are
	// configured (the meta tags it reads).
	shell := supportContact.ReplaceAll(read(dist.Files, "files/index.html"), []byte(`data-support-contact="`+contact(a)+`"`))
	google, company := "", ""
	if a.Config.GoogleClientID != "" {
		google = "1"
	}
	if a.Config.CompanyClientID != "" {
		company = html.EscapeString(a.Config.CompanyLabel)
	}
	shell = bytes.Replace(shell, []byte("</head>"), []byte(`<meta name="sh-google" content="`+google+`"><meta name="sh-company" content="`+company+`"></head>`), 1)
	page := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(shell)
	})
	for _, p := range Screens {
		r.Extra("web", "GET "+p, page)
	}
	r.Extra("web", "GET /hack/app/{file...}", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		name := "hack/app/" + req.PathValue("file")
		body, err := fs.ReadFile(dist.Files, "files/"+name)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		// Event pages load their wordmark font from the product origin.
		if strings.HasSuffix(name, ".woff2") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		web.ServeAsset(w, req, name, "public, max-age=31536000, immutable", started, body)
	}))
}

// contact is Simple Hack's own address, the one its mail is sent from.
func contact(a *app.App) string {
	if addr, err := mail.ParseAddress(a.Config.MailFrom); err == nil {
		return addr.Address
	}
	return "hello@" + a.Config.AppDomain
}

// Pages are the server-written pages by address (SPEC b1 web).
var Pages = []struct{ Path, File string }{
	{"/get-started", "get-started.html"}, {"/features", "features.html"}, {"/features.html", "features.html"}, {"/companies", "companies.html"},
	{"/hackathons", "hackathons.html"}, {"/watch", "watch.html"}, {"/support", "support.html"}, {"/report", "report.html"},
	{"/terms", "terms.html"}, {"/privacy", "privacy.html"}, {"/privacy.html", "privacy.html"},
}

func signedIn(r *http.Request) bool {
	c := web.CallerOf(r)
	return c.ID != "" && !c.Visitor()
}

func accountLinks(in bool) template.HTML {
	links := `<a href="/signin">Sign in</a>`
	if in {
		links = `<a href="/events">Your events</a><a href="/account">Account</a><button type="button" data-sign-out>Sign out</button>`
	}
	return template.HTML(`<nav class="hack-account" aria-label="Account">` + links + `</nav>`)
}

// current are the footer links that mark the page they are on.
var current = map[string]bool{"/features": true, "/companies": true, "/report": true}

func mountPages(a *app.App, r *core.Router) {
	// Event addresses have their own cookies. Only this small navigation frame
	// reads the account session on the product's origin.
	r.Extra("web", "GET /account-corner", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Del("X-Frame-Options")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; frame-ancestors 'self' https://*."+a.Config.AppDomain)
		io.WriteString(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Simple Hack account</title><base target="_top"><link rel="stylesheet" href="/hack/account.css"><script src="/hack/account.js" defer></script></head><body class="account-frame">`+string(accountLinks(signedIn(req)))+`</body></html>`)
	}))
	for _, p := range Pages {
		r.Extra("web", "GET "+p.Path, page(render(a, p.File, strings.TrimSuffix(p.Path, ".html"))))
	}
	r.Extra("web", "GET /{$}", page(render(a, "home.html", "/")))
	// Every other address on the program's own host: the not-found page
	// ("/", beside core's /v1/hack/ answer), or the platform's JSON answer
	// for an API address or another method.
	r.Extra("web", "/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet && req.Method != http.MethodHead || strings.HasPrefix(req.URL.Path, "/v1/") {
			web.JSON(w, http.StatusNotFound, web.NotFound)
			return
		}
		messagePage(w, req, http.StatusNotFound, "Page not found", "The page you’re looking for doesn’t exist.", "/", "Go to Simple Hack")
	}))
}

// render is a page with the chrome put in: the shared head (with the
// stylesheet versions of today's files), header and footer, and the arrival
// script and the pages' styles before </head>; {contact} is Simple Hack's
// address.
func render(a *app.App, file, path string) []byte {
	b := read(static, "static/pages/"+file)
	b = bytes.ReplaceAll(b, []byte("{contact}"), []byte(contact(a)))
	if !bytes.Contains(b, []byte("<!--sh:head-->")) {
		return b
	}
	head := bytes.ReplaceAll(read(static, "static/chrome/head.html"), []byte("{site.css}"), []byte(version(read(static, "static/files/site.css"))))
	foot := read(static, "static/chrome/footer.html")
	if current[path] {
		foot = bytes.Replace(foot, []byte(`href="`+path+`"`), []byte(`href="`+path+`" aria-current="page"`), 1)
	}
	tail := bytes.ReplaceAll(read(static, "static/chrome/tail.html"), []byte("{hack-pages.css}"), []byte(version(read(dist.Files, "files/hack-pages.css"))))
	tail = bytes.ReplaceAll(tail, []byte("{arrival.js}"), read(static, "static/files/arrival.js"))
	b = bytes.Replace(b, []byte("<!--sh:head-->"), head, 1)
	b = bytes.Replace(b, []byte("<!--sh:header-->"), read(static, "static/chrome/header.html"), 1)
	b = bytes.Replace(b, []byte("<!--sh:footer-->"), foot, 1)
	return bytes.Replace(b, []byte("</head>"), append(tail, "</head>"...), 1)
}

// page answers a rendered page: never kept, the pages' content policy, its
// scripts stamped with the nonce, and its header marked signed in when the
// request carries the person's session (Get started reads the mark).
func page(b []byte) http.Handler {
	out := bytes.ReplaceAll(b, []byte("{account}"), []byte(accountLinks(false)))
	in := bytes.Replace(bytes.ReplaceAll(b, []byte("{account}"), []byte(accountLinks(true))), []byte(`<header class="sh-header sh-hack">`), []byte(`<header class="sh-header sh-hack" data-signed-in>`), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := policy(w)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if signedIn(r) {
			w.Write(stamp(in, nonce))
			return
		}
		w.Write(stamp(out, nonce))
	})
}

// messagePage is Simple Hack's message page (the not-found page): the
// public event page's frame with one message and one way on. The texts are
// this package's own, never a caller's.
func messagePage(w http.ResponseWriter, r *http.Request, status int, message, subtext, back, label string) {
	policy(w)
	b := strings.NewReplacer("{status}", strconv.Itoa(status), "{message}", message, "{subtext}", subtext,
		"{account}", string(accountLinks(signedIn(r))), "{back}", back, "{label}", label).Replace(string(read(static, "static/pages/message.html")))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	w.WriteHeader(status)
	w.Write([]byte(b))
}

// policy sets the pages' content policy with a fresh script nonce, and
// returns the nonce.
func policy(w http.ResponseWriter) string {
	var nb [16]byte
	rand.Read(nb[:])
	nonce := base64.StdEncoding.EncodeToString(nb[:])
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'nonce-"+nonce+"'; style-src 'self' 'unsafe-inline'; "+
		"img-src 'self' data:; media-src 'self'; font-src 'self' data:; connect-src 'self'; frame-src 'none'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	return nonce
}

// stamp gives every inline script of a page the response's nonce.
func stamp(page []byte, nonce string) []byte {
	page = bytes.ReplaceAll(page, []byte("<script>"), []byte(`<script nonce="`+nonce+`">`))
	return bytes.ReplaceAll(page, []byte(`<script type="application/ld+json">`), []byte(`<script type="application/ld+json" nonce="`+nonce+`">`))
}

func read(fsys fs.FS, name string) []byte {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		panic(err)
	}
	return b
}

// version is the cache-busting ?v= of a file the pages link.
func version(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:10]
}
