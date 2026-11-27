package judging

// The judge's side (cards 9 and 10): my list, my scores, and conflicts (a
// judge for themselves, an organiser for any judge).

import (
	"database/sql"
	"net/http"
	"slices"

	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

type conflictRow struct {
	JudgeID    string `json:"judge_id"`
	JudgeName  string `json:"judge_name"`
	TeamID     string `json:"team_id"`
	TeamSlug   string `json:"team_slug"`
	TeamName   string `json:"team_name"`
	DeclaredBy string `json:"declared_by"` // judge or organiser
	HadScore   bool   `json:"had_score"`
}

// conflictRows is the event's conflicts, or one judge's when judgeID is set.
func (w *world) conflictRows(judgeID *string) []conflictRow {
	out := []conflictRow{}
	for _, c := range w.conflicts {
		if judgeID != nil && c.JudgeID != *judgeID {
			continue
		}
		row := conflictRow{JudgeID: c.JudgeID, TeamID: c.TeamID, TeamSlug: w.team[c.TeamID].Slug, TeamName: w.team[c.TeamID].Name, DeclaredBy: c.DeclaredBy}
		for _, j := range w.judges {
			if j.ID == c.JudgeID {
				row.JudgeName = j.Name
			}
		}
		row.HadScore = slices.ContainsFunc(w.scores, func(s score) bool { return s.JudgeID == c.JudgeID && s.TeamID == c.TeamID })
		out = append(out, row)
	}
	return out
}

type pointsRow struct {
	CriterionID string `json:"criterion_id"`
	Points      int    `json:"points"`
}

type scoreView struct {
	TeamID   string      `json:"team_id"`
	Scores   []pointsRow `json:"scores"`
	Comment  string      `json:"comment"`
	Complete bool        `json:"complete"`
}

// scoreOf is the judge's score for the team, as the scoring screen reads it.
func (w *world) scoreOf(judgeID, teamID string) scoreView {
	v := scoreView{TeamID: teamID, Scores: []pointsRow{}}
	for _, s := range w.scores {
		if s.JudgeID != judgeID || s.TeamID != teamID {
			continue
		}
		for _, c := range w.rubric {
			if p, ok := s.Points[c.ID]; ok {
				v.Scores = append(v.Scores, pointsRow{c.ID, p})
			}
		}
		v.Comment, v.Complete = s.Comment, w.complete(s)
	}
	return v
}

// GET E/judge/queue: my judging: the teams I score now with their cards
// and sites, the teams on my list (to check who I know, conflicted ones
// marked), my scores and my conflicts.
func (h *handler) queue(w http.ResponseWriter, r *http.Request) error {
	x, wd, err := h.judge(r, h.a.DB, false)
	if err != nil {
		return err
	}
	ctx := r.Context()
	cards, err := core.Cards.Get(ctx, h.a, h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	type teamRef struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
	}
	type row struct {
		TeamID        string            `json:"team_id"`
		Team          teamRef           `json:"team"`
		Title         string            `json:"title"`
		OneLine       string            `json:"one_line"`
		Track         string            `json:"track"`
		Fields        map[string]string `json:"fields"`
		Evidence      map[string]string `json:"evidence"`
		HasScreenshot bool              `json:"has_screenshot"`
		Incomplete    bool              `json:"incomplete"`
		Done          bool              `json:"done"`
		SiteURL       string            `json:"site_url"`
		SiteExists    bool              `json:"site_exists"`
	}
	type candidate struct {
		TeamID     string `json:"team_id"`
		TeamName   string `json:"team_name"`
		Conflicted bool   `json:"conflicted"`
	}
	work := wd.work(x.PersonID)
	queue := []row{}
	for _, id := range work.Teams {
		t := wd.team[id]
		v := row{TeamID: t.ID, Team: teamRef{t.ID, t.Slug, t.Name}, Track: t.Track, Fields: map[string]string{}, Evidence: map[string]string{},
			Done: wd.scoreOf(x.PersonID, t.ID).Complete, SiteURL: core.TeamSiteURL(h.a, x.Event.Slug, t.Slug)}
		if i := slices.IndexFunc(cards, func(e core.Entry) bool { return e.TeamID == t.ID }); i >= 0 {
			e := cards[i]
			v.Title, v.OneLine, v.HasScreenshot, v.Incomplete = e.Title, e.OneLine, e.HasScreenshot, e.Status == core.EntryIncomplete
			if e.Fields != nil {
				v.Fields = e.Fields
			}
			if e.Evidence != nil {
				v.Evidence = e.Evidence
			}
		}
		site, err := core.TeamSiteState.Get(ctx, h.a, h.a.DB, t.ID)
		if err != nil {
			return err
		}
		v.SiteExists = site.Exists && !site.TakenDown
		queue = append(queue, v)
	}
	candidates := []candidate{}
	for _, t := range wd.list(x.PersonID) {
		candidates = append(candidates, candidate{t.ID, t.Name, wd.conflict[key(x.PersonID, t.ID)]})
	}
	scores := []scoreView{}
	for _, s := range wd.scores {
		if s.JudgeID == x.PersonID {
			scores = append(scores, wd.scoreOf(x.PersonID, s.TeamID))
		}
	}
	web.JSON(w, http.StatusOK, map[string]any{"queue": queue, "candidates": candidates, "scores": scores,
		"conflicts": wd.conflictRows(&x.PersonID), "assignment_mode": wd.set.Mode, "scoring_open": x.Event.Stage == core.Judging,
		"scored": work.Scored, "left": work.Left})
	return nil
}

// GET E/judge/scores/{team}: my score for a team on my list.
func (h *handler) myScore(w http.ResponseWriter, r *http.Request) error {
	x, wd, err := h.judge(r, h.a.DB, false)
	if err != nil {
		return err
	}
	t, err := teamIn(wd, r.PathValue("team"))
	if err != nil {
		return err
	}
	if !wd.given(x.PersonID, t.ID) {
		return errNotOnList
	}
	web.JSON(w, http.StatusOK, wd.scoreOf(x.PersonID, t.ID))
	return nil
}

// PUT E/judge/scores/{team} {scores: [{criterion_id, points}], comment}:
// I save whole points for some criteria and, when sent, my comment, during
// Judging, for a team I may score.
func (h *handler) score(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Scores []struct {
			CriterionID string   `json:"criterion_id"`
			Points      *float64 `json:"points"`
		} `json:"scores"`
		Comment *string `json:"comment"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var view scoreView
	err := h.tx(ctx, func(tx *sql.Tx) error {
		x, wd, err := h.judge(r, tx, true)
		if err != nil {
			return err
		}
		t, err := teamIn(wd, r.PathValue("team"))
		switch {
		case err != nil:
			return err
		case x.Event.Stage != core.Judging:
			return errNotOpen
		case wd.conflict[key(x.PersonID, t.ID)]:
			return errConflicted
		case !wd.mayScore(x.PersonID, t.ID):
			return errNotOnList
		}
		points := map[string]int{}
		for _, s := range in.Scores {
			i := slices.IndexFunc(wd.rubric, func(c model.RubricCriterion) bool { return c.ID == s.CriterionID })
			if i < 0 {
				return bad("criterion_not_found", "Score the criteria of the rubric, by their ids.")
			}
			p, ok := hackentries.WholeInRange(s.Points, 0, wd.rubric[i].MaxPoints)
			if !ok {
				return bad("bad_points", "Give each criterion whole points from 0 to its top points.")
			}
			points[s.CriterionID] = p
		}
		if in.Comment != nil {
			c, msg := hackentries.JudgeCommentText(*in.Comment)
			if msg != "" {
				return bad("bad_comment", msg)
			}
			in.Comment = &c
		}
		if err := saveScore(ctx, tx, x.Event.ID, x.PersonID, t.ID, points, in.Comment); err != nil {
			return err
		}
		wd, err = load(ctx, h.a, tx, x.Event)
		if err == nil {
			view = wd.scoreOf(x.PersonID, t.ID)
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, view)
	return nil
}

// GET E/conflicts: a judge reads their own; an organiser every judge's
// (or their own with ?mine=1).
func (h *handler) conflicts(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Judge, core.Organiser)
	if err != nil {
		return err
	}
	wd, err := load(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	var only *string
	if !x.Organiser() || r.URL.Query().Get("mine") == "1" {
		only = &x.PersonID
	}
	web.JSON(w, http.StatusOK, map[string]any{"conflicts": wd.conflictRows(only)})
	return nil
}

// POST E/conflicts {team_id, judge_user_id}: a judge declares a conflict
// with a team for themselves; an organiser for any judge. The team leaves
// the judge's list and their score for it stops counting. Locked from
// Results on.
func (h *handler) declare(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		TeamID string `json:"team_id"`
		Judge  string `json:"judge_user_id"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	return h.changeConflict(w, r, in.TeamID, in.Judge, true)
}

// DELETE E/conflicts/{team}?judge_user_id=: a judge removes a conflict they
// declared; an organiser any judge's.
func (h *handler) undeclare(w http.ResponseWriter, r *http.Request) error {
	return h.changeConflict(w, r, r.PathValue("team"), r.URL.Query().Get("judge_user_id"), false)
}

func (h *handler) changeConflict(w http.ResponseWriter, r *http.Request, teamRef, judgeID string, on bool) error {
	ctx := r.Context()
	var rows []conflictRow
	err := h.tx(ctx, func(tx *sql.Tx) error {
		x, wd, err := h.judging(r, tx, true, true)
		if err != nil {
			return err
		}
		if judgeID == "" {
			judgeID = x.PersonID
		}
		by := "judge"
		if judgeID != x.PersonID {
			if !x.Organiser() {
				return core.ErrNotYourRole
			}
			by = "organiser"
		}
		if !wd.isJudge[judgeID] {
			return errNotJudge
		}
		t, err := teamIn(wd, teamRef)
		if err != nil {
			return err
		}
		if on {
			err = declare(ctx, tx, x.Event.ID, judgeID, t.ID, by)
		} else {
			if !x.Organiser() && slices.ContainsFunc(wd.conflicts, func(c conflict) bool {
				return c.JudgeID == judgeID && c.TeamID == t.ID && c.DeclaredBy == "organiser"
			}) {
				return errTheirs
			}
			err = undeclare(ctx, tx, x.Event.ID, judgeID, t.ID)
		}
		if err != nil {
			return err
		}
		if wd, err = load(ctx, h.a, tx, x.Event); err != nil {
			return err
		}
		var only *string
		if !x.Organiser() {
			only = &x.PersonID
		}
		rows = wd.conflictRows(only)
		return nil
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"conflicts": rows})
	return nil
}
