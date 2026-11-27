// Package content is Simple Hack's event page (HK3 SPEC b1 "content",
// card 2): the page's words, sponsors, FAQ and schedule, its look and icon,
// the tracks, built-in page or the organisers' own site, the public facts a
// custom site reads (E/public), and the built-in page itself, written on
// the server at <event>.<domain>/ and <domain>/e/<event> from the event's
// public facts (page.go).
//
// It owns hack_event_content and hack_tracks. What it shows of other
// packages (announcements, entries, results, sign-up) comes through core's
// facts.
package content

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"unicode"

	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

// iconMax is the largest event icon.
const iconMax = 128 << 10

// E is an event's routes.
const E = "/v1/hack/events/{slug}"

type handler struct {
	a    *app.App
	page *pages
}

// Mount mounts the event page's routes and the built-in page.
func Mount(a *app.App, r *core.Router) {
	h := &handler{a: a, page: newPages()}
	r.Handle("content", "GET "+E+"/content", h.getContent)
	r.Handle("content", "PUT "+E+"/content", h.putContent)
	r.Handle("content", "GET "+E+"/website", h.getWebsite)
	r.Handle("content", "PATCH "+E+"/website", h.patchWebsite)
	r.Handle("content", "GET "+E+"/icon", h.getIcon)
	r.Handle("content", "PUT "+E+"/icon", h.putIcon)
	r.Handle("content", "DELETE "+E+"/icon", h.deleteIcon)
	r.Handle("content", "GET "+E+"/tracks", h.getTracks)
	r.Handle("content", "PUT "+E+"/tracks", h.putTracks)
	r.Handle("content", "GET "+E+"/public", h.public)
	r.Handle("content", "OPTIONS "+E+"/public", h.public)
	r.Extra("content", "GET /e/{slug}", http.HandlerFunc(h.eventPage))
	r.Extra("content", "GET /hack/themes.css", http.HandlerFunc(themesCSS))
	r.Page("content", "GET /{$}", http.HandlerFunc(h.hostPage))
}

func readJSON(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || strings.TrimSpace(string(b)) == "" || json.Unmarshal(b, v) != nil {
		return core.ErrBadJSON
	}
	return nil
}

// organiser is the caller as an organiser of the event; write refuses an
// ended event.
func (h *handler) organiser(r *http.Request, write bool) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), write, core.Organiser)
	if err == nil && write && x.Event.Ended() {
		err = core.ErrEnded
	}
	return x, err
}

// change runs fn in one transaction holding the event, which must not have
// ended.
func (h *handler) change(ctx context.Context, eventID string, fn func(tx *sql.Tx, ev core.Event) error) error {
	return core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		return fn(tx, ev)
	})
}

// The page's sections (PUT E/content replaces the parts it sends): the content document with the fixed rows the
// event's times give, the tracks, the look and the website mode (GET and
// PUT E/content answer the same).

func (h *handler) contentView(ctx context.Context, x core.Access) (map[string]any, error) {
	p, err := read(ctx, h.a.DB, x.Event.ID)
	if err != nil {
		return nil, err
	}
	in := fixedInputs{Event: x.Event, Organiser: x.Organiser()}
	if in.JudgingCloses, err = core.JudgingClosesAt.Get(ctx, h.a, h.a.DB, x.Event.ID); err != nil {
		return nil, err
	}
	pub, err := core.PublishedOf.Get(ctx, h.a, h.a.DB, x.Event.ID)
	if err != nil {
		return nil, err
	}
	if pub.Done {
		in.PublishedAt = pub.At
	}
	if x.Role == core.Participant {
		if t, err := core.TeamOf(ctx, h.a.DB, x.Event.ID, x.PersonID); err == nil {
			in.Team = &t
		}
	}
	schedule := p.Doc.Schedule
	if !x.Organiser() {
		schedule = publicSchedule(schedule)
	}
	ts, err := tracks(ctx, h.a.DB, x.Event.ID)
	if err != nil {
		return nil, err
	}
	l := look(x.Event, p)
	return map[string]any{"sponsors": p.Doc.Sponsors, "faq": p.Doc.FAQ, "schedule": schedule, "fixed_schedule": fixedSchedule(in),
		"tracks": ts, "website_mode": p.WebsiteMode,
		"look": map[string]any{"theme": l.Theme, "accent_color": l.AccentColor, "color": l.Color, "has_icon": l.HasIcon,
			"icon_url": IconURL(h.a, x.Event.Slug, l.IconVersion)}}, nil
}

