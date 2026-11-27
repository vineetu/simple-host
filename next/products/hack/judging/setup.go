package judging

// The organiser's setup (cards 9 and 10): the rubric, the judging settings
// and the track panels.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

type criterionView struct {
	ID          string `json:"id"`
	Position    int    `json:"position"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Weight      int    `json:"weight"`
	MaxPoints   int    `json:"max_points"`
}

func criteriaView(list []model.RubricCriterion) []criterionView {
	out := []criterionView{}
	for _, c := range list {
		out = append(out, criterionView{c.ID, c.Position, c.Name, c.Description, c.Weight, c.MaxPoints})
	}
	return out
}

// GET E/rubric: anyone in the event reads the rubric.
func (h *handler) rubric(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser, core.Judge, core.Participant)
	if err != nil {
		return err
	}
	list, err := rubricOf(r.Context(), h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"criteria": criteriaView(list)})
	return nil
}

// PUT E/rubric {criteria, confirm_score_deletion}: the organiser sets the
// rubric. A criterion sent with its id keeps its scores (points above a
// lower top go); one left out goes with its points. When points would go,
// the change is refused until it is sent again with confirm_score_deletion.
func (h *handler) setRubric(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true, true)
	if err != nil {
		return err
	}
	var in struct {
		Criteria []struct {
			ID          string   `json:"id"`
			Name        string   `json:"name"`
			Description string   `json:"description"`
			Weight      *float64 `json:"weight"`
			MaxPoints   *float64 `json:"max_points"`
		} `json:"criteria"`
		Confirm bool `json:"confirm_score_deletion"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	items, msg := hackentries.ValidateRubric(in.Criteria)
	if msg != "" {
		return bad("invalid_rubric", msg)
	}
	ctx := r.Context()
	var list []model.RubricCriterion
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		w, err := load(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		top := map[string]int{}
		for _, c := range w.rubric {
			top[c.ID] = c.MaxPoints
		}
		kept := map[string]int{} // criterion id: its new top
		for i, c := range in.Criteria {
			if _, ok := top[c.ID]; ok {
				if _, twice := kept[c.ID]; twice {
					return bad("invalid_rubric", "Name each criterion once.")
				}
				items[i].ID, kept[c.ID] = c.ID, items[i].MaxPoints
			}
		}
		lost := 0
		for _, s := range w.scores {
			for id, p := range s.Points {
				if max, ok := kept[id]; !ok || p > max {
					lost++
				}
			}
		}
		if lost > 0 && !in.Confirm {
			return web.Refuse(http.StatusConflict, "score_deletion_confirmation",
				"This change deletes "+plural(lost, "score")+" judges gave. Save again and confirm to go ahead.")
		}
		if err := replaceRubric(ctx, tx, ev.ID, w.rubric, items); err != nil {
			return err
		}
		list, err = rubricOf(ctx, tx, ev.ID)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"criteria": criteriaView(list)})
	return nil
}

type panelRow struct {
	JudgeID   string `json:"judge_id"`
	JudgeName string `json:"judge_name,omitempty"`
	TrackID   string `json:"track_id"` // the track's name in addresses, as teams name it
}

type settingsView struct {
	Mode            string     `json:"assignment_mode"`
	JudgesPerTeam   int        `json:"judges_per_team"`
	ScoreMode       string     `json:"score_mode"`
	TieCriterionID  string     `json:"tie_criterion_id"`
	OrganiserJudges []string   `json:"organiser_judges"`
	ClosesAt        *time.Time `json:"judging_ends_at"`
	Panels          []panelRow `json:"panels"`
	// Judges is who judges now, by name, organisers who judge marked: the
	// judging setup's "Who judges" line (Start judging) reads it.
	Judges []judgeName `json:"judges"`
}

type judgeName struct {
	ID        string `json:"user_id"`
	Name      string `json:"name"`
	Organiser bool   `json:"organiser"`
}

func (w *world) settingsView() settingsView {
	v := settingsView{Mode: w.set.Mode, JudgesPerTeam: w.set.JudgesPerTeam, ScoreMode: w.set.ScoreMode, TieCriterionID: w.set.TieCriterionID,
		OrganiserJudges: w.set.OrganiserJudges, Panels: w.panelRows(), Judges: []judgeName{}}
	for _, j := range w.judges {
		v.Judges = append(v.Judges, judgeName{ID: j.ID, Name: j.Name, Organiser: j.Role == core.Organiser})
	}
	if w.set.ClosesAt.Valid {
		v.ClosesAt = &w.set.ClosesAt.Time
	}
	return v
}

func (w *world) panelRows() []panelRow {
	out := []panelRow{}
	for _, p := range w.panels {
		row := panelRow{JudgeID: p[1], TrackID: p[0]}
		for _, j := range w.judges {
			if j.ID == p[1] {
				row.JudgeName = j.Name
			}
		}
		out = append(out, row)
	}
	return out
}

// GET E/judging/settings: the organiser reads how the event is judged.
func (h *handler) settings(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false, false)
	if err != nil {
		return err
	}
	wd, err := load(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, wd.settingsView())
	return nil
}

