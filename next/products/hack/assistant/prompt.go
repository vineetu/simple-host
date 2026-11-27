package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// The prompt: the rules, where the organiser is asking from, the organiser
// places and what each screen, setting and action does (the navigation map
// and its help, core/rules), and this event's own facts and settings. The
// model is told to answer only from these. Nothing secret is in it: no
// links, codes or emails.

const rules = `You help an organiser run this one event in Simple Hack. Answer questions about what any organiser setting, option or action means and does, where it is, how to do something, and what happens if they do it.
Answer in one to three short lines unless they ask for more detail, and always end with a link to the most relevant place.
Use only the facts below. KNOWLEDGE explains every organiser screen, setting, option and action; EVENT is this event's own values; CURRENT SCREEN is where the organiser is asking from. For a yes-or-no question, start your answer with "Yes" or "No".
If the facts don't answer the question, say "I'm not sure" and link the closest place. Never guess, and never fill a gap with what other apps usually do.
You cannot change anything in Simple Hack, so never say you changed or will change something; to act, link where the organiser does it themselves.
Links: copy a whole markdown link exactly as it appears in PLACES or KNOWLEDGE. The href always starts with /e/; never add a domain, a space or a second slash.
Do not use headings.`

// asking is the organiser's question context.
type asking struct {
	Event       core.Event
	Person      string
	Screen, Tab string
}

func prompt(ctx context.Context, a *app.App, in asking, now time.Time) (string, error) {
	event, err := eventFacts(ctx, a, in.Event)
	if err != nil {
		return "", err
	}
	work, err := core.JudgeWorkOf.Get(ctx, a, a.DB, core.EventPerson{EventID: in.Event.ID, PersonID: in.Person})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(rules)
	nav := hackevents.Navigation()
	if s := screenLabel(nav, in.Screen, in.Tab); s != "" {
		b.WriteString("\n\nCURRENT SCREEN: " + s + "\n")
	}
	b.WriteString("\n\nPLACES:\n" + places(nav, in.Event.Slug, len(work.Teams) > 0 || work.Scored > 0))
	b.WriteString("\nKNOWLEDGE:\n" + knowledge(in.Event.Slug))
	b.WriteString("\nEVENT:\n" + event)
	fmt.Fprintf(&b, "\nNow: %s\n", now.UTC().Format(time.RFC3339))
	return b.String(), nil
}

// eventFacts is the event's own facts and every setting's value (as PATCH E
// names them), one line each.
func eventFacts(ctx context.Context, a *app.App, ev core.Event) (string, error) {
	values, err := core.SettingValues(ctx, a.DB, ev.ID)
	if err != nil {
		return "", err
	}
	at := func(t time.Time) string {
		loc, err := time.LoadLocation(ev.TimeZone)
		if err != nil || ev.TimeZone == "" {
			loc = time.UTC
		}
		return t.In(loc).Format("2 January 2006, 15:04") + " (" + loc.String() + ")"
	}
	lines := []string{"name: " + ev.Name, "stage: " + ev.Stage, "time zone: " + ev.TimeZone}
	for label, t := range map[string]struct {
		ok bool
		at time.Time
	}{"starts": {ev.StartsAt.Valid, ev.StartsAt.Time}, "ends": {ev.EndsAt.Valid, ev.EndsAt.Time}, "entries close": {ev.Deadline.Valid, ev.Deadline.Time}} {
		if t.ok {
			lines = append(lines, label+": "+at(t.at))
		} else {
			lines = append(lines, label+": not set")
		}
	}
	for field, v := range values {
		b, _ := json.Marshal(v)
		lines = append(lines, field+": "+capText(string(b), 2000))
	}
	sort.Strings(lines[3:])
	return "- " + strings.Join(lines, "\n- ") + "\n", nil
}

func capText(s string, n int) string {
	if len(s) > n {
		return s[:n] + "...(truncated)"
	}
	return s
}

// places is every organiser place (and judge place, for an organiser who
// judges) as a markdown link.
func places(nav hackevents.NavigationMap, slug string, canJudge bool) string {
	var b strings.Builder
	seen := map[string]bool{}
	for _, t := range nav.Targets {
		if t.Role != core.Organiser && !(canJudge && t.Role == core.Judge) {
			continue
		}
		href := strings.ReplaceAll(t.HrefPattern, "{slug}", url.PathEscape(slug))
		if href == "" || strings.Contains(href, "{") || seen[t.Label+"\x00"+href] {
			continue
		}
		seen[t.Label+"\x00"+href] = true
		fmt.Fprintf(&b, "- [%s](%s)\n", t.Label, href)
	}
	return b.String()
}

// knowledge is the help text of every record, with its link for slug.
func knowledge(slug string) string {
	const sentinel = "zzassistantslugzz"
	var b strings.Builder
	for _, r := range hackevents.NavigationHelp().Records {
		href := ""
		if link, err := hackevents.Resolve(r.Target, sentinel, nil); err == nil && !strings.Contains(link.Href, "{") {
			href = link.Href
		}
		b.WriteString(r.HelpText(href) + "\n")
	}
	return strings.ReplaceAll(b.String(), sentinel, url.PathEscape(slug))
}

// screenLabel names the organiser screen (and tab) asked from; "" when the
// navigation map does not know it.
func screenLabel(nav hackevents.NavigationMap, screen, tab string) string {
	screen, tab = strings.TrimSpace(screen), strings.TrimSpace(tab)
	label := ""
	if screen != "" {
		for _, t := range nav.Targets {
			if t.Role == core.Organiser && t.Kind == "screen" && t.Screen == screen && t.Label != "" {
				label = t.Label
				break
			}
		}
		if label == "" {
			for _, s := range nav.Screens {
				if s.Role == core.Organiser && s.ID == screen {
					label = s.Section
					break
				}
			}
		}
	}
	switch {
	case label == "" || tab == "":
		return label
	case screen == "organiser-settings":
		for _, st := range nav.Resolution.SettingsTabs {
			if st.ID == tab {
				return label + " > " + st.Label
			}
		}
		return label
	case !plainTab(tab):
		return label
	}
	return label + " (tab " + tab + ")"
}

// plainTab: short lower-case letters, digits, dashes and underscores, safe
// to echo into the prompt.
func plainTab(tab string) bool {
	if utf8.RuneCountInString(tab) > 40 {
		return false
	}
	for _, r := range tab {
		if !(r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
