package entries

// The entries' tables, and what an entry's state is: its rules check
// (hackentries.Evaluate) and its status.

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/lib/pq"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

const entryFields = `team_id, event_id, title, tagline, problem, audience, tools, maturity, description, video_url, code_url,
	screenshot IS NOT NULL, screenshot_type, excluded_at, updated_at, submitted_at, submitted_by`

func scanEntry(row interface{ Scan(...any) error }) (model.EventEntry, error) {
	var e model.EventEntry
	err := row.Scan(&e.TeamID, &e.EventID, &e.Title, &e.Tagline, &e.Problem, &e.Audience, pq.Array(&e.Tools), &e.Maturity, &e.Description,
		&e.VideoURL, &e.CodeURL, &e.HasScreenshot, &e.ScreenshotType, &e.ExcludedAt, &e.UpdatedAt, &e.SubmittedAt, &e.SubmittedBy)
	e.Exists = err == nil
	return e, err
}

// entryOf is the team's entry; a team that never wrote one has an empty one.
func entryOf(ctx context.Context, q db.Q, t core.Team) (model.EventEntry, error) {
	e, err := scanEntry(q.QueryRowContext(ctx, `SELECT `+entryFields+` FROM hack_entries WHERE team_id = $1`, t.ID))
	if err == sql.ErrNoRows {
		return model.EventEntry{TeamID: t.ID, EventID: t.EventID, Tools: []string{}}, nil
	}
	return e, err
}

// entriesOf is every written entry of the event, by team id.
func entriesOf(ctx context.Context, q db.Q, eventID string) (map[string]model.EventEntry, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+entryFields+` FROM hack_entries WHERE event_id = $1`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]model.EventEntry{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		out[e.TeamID] = e
	}
	return out, rows.Err()
}

// ensure makes the team's entry row when it has none.
func ensure(ctx context.Context, tx *sql.Tx, t core.Team) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO hack_entries (team_id, event_id) VALUES ($1, $2) ON CONFLICT (team_id) DO NOTHING`, t.ID, t.EventID)
	return err
}

// saveText sets the card's changed text fields and tools.
func saveText(ctx context.Context, tx *sql.Tx, t core.Team, c change) error {
	if err := ensure(ctx, tx, t); err != nil {
		return err
	}
	trackChanged := c.track != nil && *c.track != t.Track
	sets, args := []string{"updated_at = clock_timestamp()"}, []any{t.ID, trackChanged}
	changed := []string{"$2"}
	add := func(field string, value any) {
		args = append(args, value)
		arg := "$" + strconv.Itoa(len(args))
		sets = append(sets, field+" = "+arg)
		changed = append(changed, field+" IS DISTINCT FROM "+arg)
	}
	for _, f := range textFields {
		if v, ok := c.fields[f.name]; ok {
			add(f.name, v)
		}
	}
	if c.tools != nil {
		add("tools", pq.Array(*c.tools))
	}
	_, err := tx.ExecContext(ctx, `UPDATE hack_entries SET `+strings.Join(sets, ", ")+
		` WHERE team_id = $1 AND (`+strings.Join(changed, " OR ")+`)`, args...)
	return err
}

// setShot stores (or, with nil data, clears) the team's screenshot.
func setShot(ctx context.Context, tx *sql.Tx, t core.Team, data []byte, mime string) error {
	if err := ensure(ctx, tx, t); err != nil {
		return err
	}
	var v any
	if data != nil {
		v = data
	}
	_, err := tx.ExecContext(ctx, `UPDATE hack_entries SET screenshot = $2, screenshot_type = $3, updated_at = clock_timestamp()
    WHERE team_id = $1 AND (screenshot IS DISTINCT FROM $2 OR screenshot_type <> $3)`, t.ID, v, mime)
	return err
}

// recordSubmit leaves a repeated confirmation of the same save by the same teammate alone.
func recordSubmit(ctx context.Context, tx *sql.Tx, t core.Team, personID string) error {
	_, err := tx.ExecContext(ctx, `UPDATE hack_entries SET submitted_at = clock_timestamp(), submitted_by = $2
        WHERE team_id = $1 AND (submitted_by IS DISTINCT FROM $2 OR submitted_at < updated_at)`, t.ID, personID)
	return err
}

// shotOf is the team's screenshot and its type; nil when none.
func shotOf(ctx context.Context, q db.Q, teamID string) ([]byte, string, error) {
	var data []byte
	var mime string
	err := q.QueryRowContext(ctx, `SELECT screenshot, screenshot_type FROM hack_entries WHERE team_id = $1`, teamID).Scan(&data, &mime)
	if err == sql.ErrNoRows {
		return nil, "", nil
	}
	return data, mime, err
}

func setExcluded(ctx context.Context, tx *sql.Tx, t core.Team, out bool) error {
	if err := ensure(ctx, tx, t); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE hack_entries SET excluded_at = CASE WHEN $2 THEN COALESCE(excluded_at, now()) END WHERE team_id = $1`, t.ID, out)
	return err
}

