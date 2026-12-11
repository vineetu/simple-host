package assistant_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// Ask streams from the configured endpoint and sends only the caller’s event facts.
func TestAskStreams(t *testing.T) {
	var asked struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Messages []struct{ Role, Content string }
	}
	var auth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if r.URL.Path != "/v1/chat/completions" || json.NewDecoder(r.Body).Decode(&asked) != nil {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, piece := range []string{"Yes, open ", "[Sign-up](/e/night/manage)."} {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", piece)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":900,\"completion_tokens\":20}}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()

	k := hacktest.Start(t)
	f := k.Event(t, "night", core.Building)
	question := map[string]any{"messages": []map[string]string{{"role": "user", "content": "Can people sign up now?"}}, "screen": "organiser-overview"}

	if r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night/assistant", nil); r.Status != 200 || !strings.Contains(r.Body, `"enabled":false`) {
		t.Fatalf("off: %d %s", r.Status, r.Body)
	}
	if r := k.Call(t, f.Organiser, "POST", "/v1/hack/events/night/assistant", question); r.Status != 404 || !strings.Contains(r.Body, `"code":"assistant_off"`) {
		t.Fatalf("ask while off: %d %s", r.Status, r.Body)
	}

	c := core.Defaults()
	c.Assistant.URL, c.Assistant.Model, c.Assistant.Key = upstream.URL+"/v1", "fake-model", "secret-key"
	core.Configure(c)
	defer core.Configure(core.Defaults())

	r := k.Call(t, f.Organiser, "POST", "/v1/hack/events/night/assistant", question)
	if r.Status != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("ask: %d %s", r.Status, r.Body)
	}
	want := `data: {"delta":"Yes, open "}` + "\n\n" + `data: {"delta":"[Sign-up](/e/night/manage)."}` + "\n\n" + `data: {"done":true,"remaining_today":29}` + "\n\n"
	if r.Body != want {
		t.Errorf("stream:\n%s\nwant:\n%s", r.Body, want)
	}
	if asked.Model != "fake-model" || !asked.Stream || auth != "Bearer secret-key" || len(asked.Messages) != 2 ||
		asked.Messages[0].Role != "system" || !strings.Contains(asked.Messages[0].Content, `"name":"Event night"`) ||
		asked.Messages[1].Content != "Can people sign up now?" {
		t.Errorf("what the upstream was asked: %+v (auth %q)", asked, auth)
	}
	if strings.Contains(asked.Messages[0].Content, f.Organiser.Email) {
		t.Errorf("the prompt carries the organiser's email")
	}
	if r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night/assistant", nil); !strings.Contains(r.Body, `"used_today":1`) {
		t.Errorf("status after one question: %s", r.Body)
	}
	testMemberAnswers(t, k, f, func() string { return asked.Messages[0].Content })
	question["screen"] = "judge-home"
	question["messages"].([]map[string]string)[0]["content"] = "How many teams do I have left?"
	for _, stage := range []string{core.Building, core.Results, core.Ended} {
		k.Exec(t, "UPDATE hack_events SET stage = $2 WHERE id = $1", f.Event.ID, stage)
		r := k.Call(t, f.Judge, "POST", "/v1/hack/events/night/assistant", question)
		prompt := asked.Messages[0].Content
		beforeJudging := stage == core.Building
		if r.Status != 200 || strings.Contains(prompt, `"teams left to score"`) != beforeJudging ||
			strings.Contains(prompt, "None yet: scoring opens when the organiser starts judging.") != beforeJudging {
			t.Errorf("unexpected judge scoring availability at %s (HTTP %d)", stage, r.Status)
		}
	}
}

