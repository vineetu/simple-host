package judging_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// While entries (2B) and content (4B) are not built, their facts answer
// placeholders: stand in with their rules here (judgeable from Judging on;
// one track, "ai"). Once they are built, theirs are used.
func init() {
	left := strings.Join(core.Pending(), "\n")
	if strings.Contains(left, "fact judgeable teams (entries)") {
		core.Judgeable.Provide("entries", func(ctx context.Context, _ *app.App, q db.Q, eventID string) ([]string, error) {
			ev, err := core.EventByID(ctx, q, eventID)
			if err != nil {
				return nil, err
			}
			teams, err := core.Teams(ctx, q, eventID)
			out := []string{}
			for _, t := range teams {
				if t.PastDeadline(ev, core.Now()) {
					out = append(out, t.ID)
				}
			}
			return out, err
		})
	}
	if strings.Contains(left, "fact tracks (content)") {
		core.Tracks.Provide("content", func(context.Context, *app.App, db.Q, string) ([]core.Track, error) {
			return []core.Track{{ID: "t-ai", Slug: "ai", Name: "AI"}}, nil
		})
	}
}

func want(t *testing.T, what string, status int, body string, wantStatus int, has string) {
	t.Helper()
	if status != wantStatus || !strings.Contains(body, has) {
		t.Fatalf("%s: got %d %.600s, want %d with %q", what, status, body, wantStatus, has)
	}
}

func TestFreshEventJudgingSettings(t *testing.T) {
	k := hacktest.Start(t)
	for _, mode := range []string{"every", "assigned"} {
		for _, choice := range []string{"none", "organiser"} {
			slug := mode + "-" + choice
			t.Run(slug, func(t *testing.T) {
				f := k.Event(t, slug, core.Draft)
				path := "/v1/hack/events/" + slug + "/judging/settings"
				judges := []string{}
				perTeam := 2
				if choice == "organiser" {
					judges = append(judges, f.Organiser.ID)
					perTeam = 3
				}
				r := k.Call(t, f.Organiser, "PATCH", path, map[string]any{
					"assignment_mode": mode, "judges_per_team": perTeam, "organiser_judges": judges,
				})
				want(t, "save", r.Status, r.Body, 200, `"assignment_mode"`)
				r = k.Call(t, f.Organiser, "GET", path, nil)
				var saved struct {
					Mode    string   `json:"assignment_mode"`
					PerTeam int      `json:"judges_per_team"`
					Judges  []string `json:"organiser_judges"`
				}
				if r.Status != 200 || json.Unmarshal([]byte(r.Body), &saved) != nil || saved.Mode != mode ||
					saved.PerTeam != perTeam || saved.Judges == nil || !slices.Equal(saved.Judges, judges) {
					t.Fatalf("reloaded settings: %d %s", r.Status, r.Body)
				}
			})
		}
	}
}

// event makes an event at Building with the fixture's team and the extra
// empty teams named (track "ai" for names starting "AI"), and the extra
// judges, then moves it to Judging.
func event(t *testing.T, k *hacktest.Kit, slug string, teams []string, judges ...string) (hacktest.Fixture, map[string]core.Team, map[string]hacktest.Person) {
	t.Helper()
	ctx := context.Background()
	f := k.Event(t, slug, core.Building)
	if r := k.Call(t, f.Organiser, "PUT", "/v1/hack/events/"+slug+"/tracks", map[string]any{"tracks": []map[string]string{{"slug": "ai", "name": "AI"}}}); r.Status != 200 {
		t.Fatalf("tracks: %d %s", r.Status, r.Body)
	}
	byName := map[string]core.Team{"Team Ann": f.Team}
	people := map[string]hacktest.Person{"jo": f.Judge}
	for _, n := range judges {
		people[n] = k.Person(t, slug+"-"+n)
	}
	k.Tx(t, func(tx *sql.Tx) error {
		for _, n := range teams {
			tm, err := core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: n})
			if err == nil && strings.HasPrefix(n, "AI") {
				ai := "ai"
				tm, err = core.UpdateTeam(ctx, tx, tm, core.TeamChange{Track: &ai})
			}
			if err != nil {
				return err
			}
			byName[n] = tm
		}
		for _, n := range judges {
			if err := core.AddMember(ctx, tx, f.Event, people[n].ID, core.Judge, core.StatusIn); err != nil {
				return err
			}
		}
		var err error
		f.Event, err = core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	return f, byName, people
}

