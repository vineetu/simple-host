package entries_test

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

func want(t *testing.T, what string, r testkit.Res, status int, has string) {
	t.Helper()
	if r.Status != status || !strings.Contains(r.Body, has) {
		t.Fatalf("%s: got %d %.500s, want %d with %q", what, r.Status, r.Body, status, has)
	}
}

// second puts a second team, with its own participant, in the event.
func second(t *testing.T, k *hacktest.Kit, f hacktest.Fixture, name string) (hacktest.Person, core.Team) {
	t.Helper()
	p := k.Person(t, f.Event.Slug+"-"+name)
	var team core.Team
	k.Tx(t, func(tx *sql.Tx) error {
		ctx := context.Background()
		err := core.AddMember(ctx, tx, f.Event, p.ID, core.Participant, core.StatusIn)
		if err == nil {
			team, err = core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: "Team " + name, CreatorID: p.ID})
		}
		return err
	})
	return p, team
}

func deadlineNow(t *testing.T, k *hacktest.Kit, ev core.Event) {
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.SetDeadline(context.Background(), k.App, tx, ev, sql.NullTime{Time: time.Now().Add(-time.Second), Valid: true})
		return err
	})
}

var full = map[string]any{"title": "Seed Swap", "tagline": "Swap seeds with neighbours.", "problem": "Seeds go to waste.",
	"tools": []string{"Claude"}, "maturity": "working", "video_url": "https://video.example/seed"}

// Card 7: a team edits its card after filling everything and before the
// deadline. At the deadline an entry without its required video shows
// Incomplete in what judges get, and is still judged.
func TestEntryIsWhatIsThereAtTheDeadline(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "night", core.Building)
	bo, boTeam := second(t, k, f, "bo")
	E := "/v1/hack/events/night"

	want(t, "the video is required", k.Call(t, f.Organiser, "PUT", E+"/entry-rules", map[string]any{"fields": map[string]string{"video_url": "required", "site": "optional"}}), 200, `"saved":true`)
	want(t, "ann fills everything", k.Call(t, f.Participant, "PUT", E+"/entry", full), 200, `"status":"ready"`)
	want(t, "ann edits it again", k.Call(t, f.Participant, "PUT", E+"/entry", map[string]any{"title": "Seed Swap 2"}), 200, `"title":"Seed Swap 2"`)
	noVideo := map[string]any{"title": "Bo's", "tagline": "t", "problem": "p", "tools": []string{"Go"}, "maturity": "partial"}
	want(t, "bo has no video", k.Call(t, bo, "PUT", E+"/entry", noVideo), 200, `"status":"missing"`)

	submit := func(p hacktest.Person) testkit.Res { return k.Call(t, p, "POST", E+"/entry/submit", nil) }
	want(t, "missing items named", submit(bo), 422, "Add these first: a video.")
	unsubmitted := k.Call(t, bo, "GET", E+"/entry", nil)
	if strings.Contains(unsubmitted.Body, "submitted_at") {
		t.Fatal("incomplete entry recorded a submit")
	}

	if err := k.App.People.Rename(ctx, f.Participant.ID, "Ann"); err != nil {
		t.Fatal(err)
	}
	readSubmit := func(r testkit.Res) time.Time {
		t.Helper()
		want(t, "confirmed by the teammate", r, 200, `"submitted_by_name":"Ann"`)
		var got struct {
			Entry struct {
				At      time.Time `json:"submitted_at"`
				Changed bool      `json:"changed_since_submit"`
			}
		}
		if err := json.Unmarshal([]byte(r.Body), &got); err != nil || got.Entry.At.IsZero() || got.Entry.Changed {
			t.Fatalf("submit: %s", r.Body)
		}
		return got.Entry.At
	}
	first := readSubmit(submit(f.Participant))
	want(t, "saving the same values leaves the confirmation current", k.Call(t, f.Participant, "PUT", E+"/entry", map[string]any{"title": "Seed Swap 2", "tools": []string{"Claude"}}), 200, `"changed_since_submit":false`)
	if again := readSubmit(submit(f.Participant)); !again.Equal(first) {
		t.Fatal("unchanged repeat replaced the confirmation")
	}
	want(t, "edits remain possible", k.Call(t, f.Participant, "PUT", E+"/entry", map[string]string{"problem": "Still too many seeds."}), 200, `"changed_since_submit":true`)
	if again := readSubmit(submit(f.Participant)); !again.After(first) {
		t.Fatal("later submission did not record the new save")
	}

	deadlineNow(t, k, f.Event)
	want(t, "no submit after deadline", submit(f.Participant), 409, "Your team's entry stopped taking changes at its deadline. Ask the organisers for more time.")
	want(t, "no change after the deadline", k.Call(t, bo, "PUT", E+"/entry", map[string]any{"video_url": "https://v.example/x"}), 409, "submissions_closed")
	status, _ := core.EntryStatuses.Get(ctx, k.App, k.App.DB, f.Event.ID)
	if status[f.Team.ID] != core.EntryReady || status[boTeam.ID] != core.EntryIncomplete {
		t.Fatalf("statuses at the deadline: %v", status)
	}
	judged, _ := core.Judgeable.Get(ctx, k.App, k.App.DB, f.Event.ID)
	if !slices.Contains(judged, boTeam.ID) || !slices.Contains(judged, f.Team.ID) {
		t.Fatalf("judgeable: %v", judged)
	}
	want(t, "the organisers' list", k.Call(t, f.Organiser, "GET", E+"/entries", nil), 200, `"incomplete":1`)
	exported := k.Call(t, f.Organiser, "GET", E+"/export/entries.zip", nil)
	want(t, "entries export", exported, 200, "")
	archive, err := zip.NewReader(strings.NewReader(exported.Body), int64(len(exported.Body)))
	if err != nil {
		t.Fatal(err)
	}
	card, err := archive.Open(boTeam.Slug + "/card.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer card.Close()
	contents, err := io.ReadAll(card)
	if err != nil || !strings.Contains(string(contents), "Bo's") {
		t.Fatalf("unsubmitted team's card: %s (%v)", contents, err)
	}
	want(t, "rules lock at the deadline", k.Call(t, f.Organiser, "PUT", E+"/entry-rules", map[string]any{"fields": map[string]string{"code_url": "required"}}), 409, "rules_locked")
}

