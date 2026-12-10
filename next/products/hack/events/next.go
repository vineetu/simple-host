package events

// The organiser's next step and checklist (card 18), worked out from the
// event every time: nothing is ticked by hand, and an item that is not
// needed is not shown. The next step is the first flow item not done:
// write the rubric, open sign-up, share the join link, start building,
// invite judges, start judging, finish judging, publish results, end the
// event. Each says in one line what its button does. Judges and
// participants get their own short list.

import (
	"context"
	"fmt"
	"strings"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/model"
)

// item is one checklist row; next is the one step the card offers.
type item struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Does       string `json:"does"` // what the button does, in one line
	State      string `json:"state"`
	Actionable bool   `json:"actionable,omitempty"`
	Optional   bool   `json:"optional,omitempty"`
	Detail     string `json:"detail,omitempty"`
	TargetID   string `json:"target_id,omitempty"`
	Link       *link  `json:"link"`
	kind       string // stage, link or publish_results
	stage      string // the stage a stage move goes to
}

type link struct {
	Href string `json:"href"`
}

// step is the next step: what Overview's card and the AI app show.
type step struct {
	Kind           string `json:"kind"` // stage, link, publish_results, none
	ItemID         string `json:"item_id,omitempty"`
	Label          string `json:"label,omitempty"`
	Does           string `json:"does,omitempty"`
	Stage          string `json:"stage,omitempty"`
	TargetID       string `json:"target_id,omitempty"`
	Link           *link  `json:"link"`
	DeadlinePassed bool   `json:"deadline_passed,omitempty"`
	// Cue is the schedule row that asks for this move now (R3), if any.
	Cue *core.Cue `json:"cue,omitempty"`
}

type checklist struct {
	Role  string `json:"role"`
	Stage string `json:"stage"`
	Items []item `json:"items"`
	Next  *step  `json:"next"`
}

func at(stage string) int { return hackevents.StageIndex(stage) }

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// facts is what the organiser's list is worked out from.
type facts struct {
	ev                         core.Event
	organiserNames             string
	ownRubric                  bool // the organisers changed the ready-made rubric
	participants               int
	judges, judgeable, waiting int
	published, accept, listed  bool
	page                       core.PageFilled
}

func readFacts(ctx context.Context, a *app.App, q db.Q, ev core.Event) (facts, error) {
	f := facts{ev: ev}
	rubric, err := core.Rubric.Get(ctx, a, q, ev.ID)
	if err != nil {
		return f, err
	}
	f.ownRubric = !sameRubric(rubric, hackentries.DefaultEventRubric())
	ps, err := core.Members(ctx, q, ev.ID, core.Participant)
	if err != nil {
		return f, err
	}
	f.participants = len(ps)
	js, err := core.Members(ctx, q, ev.ID, core.Judge)
	if err != nil {
		return f, err
	}
	for _, j := range js {
		if j.In() {
			f.judges++
		}
	}
	if f.waiting, err = core.Waiting.Get(ctx, a, q, ev.ID); err != nil {
		return f, err
	}
	jt, err := core.Judgeable.Get(ctx, a, q, ev.ID)
	if err != nil {
		return f, err
	}
	f.judgeable = len(jt)
	pub, err := core.PublishedOf.Get(ctx, a, q, ev.ID)
	if err != nil {
		return f, err
	}
	f.published = pub.Done
	su, err := core.SignupOf.Get(ctx, a, q, ev.ID)
	if err != nil {
		return f, err
	}
	f.accept, f.listed = su.AcceptNewPeople, su.Listed
	if f.organiserNames, err = core.OrganiserNames.Get(ctx, a, q, ev.ID); err != nil {
		return f, err
	}
	f.page, err = core.PageReady.Get(ctx, a, q, ev.ID)
	return f, err
}

// cue puts on the next step the schedule row that asks for its move (R3).
func cue(ctx context.Context, a *app.App, ev core.Event, s *step) error {
	if s == nil {
		return nil
	}
	move := s.Stage
	if s.Kind == "publish_results" {
		move = s.Kind
	} else if s.Kind != "stage" {
		return nil
	}
	cues, err := core.DueCues.Get(ctx, a, a.DB, ev.ID)
	if c, ok := cues[move]; ok {
		s.Cue = &c
	}
	return err
}

