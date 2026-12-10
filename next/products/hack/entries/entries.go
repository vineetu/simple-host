// Package entries is Simple Hack's entries (HK3 SPEC b1 entries; cards 7,
// 8, 11): each team's summary card and screenshot, the event's entry rules,
// the organisers' list with each entry's status, one team's extra time, and
// every team's card for participants from Judging on.
//
// Submit records a teammate's confirmation. The entry is whatever is saved at the
// team's deadline. Before it the entry is Ready or Missing items; after it,
// an entry missing a required item is still judged, marked Incomplete; an
// organiser can take any entry out (Excluded).
package entries

import (
	_ "embed"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Schema is the package's tables (hack_entries, hack_entry_rules).
//
//go:embed schema.sql
var Schema string

// Submission adds the optional confirmation to existing entries.
var Submission = app.ProductStep{SQL: submissionSQL}

//go:embed submission.sql
var submissionSQL string

// SubmissionTimeOnly removes attribution from databases that used to record it.
var SubmissionTimeOnly = app.ProductStep{SQL: `ALTER TABLE hack_entries DROP COLUMN IF EXISTS submitted_by`}

// Mount mounts the entry routes.
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	const E = "/v1/hack/events/{slug}"
	r.Handle("entries", "GET "+E+"/entry", h.getEntry)
	r.Handle("entries", "PUT "+E+"/entry", h.putEntry)
	r.Handle("entries", "POST "+E+"/entry/submit", h.submitEntry)
	r.Handle("entries", "GET "+E+"/entry/screenshot", h.getShot)
	r.Handle("entries", "PUT "+E+"/entry/screenshot", h.putShot)
	r.Handle("entries", "DELETE "+E+"/entry/screenshot", h.deleteShot)
	r.Handle("entries", "GET "+E+"/entry-rules", h.getRules)
	r.Handle("entries", "PUT "+E+"/entry-rules", h.putRules)
	r.Handle("entries", "GET "+E+"/entries", h.list)
	r.Handle("entries", "POST "+E+"/teams/{team}/entry/exclude", h.exclude(true))
	r.Handle("entries", "POST "+E+"/teams/{team}/entry/include", h.exclude(false))
	r.Handle("entries", "GET "+E+"/teams/{team}/screenshot", h.teamShot)
	r.Handle("entries", "PUT "+E+"/teams/{team}/deadline", h.deadline)
	r.Handle("entries", "GET "+E+"/submissions", h.submissions)
	r.Handle("entries", "GET "+E+"/submissions/{team}/screenshot", h.submissionShot)
}

type handler struct{ a *app.App }
