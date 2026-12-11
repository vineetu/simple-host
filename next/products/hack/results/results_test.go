package results_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, r testkit.Res, status int, has string) {
	t.Helper()
	if r.Status != status || !strings.Contains(r.Body, has) {
		t.Fatalf("%s: got %d %.600s, want %d with %q", what, r.Status, r.Body, status, has)
	}
}

// event is an event in Judging with Team Ann (f.Participant) and the teams
// named, each with its own participant, a published site and a screenshot.
func event(t *testing.T, k *hacktest.Kit, slug string, names ...string) (hacktest.Fixture, []core.Team) {
	t.Helper()
	ctx := context.Background()
	f := k.Event(t, slug, core.Building)
	teams := []core.Team{f.Team}
	people := []hacktest.Person{f.Participant}
	for _, n := range names {
		p := k.Person(t, slug+"-"+n)
		k.Tx(t, func(tx *sql.Tx) error {
			err := core.AddMember(ctx, tx, f.Event, p.ID, core.Participant, core.StatusIn)
			if err != nil {
				return err
			}
			tm, err := core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: "Team " + n, CreatorID: p.ID})
			teams = append(teams, tm)
			return err
		})
		people = append(people, p)
	}
	var shot bytes.Buffer
	png.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 4, 3)))
	for i, p := range people {
		want(t, "publish", k.Call(t, p, "PUT", "/v1/sites/"+teams[i].Slug+"?owner="+slug,
			map[string]any{"files": map[string]string{"index.html": "<h1>" + teams[i].Name + "</h1>"}}), 200, `"version":1`)
		want(t, "card", k.Call(t, p, "PUT", "/v1/hack/events/"+slug+"/entry", map[string]any{"title": "Project " + teams[i].Name}), 200, "Project")
		want(t, "screenshot", k.Call(t, p, "PUT", "/v1/hack/events/"+slug+"/entry/screenshot", shot.Bytes()), 200, "has_screenshot")
	}
	move(t, k, &f, core.Judging)
	return f, teams
}

func move(t *testing.T, k *hacktest.Kit, f *hacktest.Fixture, stage string) {
	k.Tx(t, func(tx *sql.Tx) error {
		var err error
		f.Event, err = core.MoveStage(context.Background(), k.App, tx, f.Event.ID, stage)
		return err
	})
}

// score has the fixture's judge give the team p points on every criterion.
func score(t *testing.T, k *hacktest.Kit, f hacktest.Fixture, team core.Team, p int) {
	t.Helper()
	E := "/v1/hack/events/" + f.Event.Slug
	var rubric struct{ Criteria []struct{ ID string } }
	json.Unmarshal([]byte(k.Call(t, f.Organiser, "GET", E+"/rubric", nil).Body), &rubric)
	var list []map[string]any
	for _, c := range rubric.Criteria {
		list = append(list, map[string]any{"criterion_id": c.ID, "points": p})
	}
	want(t, "score", k.Call(t, f.Judge, "PUT", E+"/judge/scores/"+team.ID, map[string]any{"scores": list, "comment": "Good work"}), 200, `"complete":true`)
}

// Card 12: a signed-in visitor votes, changes the vote, and cannot vote
// for their own team. Voting is refused once Results starts.
func TestPeoplesChoice(t *testing.T) {
	k := hacktest.Start(t)
	f, teams := event(t, k, "poll", "bo", "cy")
	E := "/v1/hack/events/poll"
	visitor := k.Person(t, "vee")

	want(t, "off", k.Call(t, visitor, "PUT", E+"/vote", map[string]string{"team": teams[1].Slug}), 409, "voting_off")
	want(t, "on", k.Call(t, f.Organiser, "PUT", E+"/voting", map[string]bool{"enabled": true}), 200, `"status":"open"`)
	want(t, "the event page asks for votes", k.Call(t, visitor, "GET", "/e/poll", nil), 200, "/e/poll/vote")
	want(t, "vote", k.Call(t, visitor, "PUT", E+"/vote", map[string]string{"team": teams[1].Slug}), 200, `"changed":false`)
	want(t, "change", k.Call(t, visitor, "PUT", E+"/vote", map[string]string{"team": teams[2].Slug}), 200, `"changed":true`)
	want(t, "my vote", k.Call(t, visitor, "GET", E+"/my-vote", nil), 200, `"team":"`+teams[2].Slug+`"`)
	want(t, "own team", k.Call(t, f.Participant, "PUT", E+"/vote", map[string]string{"team": teams[0].Slug}), 403, "own_team_vote")
	if r := k.Call(t, visitor, "GET", E+"/vote", nil); r.Status != 200 || strings.Contains(r.Body, "votes") {
		t.Fatalf("the count shows before results: %d %s", r.Status, r.Body)
	}

	move(t, k, &f, core.Results)
	want(t, "closed", k.Call(t, visitor, "PUT", E+"/vote", map[string]string{"team": teams[1].Slug}), 409, "voting_closed")
	want(t, "publish", k.Call(t, f.Organiser, "POST", E+"/results/publish", map[string]any{}), 200, `"published":true`)
	want(t, "the count once published", k.Call(t, visitor, "GET", E+"/vote", nil), 200, `"votes":1`)
}

