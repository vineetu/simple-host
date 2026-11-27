package assistant_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// The Ask helper (decision 4): an organiser's question streams back the
// answer of the one configured endpoint (here a fake upstream), with what
// is left today; nobody but an organiser may ask; with no endpoint set it
// is off.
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
	f := k.Event(t, "night", core.Open)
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
		asked.Messages[0].Role != "system" || !strings.Contains(asked.Messages[0].Content, "name: Event night") ||
		asked.Messages[1].Content != "Can people sign up now?" {
		t.Errorf("what the upstream was asked: %+v (auth %q)", asked, auth)
	}
	if strings.Contains(asked.Messages[0].Content, f.Organiser.Email) {
		t.Errorf("the prompt carries the organiser's email")
	}
	if r := k.Call(t, f.Organiser, "GET", "/v1/hack/events/night/assistant", nil); !strings.Contains(r.Body, `"used_today":1`) {
		t.Errorf("status after one question: %s", r.Body)
	}
	for _, p := range []hacktest.Person{f.Participant, f.Judge} {
		if r := k.Call(t, p, "POST", "/v1/hack/events/night/assistant", question); r.Status != 404 {
			t.Errorf("%s asked: %d %s", p.Email, r.Status, r.Body)
		}
	}
}
