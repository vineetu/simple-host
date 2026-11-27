package content

import (
	"database/sql"
	"sort"
	"time"

	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// The fixed schedule rows: the event's real times as schedule rows, shown
// with the organiser's own schedule in GET E/content, E/public and the event
// page.

// FixedRow is one fixed row.
type FixedRow struct {
	Key         string  `json:"key"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	StartAt     string  `json:"start_at"`
	EndAt       *string `json:"end_at"`
	AllDay      bool    `json:"all_day"`
	Fixed       bool    `json:"fixed"`
	SetIn       string  `json:"set_in"`
	Prompt      string  `json:"prompt,omitempty"`
}

// fixedInputs is what the fixed rows are made from.
type fixedInputs struct {
	Event         core.Event
	JudgingCloses sql.NullTime
	PublishedAt   time.Time  // zero: not published
	Team          *core.Team // the caller's team, for its own deadline
	Organiser     bool
}

func location(ev core.Event) *time.Location {
	loc, err := time.LoadLocation(ev.TimeZone)
	if err != nil || ev.TimeZone == "" {
		return time.UTC
	}
	return loc
}

func fixedSchedule(in fixedInputs) []FixedRow {
	ev := in.Event
	loc := location(ev)
	stamp := func(t time.Time) string { return t.UTC().Format(time.RFC3339) }
	rows := []FixedRow{}
	add := func(r FixedRow) {
		r.Fixed = true
		if !in.Organiser {
			r.Prompt = ""
		}
		rows = append(rows, r)
	}
	if ev.StartsAt.Valid {
		r := FixedRow{Key: "event_start", Title: "Event starts", StartAt: stamp(ev.StartsAt.Time), SetIn: "basics"}
		r.AllDay = hackevents.Midnight(ev.StartsAt.Time, loc)
		if !r.AllDay {
			r.Prompt = "building"
		}
		add(r)
	}
	if ev.EndsAt.Valid {
		r := FixedRow{Key: "event_end", Title: "Event ends", StartAt: stamp(ev.EndsAt.Time), SetIn: "basics"}
		r.AllDay = hackevents.Midnight(ev.EndsAt.Time, loc)
		add(r)
	}
	if in.Team != nil && in.Team.OwnDeadline.Valid {
		add(FixedRow{Key: "team_deadline", Title: "Entries due for your team", Description: "Your team was given more time.",
			StartAt: stamp(in.Team.OwnDeadline.Time), SetIn: "entries"})
	} else if ev.Deadline.Valid {
		add(FixedRow{Key: "entry_deadline", Title: "Entries due", StartAt: stamp(ev.Deadline.Time), SetIn: "entries", Prompt: "judging"})
	}
	if in.JudgingCloses.Valid {
		add(FixedRow{Key: "judging_end", Title: "Judging closes", StartAt: stamp(in.JudgingCloses.Time), SetIn: "judging", Prompt: "results"})
	}
	if !in.PublishedAt.IsZero() {
		add(FixedRow{Key: "results_published", Title: "Results published", StartAt: stamp(in.PublishedAt), SetIn: "results"})
	}
	sort.SliceStable(rows, func(i, j int) bool { return fixedSortTime(rows[i], loc).Before(fixedSortTime(rows[j], loc)) })
	return rows
}

// fixedSortTime places a date-only event end after everything else on its
// day: the event runs to the end of that date.
func fixedSortTime(r FixedRow, loc *time.Location) time.Time {
	t, _ := time.Parse(time.RFC3339, r.StartAt)
	if r.AllDay && r.Key == "event_end" {
		l := t.In(loc)
		return time.Date(l.Year(), l.Month(), l.Day()+1, 0, 0, 0, 0, loc).Add(-time.Second)
	}
	return t
}

// timedRow is a schedule row with parsed times.
type timedRow struct {
	key, Title, Desc, prompt string
	Start, End, SortAt       time.Time
	HasEnd, AllDay, Fixed    bool
}

func timedRows(free []ScheduleItem, fixed []FixedRow, loc *time.Location) []timedRow {
	var rows []timedRow
	for _, it := range free {
		start, e1 := time.Parse(time.RFC3339, it.StartAt)
		end, e2 := time.Parse(time.RFC3339, it.EndAt)
		if e1 != nil || e2 != nil {
			continue
		}
		rows = append(rows, timedRow{Title: it.Title, Desc: it.Description, prompt: it.Prompt, Start: start, End: end, SortAt: start, HasEnd: true})
	}
	for _, f := range fixed {
		start, err := time.Parse(time.RFC3339, f.StartAt)
		if err != nil {
			continue
		}
		r := timedRow{key: f.Key, Title: f.Title, Desc: f.Description, prompt: f.Prompt, Start: start, SortAt: fixedSortTime(f, loc), AllDay: f.AllDay, Fixed: true}
		if f.EndAt != nil {
			if end, err := time.Parse(time.RFC3339, *f.EndAt); err == nil {
				r.End, r.HasEnd = end, true
			}
		}
		rows = append(rows, r)
	}
	return rows
}

// cuePoint is how long a row with no end stays "now".
const cuePoint = 15 * time.Minute

// dueCues is, per move a row asks for (ScheduleMoves), the latest-starting
// timed row that asks for it and whose time has come (the first wins a
// tie): the organisers' own rows and the fixed ones (R3). Nothing moves by
// itself; Home only names the row.
func dueCues(items []ScheduleItem, fixed []FixedRow, loc *time.Location, now time.Time) map[string]core.Cue {
	best := map[string]timedRow{}
	for _, r := range timedRows(items, fixed, loc) {
		if _, ok := ScheduleMoves[r.prompt]; !ok || r.AllDay || r.Start.After(now) {
			continue
		}
		if b, ok := best[r.prompt]; !ok || r.Start.After(b.Start) {
			best[r.prompt] = r
		}
	}
	out := map[string]core.Cue{}
	for move, r := range best {
		key := r.key
		if key == "" {
			key = "row"
		}
		isNow := now.Before(r.Start.Add(cuePoint))
		if r.HasEnd {
			isNow = now.Before(r.End)
		}
		out[move] = core.Cue{Key: key, Title: r.Title, StartAt: r.Start.UTC().Format(time.RFC3339), Now: isNow}
	}
	return out
}
