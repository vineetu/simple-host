package content

// content's plugs: the tracks, the look, the website mode and which parts
// of the page are filled; and the page's words and look, which PATCH E sets
// and GET E shows.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

func init() {
	core.Tracks.Provide("content", func(ctx context.Context, _ *app.App, q db.Q, eventID string) ([]core.Track, error) {
		return tracks(ctx, q, eventID)
	})
	core.WebsiteMode.Provide("content", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (string, error) {
		p, err := read(ctx, q, eventID)
		return p.WebsiteMode, err
	})
	core.EventLook.Provide("content", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (core.Look, error) {
		ev, err := core.EventByID(ctx, q, eventID)
		if err != nil {
			return core.Look{}, err
		}
		p, err := read(ctx, q, eventID)
		return look(ev, p), err
	})
	core.PageReady.Provide("content", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (core.PageFilled, error) {
		p, err := read(ctx, q, eventID)
		return filled(p), err
	})
	core.DueCues.Provide("content", func(ctx context.Context, a *app.App, q db.Q, eventID string) (map[string]core.Cue, error) {
		ev, err := core.EventByID(ctx, q, eventID)
		if err != nil {
			return nil, err
		}
		p, err := read(ctx, q, eventID)
		if err != nil {
			return nil, err
		}
		in := fixedInputs{Event: ev, Organiser: true}
		if in.JudgingCloses, err = core.JudgingClosesAt.Get(ctx, a, q, eventID); err != nil {
			return nil, err
		}
		return dueCues(p.Doc.Schedule, fixedSchedule(in), location(ev), core.Now()), nil
	})

	words(core.Tagline, "tagline", 0, 200, true, func(p Page) string { return p.Tagline })
	words(core.About, "about", 0, 10000, false, func(p Page) string { return p.About })
	words(core.RulesText, "rules", 0, 10000, false, func(p Page) string { return p.Rules })
	words(core.Prizes, "prizes", 0, 5000, false, func(p Page) string { return p.Prizes })
	words(core.CocText, "coc_text", 0, 10000, false, func(p Page) string { return p.CocText })
	choice(core.AccentColor, "accent_color", crayonNames(), "Choose one of red, teal, indigo, orange, yellow, grass or blush, or leave it empty for automatic.",
		func(p Page) string { return p.AccentColor })
	choice(core.Theme, "theme", Themes, "Choose poster, confetti, boardroom, garden or terminal, or leave it empty for the classic look.",
		func(p Page) string { return p.Theme })
	core.OverallPrizes.Own("content", func(_ core.Event, v []string) ([]string, error) {
		if len(v) > 3 {
			return nil, web.Refuse(http.StatusBadRequest, "too_many_prizes", "Name prizes for first, second and third place at most.")
		}
		out := make([]string, len(v))
		for i, s := range v {
			var err error
			if out[i], err = line(s, "overall prize", 0, 200); err != nil {
				return nil, err
			}
		}
		return out, nil
	}, func(ctx context.Context, tx *sql.Tx, ev core.Event, v []string) error {
		b, _ := json.Marshal(v)
		return set(ctx, tx, ev.ID, "overall_prizes", b)
	}, func(ctx context.Context, q db.Q, eventID string) ([]string, error) {
		p, err := read(ctx, q, eventID)
		return p.OverallPrizes, err
	})
}

// words owns one of the page's texts, stored in its column.
func words(s *core.Setting[string], col string, min, max int, oneLine bool, get func(Page) string) {
	field := strings.ReplaceAll(col, "_text", "")
	s.Own("content", func(_ core.Event, v string) (string, error) {
		if oneLine {
			return line(v, field, min, max)
		}
		return text(v, field, min, max)
	}, func(ctx context.Context, tx *sql.Tx, ev core.Event, v string) error {
		return set(ctx, tx, ev.ID, col, v)
	}, func(ctx context.Context, q db.Q, eventID string) (string, error) {
		p, err := read(ctx, q, eventID)
		return get(p), err
	})
}

// choice owns one of the look's choices: one of names, or "".
func choice(s *core.Setting[string], col string, names []string, fix string, get func(Page) string) {
	s.Own("content", func(_ core.Event, v string) (string, error) {
		if v != "" && !slices.Contains(names, v) {
			return "", web.Refuse(http.StatusBadRequest, "bad_"+col, fix)
		}
		return v, nil
	}, func(ctx context.Context, tx *sql.Tx, ev core.Event, v string) error {
		return set(ctx, tx, ev.ID, col, v)
	}, func(ctx context.Context, q db.Q, eventID string) (string, error) {
		p, err := read(ctx, q, eventID)
		return get(p), err
	})
}

// look is how the event shows itself.
func look(ev core.Event, p Page) core.Look {
	l := core.Look{Theme: p.Theme, AccentColor: p.AccentColor, Color: Color(ev.Slug, p.AccentColor), HasIcon: p.IconMediaType != "", IconType: p.IconMediaType}
	if p.IconChangedAt.Valid {
		l.IconVersion = strconv.FormatInt(p.IconChangedAt.Time.UnixMilli(), 36)
	}
	return l
}

// filled is which optional parts of the page are filled, as the checklist
// counts them: words in about and prizes, a schedule row with a time range,
// a question with an answer, a named sponsor.
func filled(p Page) core.PageFilled {
	f := core.PageFilled{About: strings.TrimSpace(p.About) != "", Prizes: strings.TrimSpace(p.Prizes) != ""}
	for _, r := range p.Doc.Schedule {
		a, e1 := time.Parse(time.RFC3339, r.StartAt)
		b, e2 := time.Parse(time.RFC3339, r.EndAt)
		f.Schedule = f.Schedule || strings.TrimSpace(r.Title) != "" && e1 == nil && e2 == nil && b.After(a)
	}
	for _, q := range p.Doc.FAQ {
		f.FAQ = f.FAQ || strings.TrimSpace(q.Question) != "" && strings.TrimSpace(q.Answer) != ""
	}
	for _, s := range p.Doc.Sponsors {
		f.Sponsors = f.Sponsors || strings.TrimSpace(s.Name) != ""
	}
	return f
}

// The look's choices: the accent crayons and the whole-page themes.

// Themes are the event page's whole-page looks ("" is Classic).
var Themes = []string{"poster", "confetti", "boardroom", "garden", "terminal"}

// crayons are the accent colours an organiser chooses from, by stored name.
var crayons = []struct{ Name, Color string }{
	{"red", "#d15d48"}, {"teal", "#267b79"}, {"indigo", "#4a49a8"},
	{"orange", "#e9a45f"}, {"yellow", "#f2c94c"}, {"grass", "#86ab74"}, {"blush", "#ee8f92"},
}

func crayonNames() []string {
	out := make([]string, len(crayons))
	for i, c := range crayons {
		out[i] = c.Name
	}
	return out
}

// Color is the event's accent: the chosen crayon, else a steady one picked
// from the slug.
func Color(slug, choice string) string {
	for _, c := range crayons {
		if choice == c.Name {
			return c.Color
		}
	}
	n := 0
	for _, c := range slug {
		n += int(c)
	}
	return crayons[n%len(crayons)].Color
}

// ink is the text colour that reads on the accent: teal and indigo need
// white, the rest the dark ink.
func ink(color string) string {
	if color == "#267b79" || color == "#4a49a8" {
		return "#fff"
	}
	return "#141413"
}

// IconURL is the event icon's address (a lettered circle when none is set).
func IconURL(a *app.App, slug, version string) string {
	u := core.Origin(a) + "/v1/hack/events/" + slug + "/icon"
	if version != "" {
		u += "?v=" + version
	}
	return u
}
