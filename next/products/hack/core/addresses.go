package core

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	sites "simplehost/sites/core"
)

// The three platform address hooks (HK3 SPEC b1 sites, a3), set by
// hack.Mount. Only an event's and a team's sites exist on Simple Hack:
//
//   - <event>.<domain> is the event's page (a product page), or the
//     organisers' own site when the website mode is custom and it is live;
//   - <team>--<event>.<domain> is the team's site;
//   - nothing else under the domain exists.
//
// The event's own site is a platform site of the event team named by the
// event's slug; a team's site is a platform site of the team named by the
// team's slug.

// Places answers the hosts under the domain. A taken-down event, or a team
// site an organiser took down, answers "taken down". While the event is a
// Draft its sites (the custom site and team sites) open only to their own
// people signed in: organisers on the event's site, teammates on theirs.
func Places(a *app.App) func(ctx context.Context, host string) (sites.Place, bool, error) {
	return func(ctx context.Context, host string) (sites.Place, bool, error) {
		label := hostLabel(a, host)
		if label == "" {
			return sites.Place{}, false, nil
		}
		if team, event, ok := strings.Cut(label, "--"); ok {
			ev, t, err := eventTeam(ctx, a.DB, event, team)
			if err != nil {
				return sites.Place{}, false, ignoreMissing(err)
			}
			s, err := site(ctx, a, t.ID, t.Slug)
			if err != nil || s == nil {
				return sites.Place{}, false, err
			}
			s.TakenDown = s.TakenDown || ev.TakenDown() || t.SiteTakenDownAt.Valid
			return sites.Place{Site: draftPrivate(ev, s), RouteOwner: ev.Slug}, true, nil
		}
		ev, err := EventBySlug(ctx, a.DB, label)
		if err != nil {
			return sites.Place{}, false, ignoreMissing(err)
		}
		mode, err := WebsiteMode.Get(ctx, a, a.DB, ev.ID)
		if err != nil {
			return sites.Place{}, false, err
		}
		if mode == "custom" {
			s, err := site(ctx, a, ev.ID, ev.Slug)
			if err != nil {
				return sites.Place{}, false, err
			}
			if s != nil && s.LiveVersion > 0 {
				s.TakenDown = s.TakenDown || ev.TakenDown()
				return sites.Place{Site: draftPrivate(ev, s), RouteOwner: ev.Slug}, true, nil
			}
		}
		return sites.Place{Product: true}, true, nil
	}
}

// draftPrivate keeps a Draft event's site to the people of its owner (the
// platform's "viewers" access, with nobody listed), like the event's own
// page, which a Draft does not show.
func draftPrivate(ev Event, s *sites.Site) *sites.Site {
	if ev.Stage == Draft {
		s.Access = "viewers"
	}
	return s
}

// The site refusals of Resolve.
var (
	errNoPersonalSites = web.Refuse(http.StatusForbidden, "not_an_event_site",
		"Sites here belong to an event or a team. Name the event with ?owner=<event>, and use your team's name as the site.")
	errNotYourSite  = web.Refuse(http.StatusForbidden, "not_your_team_site", "You can change only your own team's site. Check the team's name.")
	errReadOnly     = web.Refuse(http.StatusForbidden, "organiser_read_only", "Organisers read team sites but do not change them. Take a site down, or give the team more time.")
	errNotYetOpen   = web.Refuse(http.StatusConflict, "publishing_not_open", "Team sites open when the event starts Building.")
	errSiteFrozen   = web.Refuse(http.StatusConflict, "site_frozen", "Your team's site stopped taking changes at its deadline. Ask the organisers for more time.")
	errSiteTakenDwn = web.Refuse(http.StatusGone, "site_taken_down", "The organisers took this site down. Ask them why in your team's messages.")
)

// Resolve is the site a platform route's {site} and ?owner= mean, after
// Hack's checks. ?owner= names the event; with no event, nothing is found,
// and a person's own sites (no ?owner=, or a person's handle or id as
// owner) are refused, on the create path too. Organisers manage the event's
// own site until it has Ended, and read team sites; a teammate manages
// their team's site until the team is closed (its deadline, or Judging),
// and after that every change is refused: publish, roll back, offline,
// access, delete, address. A site not made yet comes back without an ID
// for its creation, when the caller may make it. Every answer is a fresh
// site value read now (Manage trusts its Managed).
func Resolve(a *app.App) func(r *http.Request, name, owner string, write bool) (*sites.Site, error) {
	return func(r *http.Request, name, owner string, write bool) (*sites.Site, error) {
		ctx, c := r.Context(), web.CallerOf(r)
		if c.ID == "" || c.Visitor() {
			return nil, ErrSignIn
		}
		if owner == "" {
			return nil, errNoPersonalSites
		}
		ev, err := EventBySlug(ctx, a.DB, owner)
		if errors.Is(err, ErrEventNotFound) {
			return nil, errNoPersonalSites
		}
		if err != nil {
			return nil, err
		}
		org, err := IsOrganiser(ctx, a.DB, ev.ID, c.ID)
		if err != nil {
			return nil, err
		}
		org = org || c.Operator
		name = strings.ToLower(name)
		if org && name == ev.Slug {
			if write && ev.TakenDown() && !c.Operator {
				return nil, ErrTakenDown
			}
			if write && ev.Ended() {
				return nil, ErrEnded
			}
			return found(ctx, a, ev.ID, ev.Slug, ev.Slug, true, write)
		}
		t, err := TeamBySlug(ctx, a.DB, ev.ID, name)
		if errors.Is(err, ErrTeamNotFound) {
			return nil, errNotYourSite
		}
		if err != nil {
			return nil, err
		}
		if org {
			if write {
				return nil, errReadOnly
			}
			return found(ctx, a, t.ID, t.Slug, ev.Slug, false, false)
		}
		mine, err := TeamOf(ctx, a.DB, ev.ID, c.ID)
		if errors.Is(err, ErrTeamNotFound) || err == nil && mine.ID != t.ID {
			return nil, errNotYourSite
		}
		if err != nil {
			return nil, err
		}
		if write {
			switch {
			case ev.TakenDown():
				return nil, ErrTakenDown
			case t.SiteTakenDownAt.Valid:
				return nil, errSiteTakenDwn
			case ev.Stage == Draft || ev.Stage == Open:
				return nil, errNotYetOpen
			case t.Closed(ev, Now()):
				return nil, errSiteFrozen
			}
		}
		s, err := found(ctx, a, t.ID, t.Slug, ev.Slug, true, write)
		if err == nil && write && s.ID != "" {
			err = lockSite(ctx, a, a.DB, ev, t, s)
		}
		return s, err
	}
}