func (h *handler) getContent(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	out, err := h.contentView(r.Context(), x)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

func (h *handler) putContent(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Sponsors *[]Sponsor      `json:"sponsors"`
		FAQ      *[]FAQ          `json:"faq"`
		Schedule *[]ScheduleItem `json:"schedule"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	err = h.change(ctx, x.Event.ID, func(tx *sql.Tx, ev core.Event) error {
		p, err := read(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		d := p.Doc // a part not sent stays as it is
		if in.Sponsors != nil {
			d.Sponsors = *in.Sponsors
		}
		if in.FAQ != nil {
			d.FAQ = *in.FAQ
		}
		if in.Schedule != nil {
			d.Schedule = *in.Schedule
		}
		if d, err = cleanDoc(d, ev.TimeZone); err != nil {
			return err
		}
		return saveDoc(ctx, tx, ev.ID, d)
	})
	if err != nil {
		return err
	}
	out, err := h.contentView(ctx, x)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// The website: the built-in page, or the organisers' own site (the event
// team's site named by the event's slug, published with the platform's
// publishing) at the same address.

func (h *handler) websiteView(ctx context.Context, ev core.Event) (map[string]any, error) {
	p, err := read(ctx, h.a.DB, ev.ID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"mode": p.WebsiteMode, "has_custom_page": false, "versions": []any{},
		"url": core.EventURL(h.a, ev.Slug), "builtin_url": core.Origin(h.a) + "/e/" + ev.Slug, "site": ev.Slug, "owner": ev.Slug,
		"upload_limits": "Zip up to 100 MB."}
	s, err := core.EventSite(ctx, h.a, ev)
	if err != nil || s == nil {
		return out, err
	}
	vs, err := h.a.Sites.Versions(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	history := []map[string]any{}
	for i := len(vs) - 1; i >= 0; i-- { // oldest first
		history = append(history, map[string]any{"version_number": vs[i].N, "created_at": vs[i].At})
	}
	out["has_custom_page"], out["versions"], out["active_version"] = s.LiveVersion > 0, history, s.LiveVersion
	return out, nil
}

func (h *handler) getWebsite(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false)
	if err != nil {
		return err
	}
	out, err := h.websiteView(r.Context(), x.Event)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

var errNoSite = web.Refuse(http.StatusConflict, "website_not_published", "Publish your own event site first, then switch to it.")

func (h *handler) patchWebsite(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Mode string `json:"mode"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.Mode != "builtin" && in.Mode != "custom" {
		return web.Refuse(http.StatusBadRequest, "bad_mode", "Choose builtin or custom.")
	}
	ctx := r.Context()
	err = h.change(ctx, x.Event.ID, func(tx *sql.Tx, ev core.Event) error {
		if in.Mode == "custom" {
			s, err := core.EventSite(ctx, h.a, ev)
			if err != nil {
				return err
			}
			if s == nil || s.LiveVersion == 0 {
				return errNoSite
			}
		}
		return set(ctx, tx, ev.ID, "website_mode", in.Mode)
	})
	if err != nil {
		return err
	}
	h.a.Sites.Forget("") // the event's address answers the other page now
	out, err := h.websiteView(ctx, x.Event)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// The icon: public, a lettered circle in the accent when none is set.

func (h *handler) getIcon(w http.ResponseWriter, r *http.Request) error {
	ev, err := core.EventBySlug(r.Context(), h.a.DB, r.PathValue("slug"))
	if err == nil && ev.TakenDown() {
		err = core.ErrEventNotFound
	}
	if err != nil {
		return err
	}
	typ, body, err := icon(r.Context(), h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if typ == "" || len(body) == 0 {
		p, err := read(r.Context(), h.a.DB, ev.ID)
		if err != nil {
			return err
		}
		color := Color(ev.Slug, p.AccentColor)
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="32" fill="%s"/><text x="32" y="43" text-anchor="middle" font-family="system-ui,sans-serif" font-size="35" fill="%s">%s</text></svg>`,
			color, ink(color), html.EscapeString(initial(ev.Name)))
		return nil
	}
	w.Header().Set("Content-Type", typ)
	w.Write(body)
	return nil
}

var errIcon = web.Refuse(http.StatusBadRequest, "bad_icon", "Use a PNG, JPEG or WebP image of at most 128 KB.")

// putIcon takes the image's bytes, with its type as Content-Type.
func (h *handler) putIcon(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, iconMax+1))
	if err != nil {
		return errIcon
	}
	declared := strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])
	typ := http.DetectContentType(raw)
	if len(raw) == 0 || len(raw) > iconMax || typ != declared || (typ != "image/png" && typ != "image/jpeg" && typ != "image/webp") {
		return errIcon
	}
	ctx := r.Context()
	if err := h.change(ctx, x.Event.ID, func(tx *sql.Tx, ev core.Event) error { return setIcon(ctx, tx, ev.ID, typ, raw) }); err != nil {
		return err
	}
	p, err := read(ctx, h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"icon_url": IconURL(h.a, x.Event.Slug, look(x.Event, p).IconVersion), "content_type": typ, "bytes": len(raw)})
	return nil
}

func (h *handler) deleteIcon(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	if err := h.change(ctx, x.Event.ID, func(tx *sql.Tx, ev core.Event) error { return setIcon(ctx, tx, ev.ID, "", nil) }); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"icon_url": ""})
	return nil
}

// Tracks.

func (h *handler) getTracks(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	ts, err := tracks(r.Context(), h.a.DB, x.Event.ID)
	if err == nil {
		web.JSON(w, http.StatusOK, ts)
	}
	return err
}

var errTracksLocked = web.Refuse(http.StatusConflict, "tracks_locked", "Tracks are fixed once judging starts. Move the event back to Building to change them.")

// putTracks sets the tracks in order. A team whose track goes has none
// until it picks again. Judging fixes them: judges score by track.
func (h *handler) putTracks(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Tracks []core.Track `json:"tracks"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	ts, e := hackevents.Tracks(in.Tracks)
	if e != nil {
		return refusal(e)
	}
	ctx := r.Context()
	var out []core.Track
	err = h.change(ctx, x.Event.ID, func(tx *sql.Tx, ev core.Event) error {
		if hackevents.SubmissionsClosedStage(ev.Stage) {
			return errTracksLocked
		}
		if err := replaceTracks(ctx, tx, ev.ID, ts); err != nil {
			return err
		}
		var err error
		if out, err = tracks(ctx, tx, ev.ID); err != nil {
			return err
		}
		teams, err := core.Teams(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		kept := map[string]bool{}
		for _, t := range out {
			kept[t.Slug] = true
		}
		none := ""
		for _, t := range teams {
			if t.Track != "" && !kept[t.Track] {
				if _, err := core.UpdateTeam(ctx, tx, t, core.TeamChange{Track: &none}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// initial is the first letter of a name, upper case ("?" for none).
func initial(name string) string {
	for _, c := range strings.TrimSpace(name) {
		return string(unicode.ToUpper(c))
	}
	return "?"
}
