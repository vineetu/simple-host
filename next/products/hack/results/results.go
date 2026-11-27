// Package results is Simple Hack's results (HK3 SPEC b1 results; cards 12,
// 13, 17): people's choice as its own award, the ranking and publishing it,
// and the organisers' three exports.
//
// Publishing never blocks on a tie: a tie nobody ordered stands as a shared
// place, and the organiser's order applies only to the tie groups they
// chose. Publishing saves a snapshot; later score changes wait for
// "Publish again".
package results

import (
	_ "embed"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Schema is the package's tables (hack_results, hack_votes).
//
//go:embed schema.sql
var Schema string

// Mount mounts the package's routes (SPEC b1 results: 14).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	const E = "/v1/hack/events/{slug}"
	r.Handle("results", "GET "+E+"/voting", h.voting)
	r.Handle("results", "PUT "+E+"/voting", h.setVoting)
	r.Handle("results", "GET "+E+"/vote", h.ballot)
	r.Handle("results", "PUT "+E+"/vote", h.vote)
	r.Handle("results", "GET "+E+"/my-vote", h.myVote)
	r.Handle("results", "GET "+E+"/results", h.results)
	r.Handle("results", "PATCH "+E+"/results", h.setResultsView)
	r.Handle("results", "POST "+E+"/results/publish", h.publish)
	r.Handle("results", "GET "+E+"/my-results", h.myResults)
	r.Handle("results", "GET "+E+"/export/entries.zip", h.export(fileEntries))
	r.Handle("results", "GET "+E+"/export/results.csv", h.export(fileResults))
	r.Handle("results", "GET "+E+"/export/people.csv", h.export(filePeople))
	r.Handle("results", "POST "+E+"/export/{file}/link", h.link)
	r.Handle("results", "GET /v1/hack/archive", h.archive)
}

type handler struct{ a *app.App }
