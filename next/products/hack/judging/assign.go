package judging

// Who judges what (card 10): the grid, Assign, the organiser's dashboard,
// and deleting a former judge's scores (R5).

import (
	"context"
	"database/sql"
	"net/http"
	"slices"

	"simplehost/core/web"
	"simplehost/products/hack/core"
)

type gridRow struct {
	JudgeID   string `json:"judge_id"`
	JudgeName string `json:"judge_name,omitempty"`
	TeamID    string `json:"team_id"`
	TeamName  string `json:"team_name,omitempty"`
}

type judgeRow struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Role   string `json:"role"` // judge, or organiser for one who ticked "I judge"
}

type teamRow struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Track string `json:"track"`
}

func (w *world) gridRows(grid [][2]string) []gridRow {
	out := []gridRow{}
	for _, p := range grid {
		row := gridRow{JudgeID: p[0], TeamID: p[1], TeamName: w.team[p[1]].Name}
		for _, j := range w.judges {
			if j.ID == p[0] {
				row.JudgeName = j.Name
			}
		}
		out = append(out, row)
	}
	return out
}

func (w *world) judgeRows() []judgeRow {
	out := []judgeRow{}
	for _, j := range w.judges {
		out = append(out, judgeRow{j.ID, j.Name, j.Role})
	}
	return out
}

func (w *world) teamRows() []teamRow {
	out := []teamRow{}
	for _, t := range w.teams {
		out = append(out, teamRow{t.ID, t.Slug, t.Name, t.Track})
	}
	return out
}

// gridView is the grid with what the organiser picks from.
func (w *world) gridView() map[string]any {
	return map[string]any{"assignment_mode": w.set.Mode, "judges_per_team": w.set.JudgesPerTeam, "assignments": w.gridRows(w.grid),
		"judges": w.judgeRows(), "teams": w.teamRows(), "conflicts": w.conflictRows(nil)}
}

// GET E/assignments: the organiser reads the grid.
func (h *handler) assignments(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false, false)
	if err != nil {
		return err
	}
	wd, err := load(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, wd.gridView())
	return nil
}

