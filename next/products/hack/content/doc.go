package content

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"simplehost/core/web"
	"simplehost/products/hack/core/rules/hackevents"
)

// The content document (PUT E/content): sponsors, FAQ and the organiser's
// schedule. A schedule row may line up with one of the organiser's moves
// (its prompt); the next step shows it as a hint, and nothing moves by
// itself (R3).

// Sponsor is one sponsor of the event.
type Sponsor struct {
	Name     string `json:"name"`
	Tier     string `json:"tier"`
	LogoData string `json:"logo_data"`
	URL      string `json:"url"`
}

// FAQ is one question and its answer.
type FAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// ScheduleItem is one row of the organiser's schedule.
type ScheduleItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StartAt     string `json:"start_at"`
	EndAt       string `json:"end_at"`
	// Prompt is the move this row lines up with (ScheduleMoves), or empty.
	Prompt string `json:"prompt,omitempty"`
	// Fixed is never stored: the fixed rows come from the event's times.
	Fixed bool `json:"fixed,omitempty"`
}

// Doc is the event's content document.
type Doc struct {
	Sponsors []Sponsor      `json:"sponsors"`
	FAQ      []FAQ          `json:"faq"`
	Schedule []ScheduleItem `json:"schedule"`
}

// ScheduleMoves are the moves a schedule row may prompt, with the button
// each one names (six stages: no "close entries").
var ScheduleMoves = map[string]string{
	"open":            "Open sign-up",
	"building":        "Start building",
	"judging":         "Start judging",
	"results":         "Finish judging",
	"publish_results": "Publish results",
}

// publicSchedule is the schedule without the organiser's prompts.
func publicSchedule(items []ScheduleItem) []ScheduleItem {
	out := make([]ScheduleItem, len(items))
	for i, it := range items {
		it.Prompt = ""
		out[i] = it
	}
	return out
}

// cleanDoc checks every item and stores the schedule's times in UTC, read in
// the event's zone; fixed rows sent back are dropped.
func cleanDoc(d Doc, zone string) (Doc, error) {
	editable := []ScheduleItem{}
	for _, s := range d.Schedule {
		if !s.Fixed {
			editable = append(editable, s)
		}
	}
	d.Schedule = editable
	if d.Sponsors == nil {
		d.Sponsors = []Sponsor{}
	}
	if d.FAQ == nil {
		d.FAQ = []FAQ{}
	}
	if len(d.Sponsors) > 20 || len(d.FAQ) > 30 || len(d.Schedule) > 100 {
		return d, web.Refuse(http.StatusBadRequest, "too_many_items", "Keep to 20 sponsors, 30 questions and 100 schedule rows.")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	for i := range d.Sponsors {
		if err := d.Sponsors[i].clean(); err != nil {
			return d, err
		}
	}
	for i := range d.FAQ {
		if err := d.FAQ[i].clean(); err != nil {
			return d, err
		}
	}
	for i := range d.Schedule {
		if err := d.Schedule[i].clean(loc); err != nil {
			return d, err
		}
	}
	return d, nil
}

func (s *Sponsor) clean() (err error) {
	if s.Name, err = line(s.Name, "sponsor name", 1, 100); err != nil {
		return err
	}
	if s.Tier, err = line(s.Tier, "sponsor tier", 0, 60); err != nil {
		return err
	}
	if s.URL != "" && !httpsURL(s.URL) {
		return web.Refuse(http.StatusBadRequest, "bad_sponsor_url", "Give the sponsor's website as an https:// address.")
	}
	if !logoValid(s.LogoData) {
		return web.Refuse(http.StatusBadRequest, "bad_logo", "Use a PNG, JPEG or WebP logo under 128 KB.")
	}
	return nil
}

func (f *FAQ) clean() (err error) {
	if f.Question, err = line(f.Question, "question", 1, 200); err != nil {
		return err
	}
	f.Answer, err = text(f.Answer, "answer", 1, 2000)
	return err
}

func (s *ScheduleItem) clean(loc *time.Location) (err error) {
	if s.Title, err = line(s.Title, "schedule title", 1, 120); err != nil {
		return err
	}
	if s.Description, err = text(s.Description, "schedule description", 0, 500); err != nil {
		return err
	}
	start, err := ParseTime(s.StartAt, loc)
	if err != nil {
		return err
	}
	end, err := ParseTime(s.EndAt, loc)
	if err != nil {
		return err
	}
	if !end.After(start) {
		return web.Refuse(http.StatusBadRequest, "bad_schedule", "Make each schedule row end after it starts.")
	}
	if _, known := ScheduleMoves[s.Prompt]; s.Prompt != "" && !known {
		return web.Refuse(http.StatusBadRequest, "bad_schedule_prompt", "Leave the prompt empty, or use open, building, judging, results or publish_results.")
	}
	s.StartAt, s.EndAt = start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339)
	return nil
}

var errTime = web.Refuse(http.StatusBadRequest, "bad_time", "Give times as 2026-11-20T09:00 in the event's time zone, or as RFC 3339.")

// ParseTime reads a time: YYYY-MM-DD, a wall-clock YYYY-MM-DDTHH:MM[:SS]
// in loc (as a datetime-local field sends it), or RFC 3339.
func ParseTime(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) == 10 {
		if t, err := time.ParseInLocation("2006-01-02", s, loc); err == nil {
			return t, nil
		}
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05"} {
		if len(s) == len(layout) {
			if t, err := time.ParseInLocation(layout, s, loc); err == nil && t.In(loc).Format(layout) == s {
				return t, nil
			}
		}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, errTime
	}
	return t, nil
}

// line and text are the rules' one-line and many-line checks, refused as a
// plain sentence.
func line(s, field string, min, max int) (string, error) {
	v, e := hackevents.Line(s, strings.ReplaceAll(field, " ", "_"), min, max)
	return v, refusal(e)
}

func text(s, field string, min, max int) (string, error) {
	v, e := hackevents.Text(s, strings.ReplaceAll(field, " ", "_"), min, max)
	return v, refusal(e)
}

// refusal is a rule's validation error as a plain sentence (nil for none).
func refusal(e *hackevents.ValidationError) error {
	if e == nil {
		return nil
	}
	m := []rune(strings.TrimSuffix(strings.ReplaceAll(e.Message, "_", " "), "."))
	if len(m) > 0 {
		m[0] = unicode.ToUpper(m[0])
	}
	return web.Refuse(http.StatusBadRequest, e.Code, string(m)+".")
}

// httpsURL is an https address with a host and no credentials, at most 500 bytes.
func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && len(s) <= 500
}

// logoValid accepts "" or a base64 PNG, JPEG or WebP data address of at
// most 128 KB whose bytes match its declared type.
func logoValid(s string) bool {
	if s == "" {
		return true
	}
	const prefix = "data:image/"
	if !strings.HasPrefix(s, prefix) || len(s) > 180000 {
		return false
	}
	i := strings.Index(s, ";base64,")
	if i < 0 {
		return false
	}
	kind := s[len(prefix):i]
	if kind != "png" && kind != "jpeg" && kind != "webp" {
		return false
	}
	b, err := base64.StdEncoding.DecodeString(s[i+8:])
	return err == nil && len(b) > 0 && len(b) <= 128<<10 && http.DetectContentType(b) == "image/"+kind
}