// organiserList is the organiser's checklist and next step.
func organiserList(f facts, deadlinePassed bool) checklist {
	ev, s := f.ev, at(f.ev.Stage)
	open := "People can join with your join link."
	if f.listed {
		open = "People can join with your join link, and sign up from the event page."
	}
	building := "Teams can publish their sites and fill in their entries. Sign-up stays open."
	if !f.accept {
		building = "Teams can publish their sites and fill in their entries. Sign-up stays closed: Accept new people is off."
	}
	judging := "Every team's site and entry stop changing, including teams with extra time. Judges can score, and teams see each other's entries."
	flow := []item{
		{ID: "o.rubric", Label: "Write the rubric", Does: "Judges score every entry against it. The event starts with a ready-made one: change it or keep it.",
			kind: "link", TargetID: "o.rubric", State: done(f.ownRubric || s >= at(core.Open))},
		{ID: "o.open", Label: "Open sign-up", Does: open, kind: "stage", stage: core.Open, State: done(s >= at(core.Open))},
		{ID: "o.share", Label: "Share the join link", Does: "Send it to the people you want to take part, for example in your WhatsApp group.",
			kind: "link", TargetID: "o.links", State: done(f.participants > 0 || s >= at(core.Judging)),
			Detail: plural(f.participants, "person has signed up", "people have signed up")},
		{ID: "o.building", Label: "Start building", Does: building, kind: "stage", stage: core.Building, State: done(s >= at(core.Building))},
		{ID: "o.judges", Label: "Invite judges", Does: "Send the judge link to each judge.", kind: "link", TargetID: "o.links",
			State: done(f.judges > 0 || s >= at(core.Results)), Detail: plural(f.judges, "judge has joined", "judges have joined")},
		{ID: "o.judging", Label: "Start judging", Does: judging, kind: "stage", stage: core.Judging, State: done(s >= at(core.Judging)),
			Detail: plural(f.judgeable, "team will be judged", "teams will be judged")},
		{ID: "o.finish", Label: "Finish judging", Does: "Scores lock. Then you publish the results.", kind: "stage", stage: core.Results,
			State: done(s >= at(core.Results))},
		{ID: "o.publish", Label: "Publish results", Does: "Teams see their results, and the event page shows them.", kind: "publish_results",
			TargetID: "o.publish", State: done(f.published)},
		{ID: "o.end", Label: "End the event", Does: "The page, results and team sites stay. Nothing can change after this.", kind: "stage",
			stage: core.Ended, State: done(ev.Ended())},
	}
	// The setup items: worth doing, but the event runs without them.
	setup := []item{
		{ID: "o.times", Label: "Set the event's dates", kind: "link", TargetID: "o.times", Optional: true, State: done(ev.StartsAt.Valid)},
		{ID: "o.about", Label: "Say what the event is about", kind: "link", TargetID: "o.about", Optional: true, State: done(f.page.About)},
		{ID: "o.deadline", Label: "Set the entry deadline", Does: "Team sites and entries stop changing then.", kind: "link", TargetID: "o.deadline",
			Optional: true, State: done(ev.Deadline.Valid || s >= at(core.Judging))},
	}
	if f.organiserNames == "" {
		setup = append(setup, item{ID: "o.name", Label: "Add your name so people see who is organising", State: "todo",
			kind: "link", TargetID: "account", Optional: true, Actionable: true})
	}
	if f.waiting > 0 {
		setup = append(setup, item{ID: "o.applications", Label: "Decide on the people waiting", kind: "link", TargetID: "o.applications",
			State: "todo", Detail: plural(f.waiting, "person is waiting", "people are waiting")})
	}
	out := checklist{Role: core.Organiser, Stage: ev.Stage, Items: append(setup, flow...)}
	if ev.TakenDown() || ev.Ended() {
		return out
	}
	for _, it := range flow {
		if it.State == "done" || it.kind == "publish_results" && s < at(core.Results) {
			continue
		}
		n := &step{Kind: it.kind, ItemID: it.ID, Label: it.Label, Does: it.Does, Stage: it.stage, TargetID: it.TargetID}
		n.DeadlinePassed = it.stage == core.Judging && deadlinePassed
		out.Next = n
		break
	}
	return out
}