// Card 8 and R2: a team given one extra hour can change its entry and
// publish its site for that hour while every other team is locked;
// starting Judging closes it too.
func TestExtraTimeForOneTeamUntilJudging(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "dawn", core.Building)
	bo, boTeam := second(t, k, f, "bo")
	E := "/v1/hack/events/dawn"
	deadlineNow(t, k, f.Event)

	later := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	want(t, "only an organiser gives time", k.Call(t, f.Participant, "PUT", E+"/teams/"+f.Team.Slug+"/deadline", map[string]any{"deadline": later}), 404, "event_not_found")
	want(t, "one more hour", k.Call(t, f.Organiser, "PUT", E+"/teams/"+f.Team.Slug+"/deadline", map[string]any{"deadline": later}), 200, `"extended":true`)
	want(t, "ann's entry is open", k.Call(t, f.Participant, "PUT", E+"/entry", full), 200, `"editable":true`)
	want(t, "ann publishes", k.Call(t, f.Participant, "PUT", "/v1/sites/"+f.Team.Slug+"?owner=dawn", map[string]any{"files": map[string]string{"index.html": "hi"}}), 200, `"version":1`)
	want(t, "bo is locked", k.Call(t, bo, "PUT", E+"/entry", full), 409, "submissions_closed")
	want(t, "bo cannot publish", k.Call(t, bo, "PUT", "/v1/sites/"+boTeam.Slug+"?owner=dawn", map[string]any{"files": map[string]string{"index.html": "hi"}}), 409, "site_frozen")

	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	want(t, "Judging closes ann's extra time", k.Call(t, f.Participant, "PUT", E+"/entry", map[string]any{"title": "late"}), 409, "submissions_closed")
	want(t, "and her site", k.Call(t, f.Participant, "PUT", "/v1/sites/"+f.Team.Slug+"?owner=dawn", map[string]any{"files": map[string]string{"index.html": "late"}}), 409, "site_frozen")
}

// Card 11: a participant sees no other entries in Building, and all of
// them in Judging, with no scores.
func TestOtherEntriesFromJudging(t *testing.T) {
	k := hacktest.Start(t)
	ctx := context.Background()
	f := k.Event(t, "noon", core.Building)
	bo, _ := second(t, k, f, "bo")
	E := "/v1/hack/events/noon"
	want(t, "ann's card", k.Call(t, f.Participant, "PUT", E+"/entry", full), 200, "ready")
	want(t, "bo's card", k.Call(t, bo, "PUT", E+"/entry", map[string]any{"title": "Bo's thing"}), 200, "missing")
	want(t, "nothing in Building", k.Call(t, f.Participant, "GET", E+"/submissions", nil), 409, "submissions_not_open")

	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	r := k.Call(t, f.Participant, "GET", E+"/submissions", nil)
	want(t, "every entry in Judging", r, 200, "Bo's thing")
	if !strings.Contains(r.Body, "Seed Swap") || strings.Contains(r.Body, "score") {
		t.Fatalf("submissions: %s", r.Body)
	}
}
