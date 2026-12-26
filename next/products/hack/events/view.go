package events

// GET E: the event as every screen reads it, for each role at each stage:
// the event's own facts with every package's settings, the caller's role
// and what they may do, their own state (sign-up, team), what waits on
// them, and their next step and checklist (next.go). Organisers also get
// the links and counts Overview shows.

import (
	"context"
	"errors"
	"slices"
	"time"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/hackevents"
)

func (h *handler) view(ctx context.Context, x core.Access) (map[string]any, error) {
	a, ev := h.a, x.Event
	q := a.DB
	event, err := core.SettingValues(ctx, q, ev.ID)
	if err != nil {
		return nil, err
	}
	l, err := core.EventLook.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	ts, err := core.Tracks.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	pub, err := core.PublishedOf.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	as, err := core.Announcements.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	times := []string{}
	for _, an := range as {
		times = append(times, an.At.UTC().Format(time.RFC3339))
	}
	var published, locked any
	if pub.Done {
		published = pub.At.UTC().Format(time.RFC3339)
	}
	if at(ev.Stage) >= at(core.Results) {
		locked = ev.StageChangedAt.UTC().Format(time.RFC3339) // scores lock at Results
	}
	for k, v := range map[string]any{
		"slug": ev.Slug, "title": ev.Name, "stage": ev.Stage, "time_zone": ev.TimeZone,
		"starts_at": stamp(ev.StartsAt), "ends_at": stamp(ev.EndsAt), "submission_deadline": stamp(ev.Deadline),
		"stage_changed_at": ev.StageChangedAt.UTC().Format(time.RFC3339),
		"url":              core.EventURL(a, ev.Slug), "icon_url": iconURL(a, ev.Slug, l), "has_icon": l.HasIcon, "icon_media_type": l.IconType, "color": l.Color,
		"taken_down": ev.TakenDown(), "results_published": pub.Done, "results_published_at": published,
		"scoring_open": ev.Stage == core.Judging && !ev.TakenDown(), "judging_locked_at": locked,
		"announcement_times": times, "tracks": ts, "stages_offered": offered(ev),
	} {
		event[k] = v
	}
	if x.Organiser() {
		event["taken_down_reason"] = ev.TakenDownReason
	}
	needs, err := h.needs(ctx, x)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"event": event, "role": x.Role, "can": can(x), "needs_you": needs}
	if x.Operator {
		org, err := core.IsOrganiser(ctx, q, ev.ID, x.PersonID)
		if err != nil {
			return nil, err
		}
		out["admin_view"] = !org
	}
	switch {
	case x.Organiser():
		err = h.organiserView(ctx, x, out)
	case x.Role == core.Judge:
		err = h.judgeView(ctx, x, out)
	default:
		err = h.participantView(ctx, x, out)
	}
	return out, err
}

// offered is the stages the event may move to now, with its own: one step
// either way, until it has Ended.
func offered(ev core.Event) []string {
	i := at(ev.Stage)
	out := []string{ev.Stage}
	if ev.Ended() {
		return out
	}
	if i > 0 {
		out = append(out, hackevents.Stages[i-1])
	}
	if i+1 < len(hackevents.Stages) {
		out = append(out, hackevents.Stages[i+1])
	}
	return out
}

func (h *handler) organiserView(ctx context.Context, x core.Access, out map[string]any) error {
	a, ev := h.a, x.Event
	f, err := readFacts(ctx, a, a.DB, ev)
	if err != nil {
		return err
	}
	cl := organiserList(f, ev.Deadline.Valid && !core.Now().Before(ev.Deadline.Time))
	resolve(&cl, a, ev.Slug)
	if err := cue(ctx, a, ev, cl.Next); err != nil {
		return err
	}
	su, err := core.SignupOf.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return err
	}
	teams, err := core.Teams(ctx, a.DB, ev.ID)
	if err != nil {
		return err
	}
	onTeam := map[string]bool{}
	for _, t := range teams {
		ms, err := core.TeamMembers(ctx, a.DB, t.ID)
		if err != nil {
			return err
		}
		for _, m := range ms {
			onTeam[m] = true
		}
	}
	ps, err := core.Members(ctx, a.DB, ev.ID, core.Participant)
	if err != nil {
		return err
	}
	in, alone := admitted(ps, onTeam)
	emailable, err := core.AnnouncementEmailCount.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return err
	}
	org := map[string]any{"website_site": ev.Slug, "join_url": "", "judge_url": "",
		"counts": map[string]int{"participants": in, "emailable_participants": emailable, "teams": len(teams), "judges": f.judges, "on_no_team": alone, "waiting": f.waiting}}
	if su.JoinCode != "" {
		org["join_url"] = core.JoinURL(a, su.JoinCode)
	}
	if su.JudgeCode != "" {
		org["judge_url"] = core.JudgeURL(a, su.JudgeCode)
	}
	out["organiser"], out["checklist"], out["next_step"] = org, cl, cl.Next
	return nil
}