// sameRubric: a and b have the same criteria in the same order.
func sameRubric(a, b []model.RubricCriterion) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Description != b[i].Description || a[i].Weight != b[i].Weight || a[i].MaxPoints != b[i].MaxPoints {
			return false
		}
	}
	return true
}

func done(b bool) string {
	if b {
		return "done"
	}
	return "todo"
}

// judgeList is a judge's short list: read the rubric, score your teams.
func judgeList(ev core.Event, rubric int, w core.JudgeWork) checklist {
	scoring := ev.Stage == core.Judging && !ev.TakenDown()
	total := w.Scored + w.Left
	items := []item{
		{ID: "j.rubric", Label: "Read the rubric", kind: "link", TargetID: "j.rubric", State: done(w.Scored > 0 || at(ev.Stage) > at(core.Judging)),
			Detail: plural(rubric, "criterion", "criteria")},
		{ID: "j.scores", Label: "Score your teams", kind: "link", TargetID: "j.scores", State: done(total > 0 && w.Left == 0),
			Detail: fmt.Sprintf("%d of %s scored", w.Scored, plural(total, "team", "teams"))},
	}
	if !scoring {
		items[1].Detail = "Scoring opens when judging starts."
	}
	out := checklist{Role: core.Judge, Stage: ev.Stage, Items: items}
	for _, it := range items {
		if it.State != "done" && (scoring || it.ID == "j.rubric") {
			out.Next = &step{Kind: "link", ItemID: it.ID, Label: it.Label, TargetID: it.TargetID}
			break
		}
	}
	return out
}

// participantList is a participant's short list: be on a team, fill in
// the entry, show the work.
func participantList(ev core.Event, onTeam bool, e core.Entry) checklist {
	var summary, evidence []string
	for _, m := range e.Missing {
		switch m {
		case "video_url", "site", "code_url", "screenshot", "one_of":
			evidence = append(evidence, m)
		default:
			summary = append(summary, m)
		}
	}
	items := []item{
		{ID: "p.team", Label: "Join or start a team", kind: "link", TargetID: "p.team", State: done(onTeam)},
		{ID: "p.summary", Label: "Fill in the summary card", kind: "link", TargetID: "p.entry", State: done(onTeam && len(summary) == 0),
			Detail: missing(summary)},
		{ID: "p.evidence", Label: "Show your work", kind: "link", TargetID: "p.website", State: done(onTeam && len(evidence) == 0),
			Detail: missing(evidence)},
	}
	out := checklist{Role: core.Participant, Stage: ev.Stage, Items: items}
	if ev.Stage == core.Open || ev.Stage == core.Building {
		for _, it := range items {
			if it.State != "done" {
				out.Next = &step{Kind: "link", ItemID: it.ID, Label: it.Label, TargetID: it.TargetID}
				break
			}
		}
	}
	return out
}

func missing(m []string) string {
	if len(m) == 0 {
		return ""
	}
	return "Missing: " + strings.ReplaceAll(strings.Join(m, ", "), "_", " ")
}

// resolve fills each item's and the next step's link.
func resolve(c *checklist, a *app.App, slug string) {
	params := map[string]string{"event_url": core.EventURL(a, slug)}
	href := func(id string) *link {
		if id == "" {
			return nil
		}
		l, err := hackevents.Resolve(id, slug, params)
		if err != nil {
			return nil
		}
		return &link{Href: l.Href}
	}
	for i := range c.Items {
		c.Items[i].Link = href(c.Items[i].TargetID)
	}
	if c.Next != nil {
		c.Next.Link = href(c.Next.TargetID)
	}
}
