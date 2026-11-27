package core

import (
	"net/url"
	"strings"

	"simplehost/app"
)

// Every address Simple Hack hands out, on the program's own domain
// (app.Config.AppDomain, simple-hack.app in production). An address is never
// built from a request value.

// Origin is https://<domain>.
func Origin(a *app.App) string { return "https://" + a.Config.AppDomain }

// EventURL is the event's own address, https://<event>.<domain>/.
func EventURL(a *app.App, eventSlug string) string {
	return "https://" + eventSlug + "." + a.Config.AppDomain + "/"
}

// TeamSiteHost is a team site's one-level host name, <team>--<event>.<domain>
// (decision 2: one *.<domain> certificate serves every event).
func TeamSiteHost(a *app.App, eventSlug, teamSlug string) string {
	return teamSlug + "--" + eventSlug + "." + a.Config.AppDomain
}

// TeamSiteURL is a team site's address.
func TeamSiteURL(a *app.App, eventSlug, teamSlug string) string {
	return "https://" + TeamSiteHost(a, eventSlug, teamSlug) + "/"
}

// JoinURL and JudgeURL are an event's sign-up and judge links.
func JoinURL(a *app.App, code string) string  { return Origin(a) + "/join/" + url.PathEscape(code) }
func JudgeURL(a *app.App, code string) string { return Origin(a) + "/judge/" + url.PathEscape(code) }

// TeamLinkURL is a team's link.
func TeamLinkURL(a *app.App, code string) string { return Origin(a) + "/team/" + url.PathEscape(code) }

// EventsURL is Your events, where a co-organiser accepts an invitation (the
// accept address teams.Invite mails, card 3).
func EventsURL(a *app.App) string { return Origin(a) + "/events" }

// ManageURL is the organiser's screen of an event (section "" for its home).
func ManageURL(a *app.App, slug, section string) string {
	u := Origin(a) + "/e/" + url.PathEscape(slug) + "/manage"
	if section != "" {
		u += "?s=" + url.QueryEscape(section)
	}
	return u
}

// StopURL is where a person turns email updates off (the stop link of every
// Hack mail).
func StopURL(a *app.App) string { return Origin(a) + "/account" }

// hostLabel is the one label before the domain ("" when host is not one
// level under it).
func hostLabel(a *app.App, host string) string {
	rest, ok := strings.CutSuffix(strings.ToLower(host), "."+a.Config.AppDomain)
	if !ok || rest == "" || strings.Contains(rest, ".") {
		return ""
	}
	return rest
}
