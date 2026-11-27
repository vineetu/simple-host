// Package assistant is the organiser's Ask helper (HK3 SPEC b1 assistant,
// kept by decision 4): an organiser asks about their event's screens and
// settings and gets a short answer, streamed, from the one OpenAI-compatible
// endpoint the program is configured with (core.Conf().Assistant, through
// a.Streaming). GET E/assistant is its status; POST asks. Each organiser has
// a daily number of questions and every event together a monthly budget
// (use.go). It is off unless the endpoint and model are set. It has no tool:
// it stays on the website.
package assistant

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"simplehost/app"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// Schema is the package's table (hack_assistant_use).
//
//go:embed schema.sql
var Schema string

// Mount mounts the status and the question.
func Mount(a *app.App, r *core.Router) {
	r.Handle("assistant", "GET /v1/hack/events/{slug}/assistant", func(w http.ResponseWriter, req *http.Request) error {
		x, err := organiser(a, req)
		if err != nil {
			return err
		}
		if !on() {
			web.JSON(w, http.StatusOK, map[string]any{"enabled": false})
			return nil
		}
		s, err := status(req.Context(), a, x.PersonID)
		if err != nil {
			return err
		}
		web.JSON(w, http.StatusOK, s)
		return nil
	})
	r.Handle("assistant", "POST /v1/hack/events/{slug}/assistant", func(w http.ResponseWriter, req *http.Request) error {
		return ask(a, w, req)
	})
}

func on() bool {
	c := core.Conf().Assistant
	return strings.TrimSpace(c.URL) != "" && strings.TrimSpace(c.Model) != ""
}

var (
	errOff     = web.Refuse(http.StatusNotFound, "assistant_off", "The Ask helper is not set up on this server. Use the next step on Overview instead.")
	errBadBody = web.Refuse(http.StatusBadRequest, "bad_json", `Send {"messages": [{"role": "user", "content": "your question"}]}.`)
)

// organiser is the caller, who must organise the event, which must not be
// taken down.
func organiser(a *app.App, r *http.Request) (core.Access, error) {
	x, err := core.Caller(a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return x, err
	}
	if x.Event.TakenDown() {
		return x, core.ErrTakenDown
	}
	return x, nil
}

// question is the body: the conversation so far, and the screen and tab it
// is asked from (navigation ids; anything longer than 64 is dropped).
type question struct {
	Messages []message `json:"messages"`
	Screen   string    `json:"screen"`
	Tab      string    `json:"tab"`
}

func ask(a *app.App, w http.ResponseWriter, r *http.Request) error {
	x, err := organiser(a, r)
	if err != nil {
		return err
	}
	if !on() {
		return errOff
	}
	var in question
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in) != nil {
		return errBadBody
	}
	if len(in.Screen) > 64 {
		in.Screen = ""
	}
	if len(in.Tab) > 64 {
		in.Tab = ""
	}
	if bad := check(in.Messages); bad != nil {
		return answerRefusal(w, bad)
	}
	ctx := r.Context()
	now := core.Now()
	system, err := prompt(ctx, a, asking{Event: x.Event, Person: x.PersonID, Screen: in.Screen, Tab: in.Tab}, now)
	if err != nil {
		return err
	}
	full, size := append([]message{{Role: "system", Content: system}}, in.Messages...), len(system)
	for _, m := range in.Messages {
		size += len(m.Content)
	}
	reserved := cost(size/bytesPerToken, maxTokens)
	if err := reserve(ctx, a, x.PersonID, now, reserved); err != nil {
		var ref *refusal
		if errors.As(err, &ref) {
			return answerRefusal(w, ref)
		}
		return err
	}

	s := &sse{w: w, rc: http.NewResponseController(w)}
	var text strings.Builder
	c := core.Conf().Assistant
	used, streamErr := stream(ctx, a.Streaming, c.URL, c.Model, c.Key, c.Effort, full, func(delta string) {
		text.WriteString(delta)
		s.send(map[string]any{"delta": delta})
	})
	after, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if streamErr != nil {
		if ctx.Err() == nil { // not the organiser going away
			log.Printf("hack: assistant provider: %v", streamErr)
			if text.Len() == 0 {
				if err := refund(after, a, x.PersonID, now, reserved); err != nil {
					log.Printf("hack: assistant refund: %v", err)
				}
			}
		}
		return s.fail(providerFailed)
	}
	if used.Prompt > 0 || used.Completion > 0 {
		if err := settle(after, a, x.PersonID, now, cost(used.Prompt, used.Completion)-reserved); err != nil {
			log.Printf("hack: assistant settle: %v", err)
		}
	}
	// A provider can finish cleanly with only blanks (a reasoning model
	// that spent every token thinking).
	if strings.TrimSpace(text.String()) == "" {
		log.Printf("hack: assistant provider: an empty answer")
		return s.fail(providerFailed)
	}
	n, err := usedToday(after, a.DB, x.PersonID, day(now))
	if err != nil {
		log.Printf("hack: assistant used today: %v", err)
	}
	s.send(map[string]any{"done": true, "remaining_today": max(c.Daily-n, 0)})
	return nil
}

