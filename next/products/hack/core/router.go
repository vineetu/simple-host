package core

import (
	"fmt"
	"net/http"

	"simplehost/app"
	"simplehost/core/web"
)

// Router is the route registry every Hack package mounts on, from its own
// Mount: there is no shared route list to edit. A package mounts each route
// under its own name (the arch guard checks the name is its folder's), and
// the router refuses a pattern registered twice, so a clash shows at start.
// Handlers return an error: a web.Refuse refusal is written as {code, fix},
// anything else is logged and answered server_error (web.Func).
type Router struct {
	App     *app.App
	mounted map[string]string // pattern -> package
}

// NewRouter is the router hack.Mount hands every package.
func NewRouter(a *app.App) *Router { return &Router{App: a, mounted: map[string]string{}} }

// Handle mounts an API route of pkg on the program's own address
// (simple-hack.app): "METHOD /path", with the path SPEC b1 gives.
func (r *Router) Handle(pkg, pattern string, h func(w http.ResponseWriter, req *http.Request) error) {
	r.mount(pkg, pattern)
	r.App.Routes.Platform.Handle(pattern, web.Func(h))
}

// Extra mounts a page or a file of pkg on the program's own address (the
// marketing pages, the app shell, /skills.zip): h answers as it likes.
func (r *Router) Extra(pkg, pattern string, h http.Handler) {
	r.mount(pkg, pattern)
	r.App.Routes.Platform.Handle(pattern, h)
}

// Page mounts a route of pkg on an event's own address
// (<event>.<domain>, a product page of Places): the built-in event page and
// its files.
func (r *Router) Page(pkg, pattern string, h http.Handler) {
	r.mount("page:"+pkg, "page "+pattern)
	r.App.Routes.Page.Handle(pattern, h)
}

func (r *Router) mount(pkg, pattern string) {
	if by, ok := r.mounted[pattern]; ok {
		panic(fmt.Sprintf("hack: %s mounts %q, which %s mounted already: one package answers each route", pkg, pattern, by))
	}
	r.mounted[pattern] = pkg
}

// notBuilt, while pending.go sets it, answers every /v1/hack/ path no
// package mounted with 501 not_built, so the app shell loads before every
// package is built. Integration empties pending.go, and unknown paths then
// answer the platform's 404.
var notBuilt func(r *Router)

// Finish runs after every package mounted.
func (r *Router) Finish() {
	if notBuilt != nil {
		notBuilt(r)
	}
}