// PUT E/assignments {assignments: [{judge_id, team_id}], confirm}: the
// organiser's hand edits replace the grid (Assigned mode). A conflicted
// pair is refused; when scores would stop counting, it asks first.
func (h *handler) setAssignments(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true, true)
	if err != nil {
		return err
	}
	var in struct {
		Assignments []gridRow `json:"assignments"`
		Confirm     bool      `json:"confirm"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	return h.replaceGrid(w, r, x, true, in.Confirm, func(wd *world) ([][2]string, []string, error) {
		var grid [][2]string
		for _, a := range in.Assignments {
			t, err := teamIn(wd, a.TeamID)
			switch {
			case err != nil:
				return nil, nil, err
			case !wd.isJudge[a.JudgeID]:
				return nil, nil, bad("not_a_judge", "Assign only the event's judges.")
			case wd.conflict[key(a.JudgeID, t.ID)]:
				return nil, nil, web.Refuse(http.StatusConflict, "conflicted", "A judge has a conflict with a team you gave them. Take that pair off the grid.")
			}
			grid = append(grid, [2]string{a.JudgeID, t.ID})
		}
		return grid, []string{}, nil
	})
}

// POST E/assignments/generate {apply, confirm}: Assign plans a fresh grid
// (least-loaded first; a track's panel is the pool for its teams). It
// previews unless apply is true; applying asks first when scores would
// stop counting.
func (h *handler) generate(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Apply, Confirm bool
	}
	if err := read(r, &in); err != nil {
		return err
	}
	x, err := h.organiser(r, in.Apply, in.Apply)
	if err != nil {
		return err
	}
	return h.replaceGrid(w, r, x, in.Apply, in.Confirm, func(wd *world) ([][2]string, []string, error) {
		plan, short := wd.plan()
		var grid [][2]string
		for _, a := range plan {
			grid = append(grid, [2]string{a.JudgeID, a.TeamID})
		}
		return grid, short, nil
	})
}

// replaceGrid makes the next grid and, when apply, stores it. It answers
// the grid, the teams with fewer judges than asked (short), the scores
// that would stop counting, and whether it was applied.
func (h *handler) replaceGrid(w http.ResponseWriter, r *http.Request, x core.Access, apply, confirm bool,
	next func(*world) ([][2]string, []string, error)) error {
	ctx := r.Context()
	var out map[string]any
	err := h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		wd, err := load(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		if wd.set.Mode != modeAssigned {
			return errAssignOff
		}
		grid, short, err := next(wd)
		if err != nil {
			return err
		}
		stop := wd.stopping(grid)
		if apply && stop > 0 && !confirm {
			return stopping(stop)
		}
		if apply {
			if err := replacePairs(ctx, tx, "hack_assignments", "judge_id, team_id", ev.ID, grid); err != nil {
				return err
			}
		}
		out = map[string]any{"assignments": wd.gridRows(grid), "short": short, "would_stop_counting": stop, "applied": apply}
		return nil
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// GET E/judging/dashboard: the organiser's view of judging: the settings
// and panels, the grid, each team's and each judge's progress, the
// conflicts, and the former judges whose scores still count. No totals:
// there is no live leaderboard.
// teamCount is one team's line of the dashboard.
type teamCount struct {
	TeamID         string `json:"team_id"`
	TeamName       string `json:"team_name"`
	Judgeable      bool   `json:"judgeable"`
	JudgesScored   int    `json:"judges_scored"`
	JudgesEligible int    `json:"judges_eligible"`
}

func (h *handler) dashboard(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false, false)
	if err != nil {
		return err
	}
	wd, err := load(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	type judge struct {
		JudgeID       string `json:"judge_id"`
		JudgeName     string `json:"judge_name"`
		DoneCount     int    `json:"done_count"`
		AssignedCount int    `json:"assigned_count"`
	}
	type former struct {
		UserID        string `json:"user_id"`
		DisplayName   string `json:"display_name"`
		CountedTeams  int    `json:"counted_teams"`
		AssignedCount int    `json:"assigned_count"`
	}
	p := wd.progress()
	teams := []teamCount{}
	for _, t := range wd.teams {
		n := 0
		for _, j := range wd.judges {
			if wd.given(j.ID, t.ID) && !wd.conflict[key(j.ID, t.ID)] {
				n++
			}
		}
		teams = append(teams, teamCount{t.ID, t.Name, wd.judgeable[t.ID], p.ByTeam[t.ID], n})
	}
	judges := []judge{}
	for _, j := range wd.judges {
		given := 0
		for _, t := range wd.teams {
			if wd.given(j.ID, t.ID) && !wd.conflict[key(j.ID, t.ID)] {
				given++
			}
		}
		judges = append(judges, judge{j.ID, j.Name, wd.work(j.ID).Scored, given})
	}
	formers := []former{}
	for _, id := range wd.formers() {
		f := former{UserID: id, DisplayName: nameOf(r.Context(), h.a, id)}
		for _, s := range wd.scores {
			if s.JudgeID == id && wd.counts(id, s.TeamID) {
				f.CountedTeams++
			}
		}
		for _, g := range wd.grid {
			if g[0] == id {
				f.AssignedCount++
			}
		}
		formers = append(formers, f)
	}
	web.JSON(w, http.StatusOK, map[string]any{"settings": wd.settingsView(), "assignments": wd.gridRows(wd.grid), "teams": teams,
		"judges": judges, "former_judges": formers, "conflicts": wd.conflictRows(nil),
		"progress": map[string]int{"done": p.Done, "expected": p.Expected}, "coverage": wd.coverage(teams)})
	return nil
}

// coverage is how many judges can score each team against the target
// (judges per team when assigned, every judge when every judge sees every
// team), and the teams short of it: the judging setup Start judging shows
// (card 10, "each team's scores done").
func (w *world) coverage(teams []teamCount) map[string]any {
	target := len(w.judges)
	if w.set.Mode == "assigned" {
		target = w.set.JudgesPerTeam
	}
	lo, hi := 0, 0
	short := []map[string]any{}
	for i, t := range teams {
		if i == 0 || t.JudgesEligible < lo {
			lo = t.JudgesEligible
		}
		hi = max(hi, t.JudgesEligible)
		if t.JudgesEligible < target {
			short = append(short, map[string]any{"name": t.TeamName, "have": t.JudgesEligible})
		}
	}
	return map[string]any{"target": target, "min": lo, "max": hi, "short": short}
}

// work is a judge's work now: the teams they may score (judgeable, given
// to them, no conflict), how many they scored in full, how many are left.
func (w *world) work(judgeID string) core.JudgeWork {
	out := core.JudgeWork{Teams: []string{}}
	done := map[string]bool{}
	for _, s := range w.scores {
		if s.JudgeID == judgeID && w.complete(s) {
			done[s.TeamID] = true
		}
	}
	for _, t := range w.teams {
		if !w.mayScore(judgeID, t.ID) {
			continue
		}
		out.Teams = append(out.Teams, t.ID)
		if done[t.ID] {
			out.Scored++
		} else {
			out.Left++
		}
	}
	return out
}

// progress is the event's judging progress: complete scores that count,
// against what current judges are expected to score, per team.
func (w *world) progress() core.Progress {
	p := core.Progress{ByTeam: map[string]int{}}
	for _, j := range w.judges {
		work := w.work(j.ID)
		p.Done += work.Scored
		p.Expected += len(work.Teams)
	}
	for _, s := range w.scores {
		if w.counts(s.JudgeID, s.TeamID) && w.complete(s) {
			p.ByTeam[s.TeamID]++
		}
	}
	return p
}

// DELETE E/judging/former-judges/{user}: the organiser deletes the scores of
// someone who judges the event no more.
func (h *handler) deleteFormer(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true, false)
	if err != nil {
		return err
	}
	ctx := r.Context()
	user := r.PathValue("user")
	var n int64
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		wd, err := load(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		if wd.isJudge[user] || !slices.Contains(wd.formers(), user) {
			return errNotFormer
		}
		n, err = deleteScores(ctx, tx, ev.ID, user)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]int64{"deleted": n})
	return nil
}

func deleteScores(ctx context.Context, tx *sql.Tx, eventID, judgeID string) (int64, error) {
	res, err := tx.ExecContext(ctx, `DELETE FROM hack_scores WHERE event_id = $1 AND judge_id = $2`, eventID, judgeID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
