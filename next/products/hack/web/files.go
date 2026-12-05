package web

import (
	"archive/zip"
	"bytes"
	"html"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"simplehost/app"
	cw "simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/web/dist"
)

// Files are the files the pages use, and llms.txt, each at its own address:
// address, file under static/files (or "dist:" the web app's build), type.
var Files = []struct{ Path, File, Type string }{
	{"/favicon.ico", "favicon.ico", "image/vnd.microsoft.icon"},
	{"/favicon.svg", "favicon.svg", "image/svg+xml"},
	{"/favicon-32.png", "favicon-32.png", "image/png"},
	{"/apple-touch-icon.png", "apple-touch-icon.png", "image/png"},
	{"/og-hack.png", "og-hack.png", "image/png"},
	{"/hack-get-started-preview.png", "hack-get-started-preview.png", "image/png"},
	{"/hack-watch-judge.mp3", "hack-watch-judge.mp3", "audio/mpeg"},
	{"/hack-watch-organizer.mp3", "hack-watch-organizer.mp3", "audio/mpeg"},
	{"/hack-watch-participant.mp3", "hack-watch-participant.mp3", "audio/mpeg"},
	{"/hack/account.css", "hack/account.css", "text/css; charset=utf-8"},
	{"/hack/account.js", "hack/account.js", "text/javascript; charset=utf-8"},
	{"/site.css", "site.css", "text/css; charset=utf-8"},
	{"/hack/kit.css", "hack/kit.css", "text/css; charset=utf-8"},
	{"/hack/public.css", "hack/public.css", "text/css; charset=utf-8"},
	{"/hack-pages.css", "dist:hack-pages.css", "text/css; charset=utf-8"},
	{"/hack-event.css", "dist:hack-event.css", "text/css; charset=utf-8"},
	{"/arrival.js", "arrival.js", "text/javascript; charset=utf-8"},
	{"/hack-connect-steps.json", "hack-connect-steps.json", "application/json"},
	{"/llms.txt", "llms.txt", "text/plain; charset=utf-8"},
	{"/robots.txt", "robots.txt", "text/plain; charset=utf-8"},
}

// Film is the owner's two films, on the home and companies pages: each at
// /film/<name>, played from the page (ranges answered, so it seeks).
var Film = []string{
	"hack-film-390.mp4", "hack-film-1280.mp4", "hack-film-390.webm", "hack-film-1280.webm", "hack-film-390-poster.jpg", "hack-film-1280-poster.jpg",
	"hack-companies-film-390.mp4", "hack-companies-film-1280.mp4", "hack-companies-film-390.webm", "hack-companies-film-1280.webm",
	"hack-companies-film-390-poster.jpg", "hack-companies-film-1280-poster.jpg",
}

// Skills are the three hackathon skills /skills.zip holds (SPEC R9), each
// under its own folder as static/skills has it.
var Skills = []string{"run-hackathon", "join-hackathon", "judge-hackathon"}

// SitemapPages are the pages the sitemap lists, before the events' pages.
var SitemapPages = []string{"/", "/get-started", "/features", "/companies", "/hackathons", "/watch", "/directory", "/support", "/terms", "/privacy.html"}

func mountFiles(a *app.App, r *core.Router) {
	for _, f := range Files {
		var b []byte
		if name, ok := strings.CutPrefix(f.File, "dist:"); ok {
			b = read(dist.Files, "files/"+name)
		} else {
			b = read(static, "static/files/"+f.File)
		}
		r.Extra("web", "GET "+f.Path, file(f.Path, f.Type, b))
	}
	for _, name := range Film {
		typ := map[string]string{".mp4": "video/mp4", ".webm": "video/webm", ".jpg": "image/jpeg"}[path.Ext(name)]
		r.Extra("web", "GET /film/"+name, file(name, typ, read(static, "static/files/film/"+name)))
	}
	r.Extra("web", "GET /skills.zip", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="simple-hack-skills.zip"`)
		file("simple-hack-skills.zip", "application/zip", skills).ServeHTTP(w, req)
	}))
	r.Extra("web", "GET /sitemap.xml", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		events, err := listed(req.Context(), a)
		if err != nil {
			http.Error(w, "Something broke on our side. Try again in a minute.", http.StatusInternalServerError)
			return
		}
		var b bytes.Buffer
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
		for _, p := range SitemapPages {
			b.WriteString("<url><loc>" + core.Origin(a) + p + "</loc></url>")
		}
		for _, ev := range events {
			b.WriteString("<url><loc>" + html.EscapeString(core.EventURL(a, ev.Event.Slug)) + "</loc></url>")
		}
		b.WriteString("</urlset>")
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b.Bytes())
	}))
}

// file answers b as the file name, last changed at the program's start.
func file(name, ctype string, b []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ctype)
		cw.ServeAsset(w, r, name, "", started, b)
	})
}

// skills is the three skills in one archive, made once at start.
var skills = func() []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, s := range Skills {
		root, err := fs.Sub(static, "static/skills/"+s)
		if err == nil {
			err = fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				dst, err := zw.Create(s + "/" + p)
				if err == nil {
					_, err = dst.Write(read(root, p))
				}
				return err
			})
		}
		if err != nil {
			panic(err)
		}
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}()
