package events

// Your events (GET /v1/hack/events): each with the caller's role, what
// waits on them and the next step, and the invitations to organise.

import (
	"context"
	"errors"
	"net/http"
	"time"

	"simplehost/access/teams"
	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// GET /v1/hack/events: the caller's events, newest first, each with what
// waits on them, and the co-organiser invitations waiting for their answer.
// The operator adds ?all=1 for every event.
func (h *handler) list(w http.ResponseWriter, r *http.Request) error {
	c, err := signedIn(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	all := r.URL.Query().Get("all") == "1"
	if all && !c.Operator {
		return web.Refuse(http.StatusForbidden, "operator_only", "Only the operator lists every event.")
	}
	var evs []core.Event
	if all {
		evs, err = core.AllEvents(ctx, h.a.DB)
	} else {
		evs, err = core.EventsOf(ctx, h.a, h.a.DB, c.ID)
	}
	if err != nil {
		return err
	}
	rows := []map[string]any{}
	for _, ev := range evs {
		x := core.Access{Event: ev, PersonID: c.ID, Email: c.Email, Operator: c.Operator}
		if x.Role, x.Member, err = h.role(ctx, ev, c); err != nil {
			return err
		}
		if ev.Stage == core.Draft && x.Role != core.Organiser {
			continue
		}
		row, err := h.row(ctx, x, all)
		if err != nil {
			return err
		}
		rows = append(rows, row)
	}
	invites := []map[string]any{}
	open, err := teams.Pending(ctx, h.a.DB, c.Email)
	if err != nil {
		return err
	}
	for _, v := range open {
		ev, err := core.EventByID(ctx, h.a.DB, v.TeamID)
		if errors.Is(err, core.ErrEventNotFound) {
			continue // an invitation to a team that is not an event
		}
		if err != nil {
			return err
		}
		if ev.Ended() || ev.TakenDown() {
			continue
		}
		invites = append(invites, map[string]any{"id": v.ID, "sent_at": v.Sent.UTC().Format(time.RFC3339), "event": ev.Slug, "title": ev.Name})
	}
	web.JSON(w, http.StatusOK, map[string]any{"events": rows, "invitations": invites})
	return nil
}

// role is the person's role in the event ("" for none); the operator is an
// organiser on every event.
func (h *handler) role(ctx context.Context, ev core.Event, c web.Caller) (string, core.Member, error) {
	org, err := core.IsOrganiser(ctx, h.a.DB, ev.ID, c.ID)
	if err != nil || org || c.Operator {
		return core.Organiser, core.Member{}, err
	}
	m, err := core.MemberOf(ctx, h.a.DB, ev.ID, c.ID)
	if errors.Is(err, core.ErrNotMember) {
		return "", m, nil
	}
	return m.Role, m, err
}

// row is one event of the list.
func (h *handler) row(ctx context.Context, x core.Access, all bool) (map[string]any, error) {
	ev := x.Event
	l, err := core.EventLook.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return nil, err
	}
	needs, err := h.needs(ctx, x)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"slug": ev.Slug, "title": ev.Name, "stage": ev.Stage, "role": x.Role, "url": core.EventURL(h.a, ev.Slug),
		"icon_url": iconURL(h.a, ev.Slug, l), "color": l.Color, "accent_color": l.AccentColor, "time_zone": ev.TimeZone,
		"submission_deadline": stamp(ev.Deadline), "starts_at": stamp(ev.StartsAt), "ends_at": stamp(ev.EndsAt), "taken_down": ev.TakenDown(), "ended_at": nil,
		"needs_you": needs, "can": can(x)}
	if ev.Ended() {
		out["ended_at"] = ev.StageChangedAt.UTC().Format(time.RFC3339)
	}
	if x.Role == core.Participant {
		out["approval_status"] = approval(x.Member.Status)
		if ev.Stage == core.Building && x.Member.In() {
			t, err := core.TeamOf(ctx, h.a.DB, ev.ID, x.PersonID)
			if err == nil {
				out["team"] = map[string]any{"frozen": t.Closed(ev, core.Now())}
			} else if !errors.Is(err, core.ErrTeamNotFound) {
				return nil, err
			}
		}
	}
	if all {
		if err := h.operatorFields(ctx, ev, out); err != nil {
			return nil, err
		}
	}
	if x.Organiser() && !ev.TakenDown() && !ev.Ended() {
		f, err := readFacts(ctx, h.a, h.a.DB, ev)
		if err != nil {
			return nil, err
		}
		if next := organiserList(f, false).Next; next != nil {
			out["next_step"] = next.Label
		}
	}
	return out, nil
}

