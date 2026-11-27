package judging

// The facts judging decides from, read once per answer: the settings, the
// rubric, who judges now, the teams and which of them are judgeable, the
// grid, the panels, the conflicts and the scores. From them, the one rule of
// who may score whom and whose scores count.

import (
	"context"
	"slices"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

type world struct {
	ev        core.Event
	set       setup
	rubric    []model.RubricCriterion
	judges    []model.NamedJudge // who judges now: judges who are in, and organisers who ticked "I judge"
	isJudge   map[string]bool
	teams     []core.Team
	team      map[string]core.Team
	judgeable map[string]bool // entries' Judgeable fact
	assigned  map[string]bool // judge, team
	grid      [][2]string     // judge, team
	panels    [][2]string     // track, judge
	conflicts []conflict
	conflict  map[string]bool // judge, team
	scores    []score
}

// load reads the event's judging facts in q.
func load(ctx context.Context, a *app.App, q db.Q, ev core.Event) (*world, error) {
	w := &world{ev: ev, isJudge: map[string]bool{}, team: map[string]core.Team{}, judgeable: map[string]bool{},
		assigned: map[string]bool{}, conflict: map[string]bool{}}
	var err error
	if w.set, err = settingsOf(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	if w.rubric, err = rubricOf(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	if w.judges, err = judgesOf(ctx, a, q, ev.ID, w.set.OrganiserJudges); err != nil {
		return nil, err
	}
	for _, j := range w.judges {
		w.isJudge[j.ID] = true
	}
	if w.teams, err = core.Teams(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	for _, t := range w.teams {
		w.team[t.ID] = t
	}
	ids, err := core.Judgeable.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		w.judgeable[id] = true
	}
	if w.grid, err = assignmentsOf(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	for _, p := range w.grid {
		w.assigned[key(p[0], p[1])] = true
	}
	if w.panels, err = panelsOf(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	if w.conflicts, err = conflictsOf(ctx, q, ev.ID); err != nil {
		return nil, err
	}
	for _, c := range w.conflicts {
		w.conflict[key(c.JudgeID, c.TeamID)] = true
	}
	w.scores, err = scoresOf(ctx, q, ev.ID, "")
	return w, err
}

// judgesOf is who judges the event now, by id: the judges who are in, and
// the organisers (still organisers) who ticked "I judge".
func judgesOf(ctx context.Context, a *app.App, q db.Q, eventID string, organiserJudges []string) ([]model.NamedJudge, error) {
	members, err := core.Members(ctx, q, eventID, core.Judge)
	if err != nil {
		return nil, err
	}
	var ids []string
	role := map[string]string{}
	for _, m := range members {
		if m.In() {
			ids, role[m.PersonID] = append(ids, m.PersonID), core.Judge
		}
	}
	organisers, err := core.Organisers(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	for _, id := range organiserJudges {
		if slices.Contains(organisers, id) && role[id] == "" {
			ids, role[id] = append(ids, id), core.Organiser
		}
	}
	slices.Sort(ids)
	out := []model.NamedJudge{}
	for _, id := range ids {
		out = append(out, model.NamedJudge{ID: id, Name: nameOf(ctx, a, id), Role: role[id]})
	}
	return out, nil
}

// nameOf is the person's display name ("" when they are gone).
func nameOf(ctx context.Context, a *app.App, id string) string {
	p, _ := a.People.Get(ctx, id) // a person gone has no name
	return p.DisplayName
}

// given: the mode gives the judge the team (conflicts aside). Every judge
// sees every team, or the grid decides.
func (w *world) given(judgeID, teamID string) bool {
	return w.set.Mode == modeEvery || w.assigned[key(judgeID, teamID)]
}

// list is the teams on a judge's list, conflicted ones included (they may
// declare a conflict before Judging): every team, or their assigned ones.
func (w *world) list(judgeID string) []core.Team {
	out := []core.Team{}
	for _, t := range w.teams {
		if w.given(judgeID, t.ID) {
			out = append(out, t)
		}
	}
	return out
}

// mayScore: the judge may score the team now (the stage aside): it is
// judgeable, given to them, and they have no conflict with it.
func (w *world) mayScore(judgeID, teamID string) bool {
	return w.isJudge[judgeID] && w.judgeable[teamID] && w.given(judgeID, teamID) && !w.conflict[key(judgeID, teamID)]
}

// counts: the judge's score for the team counts. A current judge's counts
// while they may score the team; a former judge's keeps counting (R5) for a
// judgeable team they have no conflict with.
func (w *world) counts(judgeID, teamID string) bool {
	if w.isJudge[judgeID] {
		return w.mayScore(judgeID, teamID)
	}
	return w.judgeable[teamID] && !w.conflict[key(judgeID, teamID)]
}

// complete: every criterion has points.
func (w *world) complete(s score) bool {
	for _, c := range w.rubric {
		if _, ok := s.Points[c.ID]; !ok {
			return false
		}
	}
	return len(w.rubric) > 0
}

// formers is the people whose scores are in but who judge no more.
func (w *world) formers() []string {
	out := []string{}
	for _, s := range w.scores {
		if !w.isJudge[s.JudgeID] && !slices.Contains(out, s.JudgeID) {
			out = append(out, s.JudgeID)
		}
	}
	return out
}

// standings is the live ranking of the judgeable teams (results' input).
func (w *world) standings(tracks []core.Track) []core.Standing {
	in := hackentries.ResultsInput[model.EventTrack]{Rubric: w.rubric, Eligible: map[string]map[string]bool{},
		Tracks: map[string]*model.EventTrack{}, TrackIDs: map[string]string{}, ScoreMode: w.set.ScoreMode,
		TieCriterionID: w.set.TieCriterionID, HasTieCriterion: w.set.TieCriterionID != ""}
	for _, t := range w.teams {
		if !w.judgeable[t.ID] {
			continue
		}
		in.Teams = append(in.Teams, model.NamedTeam{ID: t.ID, Name: t.Name, Slug: t.Slug})
		for i := range tracks {
			if t.Track != "" && tracks[i].Slug == t.Track {
				in.Tracks[t.ID], in.TrackIDs[t.ID] = &tracks[i], tracks[i].Slug
			}
		}
	}
	for _, s := range w.scores {
		if !w.counts(s.JudgeID, s.TeamID) {
			continue
		}
		if in.Eligible[s.JudgeID] == nil {
			in.Eligible[s.JudgeID] = map[string]bool{}
		}
		in.Eligible[s.JudgeID][s.TeamID] = true
		for id, p := range s.Points {
			in.Raw = append(in.Raw, model.RawScoreRow{JudgeID: s.JudgeID, TeamID: s.TeamID, CriterionID: id, Points: p})
		}
	}
	return hackentries.ComputeResults(in)
}

// plan is a fresh grid by Assign (card 10): least-loaded first, and a
// track with a panel takes its judges only from that panel.
func (w *world) plan() ([]model.JudgeAssignment, []string) {
	conflicted := map[string]bool{}
	for k := range w.conflict {
		conflicted[k] = true
	}
	panel := map[string][]model.NamedJudge{}
	for _, p := range w.panels {
		for _, j := range w.judges {
			if j.ID == p[1] {
				panel[p[0]] = append(panel[p[0]], j)
			}
		}
	}
	groups := map[string][]model.NamedTeam{} // track with a panel ("" the rest): its teams
	for _, t := range w.teams {
		g := ""
		if len(panel[t.Track]) > 0 {
			g = t.Track
		}
		groups[g] = append(groups[g], model.NamedTeam{ID: t.ID, Name: t.Name, Slug: t.Slug})
	}
	var grid []model.JudgeAssignment
	var short []string
	for g, teams := range groups {
		judges := w.judges
		if g != "" {
			judges = panel[g]
		}
		a, s := hackentries.PlanAssignments(teams, judges, conflicted, w.set.JudgesPerTeam)
		grid, short = append(grid, a...), append(short, s...)
	}
	slices.SortFunc(grid, func(x, y model.JudgeAssignment) int {
		if x.TeamID != y.TeamID {
			return compare(x.TeamID, y.TeamID)
		}
		return compare(x.JudgeID, y.JudgeID)
	})
	slices.Sort(short)
	return grid, short
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// stopping is how many scores that count now would stop counting if the
// grid were next (in the Assigned mode).
func (w *world) stopping(next [][2]string) int {
	in := map[string]bool{}
	for _, p := range next {
		in[key(p[0], p[1])] = true
	}
	n := 0
	for _, s := range w.scores {
		if w.isJudge[s.JudgeID] && w.counts(s.JudgeID, s.TeamID) && !in[key(s.JudgeID, s.TeamID)] {
			n++
		}
	}
	return n
}