func (h *handler) judgeView(ctx context.Context, x core.Access, out map[string]any) error {
	a, ev := h.a, x.Event
	out["me"] = map[string]any{"user_id": x.PersonID}
	if !x.Member.In() {
		return nil
	}
	rubric, err := core.Rubric.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return err
	}
	work, err := core.JudgeWorkOf.Get(ctx, a, a.DB, core.EventPerson{EventID: ev.ID, PersonID: x.PersonID})
	if err != nil {
		return err
	}
	cl := judgeList(ev, len(rubric), work)
	resolve(&cl, a, ev.Slug)
	out["checklist"], out["next_step"] = cl, cl.Next
	return nil
}

// participantView adds the participant's sign-up, team, entry progress and
// checklist. Someone waiting or turned down gets only their status.
func (h *handler) participantView(ctx context.Context, x core.Access, out map[string]any) error {
	a, ev := h.a, x.Event
	me := map[string]any{"user_id": x.PersonID, "approval_status": approval(x.Member.Status), "team": nil}
	out["me"] = me
	if !x.Member.In() {
		return nil
	}
	t, err := core.TeamOf(ctx, a.DB, ev.ID, x.PersonID)
	onTeam := err == nil
	if err != nil && !errors.Is(err, core.ErrTeamNotFound) {
		return err
	}
	var e core.Entry
	progress := map[string]any{"deadline": stamp(ev.Deadline), "event_deadline": stamp(ev.Deadline), "deadline_is_extension": false,
		"server_now": core.Now().UTC().Format(time.RFC3339)}
	if onTeam {
		site, err := core.TeamSiteState.Get(ctx, a, a.DB, t.ID)
		if err != nil {
			return err
		}
		if e, err = core.EntryOf.Get(ctx, a, a.DB, t.ID); err != nil {
			return err
		}
		now := core.Now()
		me["team"] = map[string]any{"slug": t.Slug, "name": t.Name, "track": t.Track, "deadline": stamp(t.Deadline(ev)),
			"frozen": t.Closed(ev, now) && at(ev.Stage) >= at(core.Building), "past_deadline": t.PastDeadline(ev, now),
			"site": map[string]any{"exists": site.Exists && site.LiveVersion > 0, "url": core.TeamSiteURL(a, ev.Slug, t.Slug),
				"taken_down": site.TakenDown, "reason": site.Reason}}
		progress["deadline"], progress["deadline_is_extension"] = stamp(t.Deadline(ev)), t.OwnDeadline.Valid
		progress["title"], progress["status"], progress["submitted"] = e.Title, e.Status, e.SubmittedAt.Valid
	}
	cl := participantList(ev, onTeam, e)
	resolve(&cl, a, ev.Slug)
	steps := []map[string]any{}
	next := ""
	for _, it := range cl.Items {
		id := it.ID[len("p."):]
		st := map[string]any{"id": id, "done": it.State == "done", "detail": it.Detail}
		if onTeam {
			summaryStep(st, id, e)
		}
		steps = append(steps, st)
		if next == "" && it.State != "done" {
			next = id
		}
	}
	progress["steps"], progress["next"] = steps, next
	if onTeam {
		progress["missing"] = e.Missing
	}
	out["checklist"], out["next_step"], out["progress"] = cl, cl.Next, progress
	return nil
}

// summaryStep adds what Home says about a step of the entry: for the summary
// card, the required lines filled and missing; for the evidence, what the
// rules ask for in words ("a video or a published website").
func summaryStep(st map[string]any, id string, e core.Entry) {
	switch id {
	case "summary":
		of, missing := 0, []string{}
		for _, f := range summaryFields {
			if e.Rules[f] == "required" {
				of++
			}
		}
		for _, m := range e.Missing {
			if slices.Contains(summaryFields, m) {
				missing = append(missing, m)
			}
		}
		st["of"], st["filled"], st["missing"] = of, of-len(missing), missing
	case "evidence":
		st["summary"] = hackentries.RulesSummary(e.Rules)
	}
}

// summaryFields are the summary card's lines (the rest of an entry is its
// evidence: video, site, code, screenshot).
var summaryFields = []string{"title", "tagline", "problem", "audience", "tools", "maturity", "track", "description"}

// admitted counts only people let in. Overview also needs the number still looking for a team.
func admitted(members []core.Member, onTeam map[string]bool) (in, alone int) {
	for _, m := range members {
		if m.In() {
			in++
			if !onTeam[m.PersonID] {
				alone++
			}
		}
	}
	return in, alone
}