// check is the conversation's shape: 1 to 20 turns, the last the
// organiser's; each of theirs 1 to 2000 characters after trimming, the
// assistant's cut to 2000; 12000 in all.
func check(ms []message) *refusal {
	bad := func(m string) *refusal { return &refusal{Code: "bad_request", Message: m} }
	if len(ms) < 1 || len(ms) > 20 {
		return bad("Send 1 to 20 messages.")
	}
	if ms[len(ms)-1].Role != "user" {
		return bad(`Make the last message the organiser's, with role "user".`)
	}
	total := 0
	for i := range ms {
		ms[i].Content = strings.TrimSpace(ms[i].Content)
		switch ms[i].Role {
		case "user":
			n := utf8.RuneCountInString(ms[i].Content)
			if n < 1 || n > 2000 {
				return bad("Keep each question to 1 to 2000 characters.")
			}
			total += n
		case "assistant":
			if r := []rune(ms[i].Content); len(r) > 2000 {
				ms[i].Content = string(r[:2000])
			}
			total += utf8.RuneCountInString(ms[i].Content)
		default:
			return bad(`Give each message the role "user" or "assistant".`)
		}
	}
	if total > 12000 {
		return bad("The conversation is too long. Start a new one.")
	}
	return nil
}

// answerRefusal answers a refusal before any answer has streamed, in the
// platform's form {code, fix}, with what is left today or when the budget is
// back.
func answerRefusal(w http.ResponseWriter, ref *refusal) error {
	status := http.StatusBadRequest
	body := map[string]any{"code": ref.Code, "fix": ref.Message}
	switch ref.Code {
	case "daily_limit":
		status, body["remaining_today"] = http.StatusTooManyRequests, ref.RemainingToday
	case "monthly_budget":
		status, body["resets"] = http.StatusTooManyRequests, ref.Resets
	case "provider_error":
		status = http.StatusBadGateway
	}
	web.JSON(w, status, body)
	return nil
}

// sse is the answer as server-sent events: data lines of JSON, flushed one
// by one (through the response controller, which reaches the platform's
// wrapped writer).
type sse struct {
	w       http.ResponseWriter
	rc      *http.ResponseController
	started bool
}

func (s *sse) send(v any) {
	if !s.started {
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Accel-Buffering", "no")
		s.w.WriteHeader(http.StatusOK)
		s.started = true
	}
	b, _ := json.Marshal(v)
	fmt.Fprintf(s.w, "data: %s\n\n", b)
	s.rc.Flush()
}

// fail ends a question that went wrong: as a refusal when nothing streamed
// yet, else as the stream's one error event.
func (s *sse) fail(ref *refusal) error {
	if !s.started {
		return answerRefusal(s.w, ref)
	}
	s.send(map[string]any{"error": ref.Code, "message": ref.Message})
	return nil
}