// PATCH E/judging/settings: the organiser sets any of the mode, judges per
// team, even out (score_mode), the tie criterion, the organisers who
// judge, when judging closes and the track panels. Locked from Results on.
func (h *handler) setSettings(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true, true)
	if err != nil {
		return err
	}
	var in struct {
		Mode            *string         `json:"assignment_mode"`
		JudgesPerTeam   *int            `json:"judges_per_team"`
		ScoreMode       *string         `json:"score_mode"`
		TieCriterionID  *string         `json:"tie_criterion_id"`
		OrganiserJudges *[]string       `json:"organiser_judges"`
		ClosesAt        json.RawMessage `json:"judging_ends_at"`
		Panels          *[]panelRow     `json:"panels"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var view settingsView
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		w, err := load(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		s := w.set
		if in.Mode != nil {
			if *in.Mode != modeEvery && *in.Mode != modeAssigned {
				return bad("bad_mode", "Choose every (every judge sees every team) or assigned.")
			}
			s.Mode = *in.Mode
		}
		if in.JudgesPerTeam != nil {
			if *in.JudgesPerTeam < 1 || *in.JudgesPerTeam > 20 {
				return bad("bad_judges_per_team", "Judges per team must be between 1 and 20.")
			}
			s.JudgesPerTeam = *in.JudgesPerTeam
		}
		if in.ScoreMode != nil {
			if *in.ScoreMode != scoreRaw && *in.ScoreMode != scoreEvenOut {
				return bad("bad_score_mode", "Choose raw, or normalised to even out strict and generous judges.")
			}
			s.ScoreMode = *in.ScoreMode
		}
		if in.TieCriterionID != nil {
			if *in.TieCriterionID != "" && !slices.ContainsFunc(w.rubric, func(c model.RubricCriterion) bool { return c.ID == *in.TieCriterionID }) {
				return bad("bad_tie_criterion", "Choose the tie criterion from the rubric, or none.")
			}
			s.TieCriterionID = *in.TieCriterionID
		}
		if in.OrganiserJudges != nil {
			organisers, err := core.Organisers(ctx, tx, ev.ID)
			if err != nil {
				return err
			}
			for _, id := range *in.OrganiserJudges {
				if !slices.Contains(organisers, id) {
					return bad("not_an_organiser", "Only the event's organisers can be ticked as judging.")
				}
			}
			s.OrganiserJudges = slices.Compact(slices.Sorted(slices.Values(*in.OrganiserJudges)))
		}
		if in.ClosesAt != nil {
			var at *time.Time
			if json.Unmarshal(in.ClosesAt, &at) != nil {
				return bad("bad_time", "Send judging_ends_at as a time like 2026-12-01T18:00:00Z, or null for none.")
			}
			s.ClosesAt = nullTime(at)
		}
		if err := saveSetup(ctx, tx, ev.ID, s); err != nil {
			return err
		}
		if in.Panels != nil {
			if err := h.savePanels(ctx, tx, ev, *in.Panels); err != nil {
				return err
			}
		}
		if w, err = load(ctx, h.a, tx, ev); err == nil {
			view = w.settingsView()
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, view)
	return nil
}

func nullTime(at *time.Time) sql.NullTime {
	if at == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *at, Valid: true}
}

// setClosesAt stores when judging closes (PATCH E's judging_ends_at).
func setClosesAt(ctx context.Context, q db.Q, eventID string, at *time.Time) error {
	s, err := settingsOf(ctx, q, eventID)
	if err == nil {
		s.ClosesAt = nullTime(at)
		err = saveSetup(ctx, q, eventID, s)
	}
	return err
}

// GET E/judging/panels: the organiser reads the track panels.
func (h *handler) panels(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false, false)
	if err != nil {
		return err
	}
	wd, err := load(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"panels": wd.panelRows()})
	return nil
}

// PUT E/judging/panels {panels: [{judge_id, track_id}]}: the organiser
// sets every track's panel. One person may sit on several panels.
func (h *handler) setPanels(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true, true)
	if err != nil {
		return err
	}
	var in struct {
		Panels []panelRow `json:"panels"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var rows []panelRow
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err == nil {
			err = h.savePanels(ctx, tx, ev, in.Panels)
		}
		if err != nil {
			return err
		}
		w, err := load(ctx, h.a, tx, ev)
		if err == nil {
			rows = w.panelRows()
		}
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"panels": rows})
	return nil
}

// savePanels replaces the panels: each judge judges the event now, and each
// track is one of the event's (named by its address name or its id).
func (h *handler) savePanels(ctx context.Context, tx *sql.Tx, ev core.Event, list []panelRow) error {
	w, err := load(ctx, h.a, tx, ev)
	if err != nil {
		return err
	}
	tracks, err := core.Tracks.Get(ctx, h.a, tx, ev.ID)
	if err != nil {
		return err
	}
	var rows [][2]string
	for _, p := range list {
		i := slices.IndexFunc(tracks, func(t core.Track) bool { return t.Slug == p.TrackID || t.ID == p.TrackID })
		if i < 0 {
			return bad("track_not_found", "Choose each panel's track from the event's tracks.")
		}
		if !w.isJudge[p.JudgeID] {
			return bad("not_a_judge", "Put only the event's judges on a panel.")
		}
		rows = append(rows, [2]string{tracks[i].Slug, p.JudgeID})
	}
	return replacePairs(ctx, tx, "hack_panels", "track, judge_id", ev.ID, rows)
}