func testMemberAnswers(t *testing.T, k *hacktest.Kit, f hacktest.Fixture, system func() string) {
	t.Helper()
	ctx := context.Background()
	const event = "/v1/hack/events/night"
	const route = event + "/assistant"
	const entryText = "Private card from the other team"
	const judgeNote = "Private assessment of this entry"
	other := k.Person(t, "other")
	deadline := sql.NullTime{Valid: true, Time: time.Date(2035, 7, 8, 14, 25, 0, 0, time.UTC)}
	k.Tx(t, func(tx *sql.Tx) error {
		if err := core.AddMember(ctx, tx, f.Event, other.ID, core.Participant, core.StatusIn); err != nil {
			return err
		}
		if _, err := core.CreateTeam(ctx, k.App, tx, f.Event, core.NewTeam{Name: "Second team", CreatorID: other.ID}); err != nil {
			return err
		}
		_, err := core.SetTeamDeadline(ctx, k.App, tx, f.Event, f.Team, deadline)
		return err
	})
	call := func(p hacktest.Person, method, path string, body any, status int) string {
		t.Helper()
		r := k.Call(t, p, method, path, body)
		if r.Status != status {
			t.Fatalf("%s %s: %d %s", method, path, r.Status, r.Body)
		}
		return r.Body
	}
	call(f.Organiser, "PATCH", event, map[string]string{"judging_ends_at": "2035-07-10T18:30:00Z"}, 200)
	call(other, "PUT", event+"/entry", map[string]string{"title": entryText}, 200)
	call(f.Participant, "PUT", event+"/entry", map[string]any{"title": "Our project", "tagline": "A working app", "problem": "Paper waste", "maturity": "working", "tools": []string{"Go"}, "video_url": "https://video.example/ours"}, 200)
	submit := call(f.Participant, "POST", event+"/entry/submit", nil, 200)
	var submitted struct {
		Entry struct {
			At time.Time `json:"submitted_at"`
		}
	}
	if err := json.Unmarshal([]byte(submit), &submitted); err != nil || submitted.Entry.At.IsZero() {
		t.Fatal(submit)
	}
	k.Tx(t, func(tx *sql.Tx) error {
		_, err := core.MoveStage(ctx, k.App, tx, f.Event.ID, core.Judging)
		return err
	})
	var rubric struct{ Criteria []struct{ ID string } }
	raw := call(f.Judge, "GET", event+"/rubric", nil, 200)
	if err := json.Unmarshal([]byte(raw), &rubric); err != nil || len(rubric.Criteria) == 0 {
		t.Fatal(raw)
	}
	var scores []map[string]any
	for _, c := range rubric.Criteria {
		scores = append(scores, map[string]any{"criterion_id": c.ID, "points": 3})
	}
	call(f.Judge, "PUT", event+"/judge/scores/"+f.Team.ID, map[string]any{"scores": scores, "comment": judgeNote}, 200)

	question := map[string]any{"messages": []map[string]string{{"role": "user", "content": "What do I do here?"}}}
	for _, tc := range []struct {
		p            hacktest.Person
		role, screen string
		want, absent []string
	}{
		{f.Participant, "participant", "participant-entry", []string{`"team":"Team Ann"`, `"entry complete":true`, submitted.Entry.At.UTC().Format("Mon 2 Jan 2006, 3:04 pm"), deadline.Time.Format("Mon 2 Jan 2006, 3:04 pm"), "Submit entry"}, []string{"teams left to score", "/judge?"}},
		{f.Judge, "judge", "judge-home", []string{`"teams left to score":1`, `"judging closes":"Tue 10 Jul 2035, 6:30 pm UTC"`, "Save & next"}, []string{"Team Ann", "entry complete", "/team?"}},
	} {
		question["screen"] = tc.screen
		if body := call(tc.p, "GET", route, nil, 200); !strings.Contains(body, `"daily_limit":10`) {
			t.Fatal(body)
		}
		answer := call(tc.p, "POST", route, question, 200)
		if !strings.Contains(answer, `"remaining_today":9`) || !strings.Contains(answer, `"delta"`) {
			t.Fatal(answer)
		}
		prompt := system()
		for _, want := range append(tc.want, "ROLE: "+tc.role, "CURRENT SCREEN:", `"entry rules"`, `"tracks"`, "I can help with this event and with using Simple Hack.") {
			if !strings.Contains(prompt, want) {
				t.Errorf("%s prompt missing %q", tc.role, want)
			}
		}
		for _, secret := range append(tc.absent, entryText, judgeNote, rubric.Criteria[0].ID, other.Email, f.Organiser.Email, `"points"`, `"ranking"`, `"team_finding"`, "/manage") {
			if strings.Contains(prompt, secret) {
				t.Errorf("%s prompt contains %q", tc.role, secret)
			}
		}
	}
	question["screen"] = "participant-entry"
	for i := 1; i < 10; i++ {
		call(f.Participant, "POST", route, question, 200)
	}
	if body := call(f.Participant, "POST", route, question, 429); !strings.Contains(body, `"code":"daily_limit"`) {
		t.Fatal(body)
	}
	outsider := k.Person(t, "outsider")
	refused := func(p hacktest.Person, status int, code string) {
		t.Helper()
		for _, method := range []string{"GET", "POST"} {
			if body := call(p, method, route, nil, status); !strings.Contains(body, `"code":"`+code+`"`) {
				t.Fatal(body)
			}
		}
	}
	refused(hacktest.Person{Browser: k.Browser()}, 401, "sign_in")
	refused(outsider, 404, "event_not_found")
	k.Tx(t, func(tx *sql.Tx) error {
		return core.AddMember(ctx, tx, f.Event, outsider.ID, core.Participant, core.StatusWaiting)
	})
	refused(outsider, 403, "application_waiting")
	k.Tx(t, func(tx *sql.Tx) error {
		return core.UpdateMember(ctx, tx, f.Event.ID, outsider.ID, core.StatusTurnedDown)
	})
	refused(outsider, 403, "application_turned_down")
	k.Tx(t, func(tx *sql.Tx) error { return core.RemoveMember(ctx, k.App, tx, f.Event, outsider.ID) })
	refused(outsider, 404, "event_not_found")
}
