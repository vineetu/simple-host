package core

// Placeholders for the packages not built yet: the ONE file integration
// empties. Each fact answers what an event that never set the thing has;
// each setting reads its default and refuses a change with 501 not_built;
// each hook names the owners that must subscribe; and every /v1/hack/ path
// nobody mounted answers 501 not_built. An owner's own Provide/Own/On
// replaces its placeholder at start; its builder then deletes its lines
// here. When this file holds only the package line, core.Pending() is empty
// (TestPlugs with HK3_INTEGRATION=1). Which later phase fills what:
//
//	content  (4B): Tracks, EventLook, WebsiteMode, PageReady; theme ... coc_text
//	people   (2A): SignupOf, Waiting, Answers; approval_required, applications_open, listed
//	teams    (2A): TeamRules, OpenTeams, Looking; team_size_max, team_finding; TeamJoined, MemberLeft
//	sites    (2B): TeamSiteState; TeamDeleted
//	entries  (2B): EntryOf, EntryStatuses, Judgeable, Cards
//	judging  (3A): Rubric, Standings, JudgeWorkOf, JudgingProgress, JudgingClosesAt, JudgingReady; judging_ends_at; StageChanged
//	messages (3B): Announcements, Unread; StageChanged, ApplicationDecided
//	results  (4A): PublishedOf, ResultsShown; submissions_public, gallery_open
//	account  (4C): EmailUpdates
//	every package: the 501 answer for its routes, until it mounts them

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core/rules/model"
)

// none is a placeholder fact answering the zero value (nothing set).
func none[In, Out any](f *Fact[In, Out]) {
	f.placeholder(func(context.Context, *app.App, db.Q, In) (Out, error) {
		var zero Out
		return zero, nil
	})
}

// is is a placeholder fact answering v.
func is[In, Out any](f *Fact[In, Out], v Out) {
	f.placeholder(func(context.Context, *app.App, db.Q, In) (Out, error) { return v, nil })
}

// unbuilt is a placeholder setting: it reads def, and a change is refused.
func unbuilt[T any](s *Setting[T], def T) {
	s.placeholder(nil, func(context.Context, *sql.Tx, Event, T) error {
		return web.Refuse(http.StatusNotImplemented, "not_built", "This setting is not built yet in this version of Simple Hack ("+s.Owner+").")
	}, func(context.Context, db.Q, string) (T, error) { return def, nil })
}

func init() {
	none(Tracks)
	none(EventLook)
	is(WebsiteMode, "builtin")
	none(PageReady)

	is(SignupOf, Signup{Questions: []model.SignupQuestion{}, AcceptNewPeople: true})
	none(Waiting)
	none(Answers)

	is(TeamRules, TeamRule{MaxTeamSize: 20, TeamFinding: true})
	none(OpenTeams)
	none(Looking)

	none(TeamSiteState)

	none(EntryOf)
	none(EntryStatuses)
	none(Judgeable)
	none(Cards)

	none(Rubric)
	none(Standings)
	none(JudgeWorkOf)
	none(JudgingProgress)
	none(JudgingClosesAt)
	none(JudgingReady)

	none(PublishedOf)
	none(ResultsShown)

	none(Announcements)
	none(Unread)

	is(EmailUpdates, true) // on by default (card 16)

	for _, s := range []*Setting[string]{Theme, AccentColor, Tagline, About, RulesText, Prizes, CocText} {
		unbuilt(s, "")
	}
	unbuilt(OverallPrizes, []string{})
	unbuilt(Approval, false)
	unbuilt(AcceptNewPeople, true)
	unbuilt(Listed, false)
	unbuilt(MaxTeamSize, 20)
	unbuilt(TeamFinding, true)
	unbuilt[*time.Time](JudgingCloses, nil)
	unbuilt(SubmissionsPublic, false)
	unbuilt(GalleryOpen, false)

	StageChanged.waitFor("judging", "messages")
	TeamJoined.waitFor("teams")
	TeamDeleted.waitFor("sites")
	MemberLeft.waitFor("teams")
	ApplicationDecided.waitFor("messages")

	notBuilt = func(r *Router) {
		r.Extra("core", "/v1/hack/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			web.JSON(w, http.StatusNotImplemented, map[string]string{"code": "not_built",
				"fix": "This part of Simple Hack is not built yet in this version. Try again after the next update."})
		}))
	}
}
