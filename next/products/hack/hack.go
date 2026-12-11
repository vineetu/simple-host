// Package hack is Simple Hack, a product on the Simple Host platform: its
// schema, its three address hooks, and one line per package that mounts its
// routes and starts its jobs. program.go composes it with the platform;
// cmd/simple-hack and the tests (core/hacktest) start that same list.
//
// Every package imports only core and the platform, never another Hack
// package: what one needs from another goes through core's plugs
// (core/plugs.go). Every package already has its line here, so a builder
// edits only their own package.
package hack

import (
	"context"
	"log"
	"strings"

	"simplehost/app"
	"simplehost/products/hack/account"
	"simplehost/products/hack/assistant"
	"simplehost/products/hack/content"
	"simplehost/products/hack/core"
	"simplehost/products/hack/entries"
	"simplehost/products/hack/events"
	"simplehost/products/hack/judging"
	"simplehost/products/hack/messages"
	"simplehost/products/hack/people"
	"simplehost/products/hack/results"
	"simplehost/products/hack/sites"
	"simplehost/products/hack/teams"
	"simplehost/products/hack/web"
)

// Schema is Simple Hack's tables, app.New's product steps: [0] is every
// package's schema.sql, core first (the others' keys point at core's
// tables). Until the switch a package changes its own schema.sql; after it,
// each change is one more step appended here, applied once.
var Schema = []app.ProductStep{{SQL: strings.Join([]string{core.Schema,
	events.Schema, content.Schema, people.Schema, teams.Schema, sites.Schema, entries.Schema,
	judging.Schema, results.Schema, messages.Schema, account.Schema, assistant.Schema, web.Schema}, "\n")}, core.FormerTeammates, entries.Submission, entries.SubmissionTimeOnly, core.NewsTeam, core.RetireTeamNews}

// Mount sets the address hooks and mounts every package's routes.
func Mount(a *app.App) {
	a.Sites.Places, a.Sites.Resolve, a.Sites.Address = core.Places(a), core.Resolve(a), core.Address(a)
	r := core.NewRouter(a)
	events.Mount(a, r)
	content.Mount(a, r)
	people.Mount(a, r)
	teams.Mount(a, r)
	sites.Mount(a, r)
	entries.Mount(a, r)
	judging.Mount(a, r)
	results.Mount(a, r)
	messages.Mount(a, r)
	account.Mount(a, r)
	assistant.Mount(a, r)
	web.Mount(a, r)
	if left := core.Pending(); len(left) > 0 {
		log.Printf("simple-hack: %d plugs have no owner: %v", len(left), left)
	}
}

// Work starts every package's jobs: one line each.
func Work(ctx context.Context, a *app.App) {
	go messages.Work(ctx, a)
	go sites.Work(ctx, a)
}