// rubric is the event's criterion ids, in order.
func rubric(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) []string {
	t.Helper()
	r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/"+f.Event.Slug+"/rubric", nil)
	var v struct{ Criteria []struct{ ID string } }
	json.Unmarshal([]byte(r.Body), &v)
	var ids []string
	for _, c := range v.Criteria {
		ids = append(ids, c.ID)
	}
	if len(ids) != 4 {
		t.Fatalf("rubric: %d %s", r.Status, r.Body)
	}
	return ids
}

// scoreAll has the judge give the team these points, one per criterion.
func scoreAll(t *testing.T, k *hacktest.Kit, f hacktest.Fixture, judge hacktest.Person, team core.Team, points ...int) {
	t.Helper()
	ids := rubric(t, k, f)
	var list []map[string]any
	for i, p := range points {
		list = append(list, map[string]any{"criterion_id": ids[i], "points": p})
	}
	r := k.Call(t, judge, "PUT", "/v1/hack/events/"+f.Event.Slug+"/judge/scores/"+team.ID, map[string]any{"scores": list, "comment": "Nice"})
	want(t, "score", r.Status, r.Body, 200, `"complete":true`)
}

// totals is the live standings' total per team id (-1: no total).
func totals(t *testing.T, k *hacktest.Kit, f hacktest.Fixture) map[string]float64 {
	t.Helper()
	list, err := core.Standings.Get(context.Background(), k.App, k.App.DB, f.Event.ID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]float64{}
	for _, s := range list {
		out[s.TeamID] = -1
		if s.Total != nil {
			out[s.TeamID] = *s.Total
		}
	}
	return out
}

// Card 9: two judges score one team, and the total is their average. With
// "even out" on, a harsh judge's low scores no longer sink the teams they
// saw.
func TestScoresAverageAndEvenOut(t *testing.T) {
	k := hacktest.Start(t)
	f, teams, judges := event(t, k, "night", []string{"Team B", "Team C", "Team D"}, "ki")
	ann := teams["Team Ann"]
	scoreAll(t, k, f, judges["jo"], ann, 5, 5, 5, 5) // 100%
	scoreAll(t, k, f, judges["ki"], ann, 5, 5, 0, 0) // 50%
	if got := totals(t, k, f)[ann.ID]; got != 75 {
		t.Fatalf("Ann's total %v, want the judges' average 75", got)
	}

	g, teams, judges := event(t, k, "day", []string{"Team B", "Team C", "Team D"}, "gen")
	a, d := teams["Team Ann"], teams["Team D"]
	scoreAll(t, k, g, judges["jo"], a, 3, 3, 3, 3) // the harsh judge: 60
	scoreAll(t, k, g, judges["jo"], teams["Team B"], 2, 2, 2, 2)
	scoreAll(t, k, g, judges["gen"], teams["Team C"], 5, 5, 4, 4) // the generous one: 90
	scoreAll(t, k, g, judges["gen"], d, 4, 4, 4, 4)
	if raw := totals(t, k, g); raw[a.ID] >= raw[d.ID] {
		t.Fatalf("raw: Ann %v, D %v; the harsh judge should sink Ann below D", raw[a.ID], raw[d.ID])
	}
	r := k.Call(t, g.Organiser, "PATCH", "/v1/hack/events/day/judging/settings", map[string]any{"score_mode": "normalised"})
	want(t, "even out", r.Status, r.Body, 200, `"score_mode":"normalised"`)
	if even := totals(t, k, g); even[a.ID] <= even[d.ID] {
		t.Fatalf("even out: Ann %v, D %v; Ann should rise above D", even[a.ID], even[d.ID])
	}
}