// iconURL is the event icon's address (content serves it).
func iconURL(a *app.App, slug string, l core.Look) string {
	u := core.Origin(a) + "/v1/hack/events/" + slug + "/icon"
	if l.IconVersion != "" {
		u += "?v=" + l.IconVersion
	}
	return u
}

func approval(status string) string {
	switch status {
	case core.StatusWaiting:
		return "pending"
	case core.StatusTurnedDown:
		return "rejected"
	}
	return "approved"
}

func can(x core.Access) map[string]bool {
	return map[string]bool{"manage": x.Organiser(), "judge": x.Role == core.Judge, "take_part": x.Role == core.Participant && x.Member.In()}
}

// needs is what waits on the person in the event: their news, and for an
// organiser the people waiting, for a judge the teams left to score, for a
// participant the messages not read.
func (h *handler) needs(ctx context.Context, x core.Access) ([]map[string]any, error) {
	ev, a := x.Event, h.a
	out := []map[string]any{}
	news, err := core.Unseen(ctx, a.DB, ev.ID, x.PersonID)
	if err != nil {
		return nil, err
	}
	for _, n := range news {
		item := map[string]any{"id": n.ID, "kind": "news", "text": n.Text, "dismissable": true}
		if n.Kind == "announcement" {
			// The announcement and its notices share the posting transaction's timestamp.
			item["announcement_at"] = n.At.UTC()
		}
		if x.Organiser() && n.Kind == "team_message" {
			item["section"] = "teams"
			if n.Team != "" {
				item["section"], item["team"], item["anchor"] = "team", n.Team, "messages"
			}
		}
		out = append(out, item)
	}
	switch {
	case x.Organiser():
		n, err := core.Waiting.Get(ctx, a, a.DB, ev.ID)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, map[string]any{"kind": "application_new", "section": "people", "count": n,
				"text": plural(n, "person is", "people are") + " waiting for you to let them in."})
		}
	case x.Role == core.Judge && x.Member.In() && ev.Stage == core.Judging:
		work, err := core.JudgeWorkOf.Get(ctx, a, a.DB, core.EventPerson{EventID: ev.ID, PersonID: x.PersonID})
		if err != nil {
			return nil, err
		}
		if work.Left > 0 {
			out = append(out, map[string]any{"kind": "scores", "section": "queue", "count": work.Left,
				"text": plural(work.Left, "team is", "teams are") + " left for you to score."})
		}
	case x.Role == core.Participant && x.Member.In():
		person := core.EventPerson{EventID: ev.ID, PersonID: x.PersonID}
		n, err := core.PendingRequests.Get(ctx, a, a.DB, person)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, map[string]any{"kind": "join_request", "section": "team", "count": n,
				"text": plural(n, "person asked", "people asked") + " to join your team."})
		}
		n, err = core.Unread.Get(ctx, a, a.DB, person)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, map[string]any{"kind": "unread", "section": "announcements", "count": n,
				"text": plural(n, "message", "messages") + " from the organisers to read."})
		}
	}
	return out, nil
}

// operatorFields adds the associations and restrictions only the operator's all=1 list needs.
func (h *handler) operatorFields(ctx context.Context, ev core.Event, row map[string]any) error {
	q := h.a.DB
	org, err := core.Organisers(ctx, q, ev.ID)
	if err != nil {
		return err
	}
	mode, err := core.WebsiteMode.Get(ctx, h.a, q, ev.ID)
	if err != nil {
		return err
	}
	row["id"], row["organiser_ids"], row["website_mode"], row["taken_down_reason"] = ev.ID, org, mode, ev.TakenDownReason
	for role, field := range map[string]string{core.Participant: "participants", core.Judge: "judges"} {
		members, err := core.Members(ctx, q, ev.ID, role)
		if err != nil {
			return err
		}
		row[field], _ = admitted(members, nil)
	}
	ts, err := core.Teams(ctx, q, ev.ID)
	if err != nil {
		return err
	}
	sites := make([]map[string]any, 0, len(ts))
	for _, t := range ts {
		sites = append(sites, map[string]any{"id": t.ID, "slug": t.Slug, "name": t.Name,
			"url": core.TeamSiteURL(h.a, ev.Slug, t.Slug), "taken_down": t.SiteTakenDownAt.Valid, "taken_down_reason": t.SiteTakenDownReason})
	}
	row["teams"] = sites
	return nil
}
