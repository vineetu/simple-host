package web

import (
	"context"
	"html/template"
	"log"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// Find a hackathon (/directory, decision 5): a page the server writes on
// every request, so search engines can read it. The October rules, as the
// design gate found them: only events whose organisers listed them appear
// (listing is opt-in, off by default), never one in Draft or Ended or taken
// down; Apply shows only while the event takes sign-ups, and leads to the
// app's Apply screen, where every application waits for an organiser
// (people's E/apply enforces both).

// listing is a listed event with its sign-up settings.
type listing struct {
	Event  core.Event
	Signup core.Signup
}

// listed is every event the directory shows, newest first.
func listed(ctx context.Context, a *app.App) ([]listing, error) {
	all, err := core.AllEvents(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	var out []listing
	for _, ev := range all {
		if ev.Stage == core.Draft || ev.Ended() || ev.TakenDown() {
			continue
		}
		s, err := core.SignupOf.Get(ctx, a, a.DB, ev.ID)
		if err != nil {
			return nil, err
		}
		if s.Listed {
			out = append(out, listing{ev, s})
		}
	}
	return out, nil
}

type dirRow struct {
	Name, URL, Sub, Apply string
	Initials, Color, Ink  string
}

type dirGroup struct {
	ID, Title string
	Rows      []dirRow
}

var directoryPage = template.Must(template.New("directory").Parse(string(read(static, "static/pages/directory.html"))))

func mountDirectory(a *app.App, r *core.Router) {
	r.Extra("web", "GET /directory", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		events, err := listed(ctx, a)
		groups := []dirGroup{{ID: "now", Title: "Happening now"}, {ID: "upcoming", Title: "Upcoming"}, {ID: "past", Title: "Past"}}
		now := core.Now()
		for _, l := range events {
			if err != nil {
				break
			}
			ev := l.Event
			var tagline string
			var look core.Look
			if tagline, err = core.Tagline.Get(ctx, a.DB, ev.ID); err != nil {
				break
			}
			if look, err = core.EventLook.Get(ctx, a, a.DB, ev.ID); err != nil {
				break
			}
			row := dirRow{Name: ev.Name, URL: core.EventURL(a, ev.Slug), Initials: initials(ev.Name), Color: colour(look.Color)}
			row.Ink = "#fff"
			if 1.05/(luminance(row.Color)+0.05) < 4.5 {
				row.Ink = "#000"
			}
			stage := map[string]string{core.Open: "Sign-up closed", core.Building: "Building", core.Judging: "Judging", core.Results: "Results"}[ev.Stage]
			if hackevents.ApplicationsOpenNow(l.Signup.AcceptNewPeople, l.Signup.Listed, ev.Stage, ev.TakenDown()) {
				row.Apply = "/e/" + url.PathEscape(ev.Slug) + "/apply"
				if ev.Stage == core.Open {
					stage = "Sign-up open"
				}
			}
			row.Sub = strings.Join(nonEmpty(tagline, dates(ev), stage), " · ")
			for i, g := range groups {
				if g.ID == hackevents.DirectoryGroup(ev.Stage, ev.EndsAt, ev.TimeZone, ev.StartsAt, now) {
					groups[i].Rows = append(groups[i].Rows, row)
				}
			}
		}
		if err != nil {
			log.Printf("hack: directory: %v", err)
			messagePage(w, req, http.StatusInternalServerError, "Something broke on our side", "Try again in a minute.", "/", "Go to Simple Hack")
			return
		}
		groups = slices.DeleteFunc(groups, func(g dirGroup) bool { return len(g.Rows) == 0 })
		policy(w)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := directoryPage.Execute(w, map[string]any{"Groups": groups, "Account": accountLinks(signedIn(req))}); err != nil {
			log.Printf("hack: directory page: %v", err)
		}
	}))
}

func nonEmpty(s ...string) []string {
	var out []string
	for _, x := range s {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// initials is up to two letters or digits, one from each of the first words
// that have one ("?" for none).
func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		for _, c := range w {
			if unicode.IsLetter(c) || unicode.IsDigit(c) {
				out = append(out, unicode.ToUpper(c))
				break
			}
		}
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}

// colour is the event's accent as #rrggbb, the default red when it has none.
func colour(c string) string {
	if len(c) == 7 && c[0] == '#' {
		if _, err := strconv.ParseUint(c[1:], 16, 32); err == nil {
			return c
		}
	}
	return "#d15d48"
}

// luminance is the colour's relative luminance, so the initials are dark on
// a light mark and white on a dark one.
func luminance(hex string) float64 {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	f := func(v uint64) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(n>>16&255) + 0.7152*f(n>>8&255) + 0.0722*f(n&255)
}

// dates is the event's days in its time zone: "2 Jan 2026", "2–4 Jan 2026",
// or "30 Jan 2026 – 2 Feb 2026" ("" with neither date).
func dates(ev core.Event) string {
	loc, err := time.LoadLocation(ev.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	day := func(t time.Time) string { return t.Format("2 Jan 2006") }
	switch {
	case !ev.StartsAt.Valid && !ev.EndsAt.Valid:
		return ""
	case !ev.EndsAt.Valid:
		return day(ev.StartsAt.Time.In(loc))
	case !ev.StartsAt.Valid:
		return day(ev.EndsAt.Time.In(loc))
	}
	a, b := ev.StartsAt.Time.In(loc), ev.EndsAt.Time.In(loc)
	switch {
	case a.Year() == b.Year() && a.YearDay() == b.YearDay():
		return day(a)
	case a.Year() == b.Year() && a.Month() == b.Month():
		return strconv.Itoa(a.Day()) + "–" + day(b)
	}
	return day(a) + " – " + day(b)
}
