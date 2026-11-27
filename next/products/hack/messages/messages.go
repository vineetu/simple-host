// Package messages is how people in a Simple Hack event hear things (HK3
// SPEC b1 messages; cards 14, 15, 16): the organisers' announcements to
// everyone, each team's one thread with the organisers, news on the event
// home, and Simple Hack's few emails, which go only to people with email
// updates on: application decisions, announcements the organiser chose to
// email, team-organiser messages, deadline reminders at the fixed 24 h and
// 1 h, judging opened and the judging reminder.
//
// There is no member-to-member or team-to-team messaging, no digest, and no
// choosing reminder times. Join requests and invitations are never emailed.
package messages

import (
	"context"
	_ "embed"
	"log"
	"time"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

// Mount mounts the package's routes (SPEC b1 messages: 12).
func Mount(a *app.App, r *core.Router) {
	h := &handler{a}
	const E = "/v1/hack/events/{slug}"
	r.Handle("messages", "GET "+E+"/announcements", h.announcements)
	r.Handle("messages", "POST "+E+"/announcements", h.post)
	r.Handle("messages", "POST "+E+"/announcements/preview", h.preview)
	r.Handle("messages", "PUT "+E+"/announcements/{id}", h.edit)
	r.Handle("messages", "DELETE "+E+"/announcements/{id}", h.remove)
	r.Handle("messages", "POST "+E+"/team-messages", h.messageTeams)
	r.Handle("messages", "GET "+E+"/teams/{team}/messages", h.teamThread)
	r.Handle("messages", "GET "+E+"/team/messages", h.myThread)
	r.Handle("messages", "POST "+E+"/team/messages", h.messageOrganisers)
	r.Handle("messages", "POST "+E+"/notices/seen", h.seen)
	r.Handle("messages", "GET "+E+"/reminders", h.reminders)
	r.Handle("messages", "PUT "+E+"/reminders", h.setReminders)
}

type handler struct{ a *app.App }

// Work sends the due reminders and the queued mail, once a minute.
func Work(ctx context.Context, a *app.App) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		if err := sweep(ctx, a); err != nil && ctx.Err() == nil {
			log.Printf("hack: messages: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