// Address is a Hack site's address: the event's own site at
// https://<event>.<domain>/, a team's at https://<team>--<event>.<domain>/
// ("" for a site Simple Hack does not name).
func Address(a *app.App) func(s *sites.Site) string {
	return func(s *sites.Site) string {
		ctx := context.Background()
		if ev, err := EventByID(ctx, a.DB, s.OwnerID); err == nil {
			if s.Name == ev.Slug {
				return EventURL(a, ev.Slug)
			}
			return ""
		}
		t, err := TeamByID(ctx, a.DB, s.OwnerID)
		if err != nil || t.Slug != s.Name {
			return ""
		}
		ev, err := EventByID(ctx, a.DB, t.EventID)
		if err != nil {
			return ""
		}
		return TeamSiteURL(a, ev.Slug, t.Slug)
	}
}

// TeamSite is the team's site, nil when it has none yet.
func TeamSite(ctx context.Context, a *app.App, t Team) (*sites.Site, error) {
	return site(ctx, a, t.ID, t.Slug)
}

// EventSite is the organisers' own site of the event, nil when none yet.
func EventSite(ctx context.Context, a *app.App, ev Event) (*sites.Site, error) {
	return site(ctx, a, ev.ID, ev.Slug)
}

// found is the owner's site named name with Managed as given, read now; one
// not made yet comes back without an ID for its creation when the caller
// may make it (create and managed), else not found.
func found(ctx context.Context, a *app.App, ownerID, name, routeOwner string, managed, create bool) (*sites.Site, error) {
	s, err := site(ctx, a, ownerID, name)
	switch {
	case err != nil:
		return nil, err
	case s != nil:
		s.Managed = managed
		s.OwnerHandle = routeOwner
		return s, nil
	case create && managed:
		return &sites.Site{OwnerID: ownerID, OwnerHandle: routeOwner, Name: name, Managed: true}, nil
	}
	return nil, web.NotFound
}

func site(ctx context.Context, a *app.App, ownerID, name string) (*sites.Site, error) {
	s, err := a.Sites.Get(ctx, ownerID, name)
	if errors.Is(err, web.NotFound) {
		return nil, nil
	}
	return s, err
}

func eventTeam(ctx context.Context, q db.Q, eventSlug, teamSlug string) (Event, Team, error) {
	ev, err := EventBySlug(ctx, q, eventSlug)
	if err != nil {
		return ev, Team{}, err
	}
	t, err := TeamBySlug(ctx, q, ev.ID, teamSlug)
	return ev, t, err
}

func ignoreMissing(err error) error {
	if errors.Is(err, ErrEventNotFound) || errors.Is(err, ErrTeamNotFound) {
		return nil
	}
	return err
}

// The publishing lock of team sites (decision 1): a team site's
// publish_closed_at is in step with the stage and the team's deadline, so
// the platform itself refuses a new version or a rollback once it passes.
// Before Building it is closed now; in Building it is the team's deadline
// (none: open); from Judging on it is closed (R2). Saved data never locks.
// Core keeps it in step on every stage move and moved deadline (its own
// subscribers in plugs.go), and Resolve applies it to a site made since.

// lockAt is when the team's site closes (zero: open).
func lockAt(ev Event, t Team, now time.Time) time.Time {
	d := t.Deadline(ev)
	switch {
	case ev.Stage == Building && d.Valid:
		return d.Time
	case ev.Stage == Building:
		return time.Time{}
	case d.Valid && d.Time.Before(now):
		return d.Time
	}
	return now
}

func lockSite(ctx context.Context, a *app.App, q db.Q, ev Event, t Team, s *sites.Site) error {
	at := lockAt(ev, t, Now())
	if s.PublishClosed.Equal(at) || !at.IsZero() && !s.PublishClosed.IsZero() && !Now().Before(at) && !Now().Before(s.PublishClosed) {
		return nil // already in step (both closed counts as in step)
	}
	if err := a.Sites.ClosePublishing(ctx, q, s, at); err != nil {
		return err
	}
	a.Sites.Forget(s.OwnerID, s.ID)
	return nil
}

// SyncPublishLock puts every team site of the event in step with its lock.
// Never call it yourself: emit StageChanged or DeadlineMoved.
func SyncPublishLock(ctx context.Context, a *app.App, q db.Q, ev Event, only *Team) error {
	ts := []Team{}
	if only != nil {
		ts = append(ts, *only)
	} else {
		var err error
		if ts, err = Teams(ctx, q, ev.ID); err != nil {
			return err
		}
	}
	for _, t := range ts {
		s, err := TeamSite(ctx, a, t)
		if err != nil {
			return err
		}
		if s != nil {
			if err := lockSite(ctx, a, q, ev, t, s); err != nil {
				return err
			}
		}
	}
	return nil
}