// Card 13 and the tie fix: two teams tie for third, the organiser orders
// nobody, and publishing works with a shared third place. Ordering them
// puts them third and fourth.
func TestUntouchedTiePublishes(t *testing.T) {
	k := hacktest.Start(t)
	f, teams := event(t, k, "ties", "bo", "cy", "di")
	E := "/v1/hack/events/ties"
	for i, p := range []int{5, 4, 3, 3} {
		score(t, k, f, teams[i], p)
	}
	move(t, k, &f, core.Results)

	places := func(r testkit.Res) map[string]any {
		t.Helper()
		var out struct {
			Results []struct {
				TeamID string `json:"team_id"`
				Rank   int
				Tied   bool
			}
		}
		json.Unmarshal([]byte(r.Body), &out)
		got := map[string]any{}
		for _, row := range out.Results {
			got[row.TeamID] = [2]any{row.Rank, row.Tied}
		}
		return got
	}
	r := k.Call(t, f.Organiser, "POST", E+"/results/publish", map[string]any{})
	want(t, "publish with the tie untouched", r, 200, `"published":true`)
	got := places(r)
	if got[teams[2].ID] != [2]any{3, true} || got[teams[3].ID] != [2]any{3, true} || got[teams[1].ID] != [2]any{2, false} {
		t.Fatalf("shared third place: %v", got)
	}
	want(t, "the team sees its place and the comments", k.Call(t, f.Participant, "GET", E+"/my-results", nil), 200, `"comments":["Good work"]`)

	order := []map[string]any{{"team_id": teams[3].ID, "rank": 3}, {"team_id": teams[2].ID, "rank": 4}}
	r = k.Call(t, f.Organiser, "POST", E+"/results/publish", map[string]any{"rank_overrides": order})
	want(t, "publish again, ordered", r, 200, `"published":true`)
	got = places(r)
	if got[teams[3].ID] != [2]any{3, false} || got[teams[2].ID] != [2]any{4, false} {
		t.Fatalf("ordered third and fourth: %v", got)
	}
}

// Card 17: the entries zip of a three-team event holds three folders, each
// with card, screenshot and site files; the AI app's link serves it too.
func TestEntriesZip(t *testing.T) {
	k := hacktest.Start(t)
	f, teams := event(t, k, "zip", "bo", "cy")
	E := "/v1/hack/events/zip"

	check := func(what string, r testkit.Res) {
		t.Helper()
		want(t, what, r, 200, "")
		z, err := zip.NewReader(strings.NewReader(r.Body), int64(len(r.Body)))
		if err != nil {
			t.Fatalf("%s: not a zip: %v", what, err)
		}
		files := map[string]bool{}
		for _, f := range z.File {
			files[f.Name] = true
		}
		folders := map[string]bool{}
		for name := range files {
			if dir, _, ok := strings.Cut(name, "/"); ok {
				folders[dir] = true
			}
		}
		for name := range files {
			if strings.Contains(name, "/site/data/") || strings.Contains(name, "/site/stored/") {
				t.Fatalf("%s: saved data or visitors' uploads in the zip: %s", what, name)
			}
		}
		if len(folders) != 3 || !files["entries.csv"] {
			t.Fatalf("%s: want 3 folders and entries.csv, got %v", what, files)
		}
		for _, tm := range teams {
			for _, f := range []string{"card.txt", "screenshot.png", "site/index.html"} {
				if !files[tm.Slug+"/"+f] {
					t.Fatalf("%s: %s has no %s: %v", what, tm.Slug, f, files)
				}
			}
		}
	}
	check("the download", k.Call(t, f.Organiser, "GET", E+"/export/entries.zip", nil))
	want(t, "organisers only", k.Call(t, f.Participant, "GET", E+"/export/entries.zip", nil), 404, "")

	r := k.Call(t, f.Organiser, "POST", E+"/export/entries.zip/link", nil)
	var link struct{ URL string }
	json.Unmarshal([]byte(r.Body), &link)
	if !strings.HasPrefix(link.URL, hacktest.App+"/v1/hack/archive?t=") {
		t.Fatalf("link: %d %s", r.Status, r.Body)
	}
	check("the link", k.Call(t, k.Person(t, "zip-anyone"), "GET", strings.TrimPrefix(link.URL, hacktest.App), nil))
	want(t, "the results sheet", k.Call(t, f.Organiser, "GET", E+"/export/results.csv", nil), 200, "Place,Team,Track,Total (out of 100)")
	score(t, k, f, teams[0], 4)
	want(t, "a judge's points in the sheet", k.Call(t, f.Organiser, "GET", E+"/export/results.csv", nil), 200, ",4,4,4,4")
	want(t, "the people sheet", k.Call(t, f.Organiser, "GET", E+"/export/people.csv", nil), 200, "zip-ann@example.com")
}
