// Package sites is Simple Hack's team sites (HK3 SPEC b1 sites; cards 6,
// 22, decision 4): a team's view of its site (E/site), an organiser's
// take-down and restore, the team site's state for other packages
// (TeamSiteState), the bin for a deleted team's site (TeamDeleted), and
// webhooks on team and event sites with their delivery.
//
// The site itself is a platform site, published and changed with the
// platform's own routes and tools. Core's address hooks (Places, Resolve,
// Address) and its publishing lock decide who may change it and when.
package sites

import (
	"context"
	_ "embed"
	"log"
	"time"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Schema is the package's tables (hack_site_hooks, hack_hook_deliveries).
//
//go:embed schema.sql
var Schema string

// Mount mounts the package's routes (SPEC b1 sites: 10).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	r.Handle("sites", "GET /v1/hack/events/{slug}/site", h.site)
	r.Handle("sites", "POST /v1/hack/events/{slug}/teams/{team}/takedown", h.takeDown(true))
	r.Handle("sites", "POST /v1/hack/events/{slug}/teams/{team}/restore", h.takeDown(false))
	const base = "/v1/sites/{site}/notifications"
	r.Handle("sites", "GET "+base, h.hooks(h.listHooks))
	r.Handle("sites", "POST "+base, h.hooks(h.createHook))
	r.Handle("sites", "PATCH "+base+"/{id}", h.hooks(h.pauseHook))
	r.Handle("sites", "DELETE "+base+"/{id}", h.hooks(h.deleteHook))
	r.Handle("sites", "GET "+base+"/{id}/deliveries", h.hooks(h.hookDeliveries))
	r.Handle("sites", "POST "+base+"/{id}/test", h.hooks(h.testHook))
	r.Handle("sites", "POST "+base+"/{id}/rotate-secret", h.hooks(h.rotateHook))
}

// Work delivers webhooks every half minute until ctx ends.
func Work(ctx context.Context, a *app.App) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		deliver(ctx, a)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

type handler struct{ a *app.App }

func logf(format string, args ...any) { log.Printf("hack sites: "+format, args...) }