// rulesOf is the event's entry rules, every item named.
func rulesOf(ctx context.Context, q db.Q, eventID string) (map[string]string, error) {
	var raw []byte
	err := q.QueryRowContext(ctx, `SELECT rules FROM hack_entry_rules WHERE event_id = $1`, eventID).Scan(&raw)
	if err == sql.ErrNoRows {
		return hackentries.LoadRules(nil), nil
	}
	return hackentries.LoadRules(raw), err
}

func saveRules(ctx context.Context, tx *sql.Tx, eventID string, fields map[string]string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO hack_entry_rules (event_id, rules) VALUES ($1, $2)
		ON CONFLICT (event_id) DO UPDATE SET rules = EXCLUDED.rules`, eventID, hackentries.MarshalRules(fields))
	return err
}

// state is one entry with what the rules make of it.
type state struct {
	ev       core.Event
	rules    map[string]string
	Team     core.Team
	Entry    model.EventEntry
	Track    *model.EventTrack
	Site     core.SiteState
	Check    hackentries.Check
	Status   string
	Excluded bool
}

// world is what judging an event's entries needs, read once.
type world struct {
	ev        core.Event
	rules     map[string]string
	tracks    []core.Track
	hasTracks bool
}

func worldOf(ctx context.Context, a *app.App, q db.Q, ev core.Event) (world, error) {
	w := world{ev: ev}
	var err error
	if w.rules, err = rulesOf(ctx, q, ev.ID); err != nil {
		return w, err
	}
	if w.tracks, err = core.Tracks.Get(ctx, a, q, ev.ID); err != nil {
		return w, err
	}
	w.hasTracks = len(w.tracks) > 0
	return w, nil
}

// judge is the team's entry e as the rules see it now.
func (w world) judge(ctx context.Context, a *app.App, q db.Q, t core.Team, e model.EventEntry) (state, error) {
	s := state{ev: w.ev, rules: w.rules, Team: t, Entry: e, Excluded: e.ExcludedAt.Valid}
	for i := range w.tracks {
		if w.tracks[i].Slug == t.Track && t.Track != "" {
			s.Track = &w.tracks[i]
		}
	}
	var err error
	if s.Site, err = core.TeamSiteState.Get(ctx, a, q, t.ID); err != nil {
		return s, err
	}
	live := s.Site.Exists && s.Site.LiveVersion > 0 && !s.Site.TakenDown
	s.Check = hackentries.Evaluate(w.rules, e, live, w.hasTracks, s.Track)
	switch {
	case s.Excluded:
		s.Status = core.EntryExcluded
	case s.Check.Complete:
		s.Status = core.EntryReady
	case t.PastDeadline(w.ev, core.Now()):
		s.Status = core.EntryIncomplete
	default:
		s.Status = core.EntryMissing
	}
	return s, nil
}

// teamState evaluates one team's saved entry using its current rules and site.
func teamState(ctx context.Context, a *app.App, q db.Q, ev core.Event, t core.Team) (world, state, error) {
	w, err := worldOf(ctx, a, q, ev)
	if err != nil {
		return w, state{}, err
	}
	e, err := entryOf(ctx, q, t)
	if err != nil {
		return w, state{}, err
	}
	s, err := w.judge(ctx, a, q, t, e)
	return w, s, err
}

// all is every team's entry state, in the teams' order.
func all(ctx context.Context, a *app.App, q db.Q, ev core.Event) (world, []state, error) {
	w, err := worldOf(ctx, a, q, ev)
	if err != nil {
		return w, nil, err
	}
	ts, err := core.Teams(ctx, q, ev.ID)
	if err != nil {
		return w, nil, err
	}
	es, err := entriesOf(ctx, q, ev.ID)
	if err != nil {
		return w, nil, err
	}
	out := make([]state, 0, len(ts))
	for _, t := range ts {
		e, ok := es[t.ID]
		if !ok {
			e = model.EventEntry{TeamID: t.ID, EventID: ev.ID, Tools: []string{}}
		}
		s, err := w.judge(ctx, a, q, t, e)
		if err != nil {
			return w, nil, err
		}
		out = append(out, s)
	}
	return w, out, nil
}

// fact is the entry as other packages read it (core.Entry).
func (s state) fact() core.Entry {
	e := s.Entry
	ev := map[string]string{"video_url": e.VideoURL, "code_url": e.CodeURL}
	if s.Site.Exists && s.Site.LiveVersion > 0 && !s.Site.TakenDown {
		ev["site"] = s.Site.Address
	}
	tools, _ := json.Marshal(e.Tools)
	return core.Entry{TeamID: s.Team.ID, Title: e.Title, OneLine: e.Tagline, Track: s.Team.Track,
		Fields:   map[string]string{"problem": e.Problem, "tagline": e.Tagline, "audience": e.Audience, "tools": string(tools), "maturity": e.Maturity, "description": e.Description},
		Evidence: ev, HasScreenshot: e.HasScreenshot, Submitted: e.SubmittedAt.Valid, Status: s.Status, Missing: s.Check.Missing, Rules: s.rules, Excluded: s.Excluded}
}
