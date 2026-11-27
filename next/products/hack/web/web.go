// Package web is Simple Hack's own pages and files on simple-hack.app (HK3
// SPEC b1 "web"). Today it serves the web app's shell, so every screen
// loads: each screen's address answers the built index.html (which routes
// on location.pathname), and /hack/app/* its files. Phase 4C adds the
// server-written pages, /directory, /skills.zip, /llms.txt, the sitemap and
// the not-found page.
package web

import (
	"io/fs"
	"net/http"
	"net/mail"
	"regexp"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/products/hack/web/dist"
)

// Schema: web owns no table.
var Schema = "-- products/hack/web owns no table.\n"

// Screens are the web app's own addresses (web/hack/src/routes/resolve.ts).
var Screens = []string{"/signin", "/account", "/events", "/events/new", "/e/{slug}/manage", "/e/{slug}/team", "/e/{slug}/judge",
	"/e/{slug}/vote", "/e/{slug}/apply", "/join/{code}", "/judge/{code}", "/team/{code}"}

// supportContact is the support address the built shell names.
var supportContact = regexp.MustCompile(`data-support-contact="[^"]*"`)

// Mount serves the app shell and its files.
func Mount(a *app.App, r *core.Router) {
	index, err := fs.ReadFile(dist.Files, "files/index.html")
	if err != nil {
		panic(err)
	}
	// The built shell names a support address; it is Simple Hack's sender.
	shell := supportContact.ReplaceAll(index, []byte(`data-support-contact="`+contact(a)+`"`))
	page := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(shell)
	})
	for _, p := range Screens {
		r.Extra("web", "GET "+p, page)
	}
	files, _ := fs.Sub(dist.Files, "files")
	assets := http.FileServerFS(files)
	r.Extra("web", "GET /hack/app/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		assets.ServeHTTP(w, req)
	}))
}

// contact is Simple Hack's own address, the one its mail is sent from.
func contact(a *app.App) string {
	if addr, err := mail.ParseAddress(a.Config.MailFrom); err == nil {
		return addr.Address
	}
	return "hello@" + a.Config.AppDomain
}