// Card 10: Assign with a track panel gives that track's teams only to its
// panel. A judge who declares a conflict loses that team from their list.
func TestPanelAssignAndConflict(t *testing.T) {
	k := hacktest.Start(t)
	f, teams, judges := event(t, k, "nine", []string{"AI One", "AI Two", "Team C", "Team D"}, "ki", "lu")
	const E = "/v1/hack/events/nine"
	r := k.Call(t, f.Organiser, "PATCH", E+"/judging/settings", map[string]any{"assignment_mode": "assigned", "judges_per_team": 2,
		"panels": []map[string]string{{"judge_id": judges["lu"].ID, "track_id": "ai"}}})
	want(t, "assigned with a panel", r.Status, r.Body, 200, `"track_id":"ai"`)
	r = k.Call(t, f.Organiser, "POST", E+"/assignments/generate", map[string]any{"apply": true})
	want(t, "assign", r.Status, r.Body, 200, `"applied":true`)
	var plan struct {
		Assignments []struct{ JudgeID, TeamID string } `json:"assignments"`
		Short       []string
	}
	json.Unmarshal([]byte(r.Body), &plan)
	ai := []string{teams["AI One"].ID, teams["AI Two"].ID}
	for _, p := range plan.Assignments {
		if slices.Contains(ai, p.TeamID) && p.JudgeID != judges["lu"].ID {
			t.Fatalf("an AI team went to a judge off its panel: %s", r.Body)
		}
	}
	if !slices.Equal(plan.Short, ai) && !slices.Equal(plan.Short, []string{ai[1], ai[0]}) {
		t.Errorf("the AI teams have one panel judge for two places, so both are short: %v", plan.Short)
	}

	// Every judge sees every team; jo declares a conflict with Team C.
	r = k.Call(t, f.Organiser, "PATCH", E+"/judging/settings", map[string]any{"assignment_mode": "every"})
	want(t, "every", r.Status, r.Body, 200, `"assignment_mode":"every"`)
	c := teams["Team C"]
	r = k.Call(t, f.Judge, "GET", E+"/judge/queue", nil)
	want(t, "queue before", r.Status, r.Body, 200, `"team_id":"`+c.ID+`"`)
	r = k.Call(t, f.Judge, "POST", E+"/conflicts", map[string]string{"team_id": c.ID})
	want(t, "declare", r.Status, r.Body, 200, `"declared_by":"judge"`)
	r = k.Call(t, f.Judge, "GET", E+"/judge/queue", nil)
	var q struct {
		Queue []queued `json:"queue"`
	}
	json.Unmarshal([]byte(r.Body), &q)
	if len(q.Queue) != 4 || slices.Contains(q.Queue, queued{c.ID}) {
		t.Fatalf("queue after the conflict: %s", r.Body)
	}
	r = k.Call(t, f.Judge, "PUT", E+"/judge/scores/"+c.Slug, map[string]any{"scores": []any{}})
	want(t, "score a conflicted team", r.Status, r.Body, 409, `"code":"conflicted"`)
}

type queued struct {
	TeamID string `json:"team_id"`
}

// R5: a departed judge's scores keep counting, and an organiser can delete
// them.
func TestFormerJudgeScores(t *testing.T) {
	k := hacktest.Start(t)
	f, teams, judges := event(t, k, "rest", nil)
	ann := teams["Team Ann"]
	scoreAll(t, k, f, judges["jo"], ann, 4, 4, 4, 4)
	k.Tx(t, func(tx *sql.Tx) error { return core.RemoveMember(context.Background(), k.App, tx, f.Event, f.Judge.ID) })
	if got := totals(t, k, f)[ann.ID]; got != 80 {
		t.Fatalf("after jo left, Ann's total %v, want 80 (jo's score still counts)", got)
	}
	r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/rest/judging/dashboard", nil)
	want(t, "dashboard", r.Status, r.Body, 200, `"former_judges":[{"user_id":"`+f.Judge.ID+`"`)
	want(t, "jo's score counted", r.Status, r.Body, 200, `"counted_teams":1`)
	r = k.Call(t, f.Participant, "DELETE", "/v1/hack/events/rest/judging/former-judges/"+f.Judge.ID, nil)
	want(t, "a participant may not", r.Status, r.Body, 404, `event_not_found`)
	r = k.Call(t, f.Organiser, "DELETE", "/v1/hack/events/rest/judging/former-judges/"+f.Judge.ID, nil)
	want(t, "delete", r.Status, r.Body, 200, `"deleted":1`)
	if got := totals(t, k, f)[ann.ID]; got != -1 {
		t.Fatalf("after the delete, Ann's total %v, want none", got)
	}
}
