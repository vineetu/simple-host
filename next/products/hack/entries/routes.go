package entries

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"time"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/hackevents"
)

var (
	errNoTeam      = web.Refuse(http.StatusNotFound, "no_team", "Join or start a team first. Your team's entry comes with it.")
	errClosed      = web.Refuse(http.StatusConflict, "submissions_closed", "Your team's entry stopped taking changes at its deadline. Ask the organisers for more time.")
	errNotYet      = web.Refuse(http.StatusConflict, "entries_not_open", "Entries open with sign-up. Wait for the organisers to open it.")
	errTrack       = web.Refuse(http.StatusBadRequest, "invalid_track", "Choose one of the event's tracks, by its name in the list.")
	errRulesLocked = web.Refuse(http.StatusConflict, "rules_locked", "Entry rules stopped changing at the deadline.")
	errRule        = web.Refuse(http.StatusBadRequest, "bad_rule", "Set each item to required, optional or off; video_url, site, code_url and screenshot may also be one_of.")
	errNotOpen     = web.Refuse(http.StatusConflict, "submissions_not_open", "Other teams' entries show from Judging on.")
	errNoShot      = web.Refuse(http.StatusNotFound, "no_screenshot", "This entry has no screenshot yet.")
	errDeadline    = web.Refuse(http.StatusBadRequest, "bad_deadline", `Send {"deadline": "<time, RFC 3339>"}, or an empty deadline for the event's.`)
)

// closedFor is why the team's entry takes no change now ("" when it does):
// a team changes everything from Sign-up open until its deadline (card 7).
func closedFor(ev core.Event, t core.Team) string {
	switch {
	case ev.TakenDown():
		return "event_taken_down"
	case ev.Ended():
		return "event_closed"
	case ev.Stage == core.Draft:
		return "entries_not_open"
	case t.PastDeadline(ev, core.Now()):
		return "submissions_closed"
	}
	return ""
}

// participantTeam is the caller's team, with the entry screen's no-team refusal.
func participantTeam(ctx context.Context, q db.Q, x core.Access) (core.Team, error) {
	t, err := core.TeamOf(ctx, q, x.Event.ID, x.PersonID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return t, errNoTeam
	}
	return t, err
}

func (h *handler) myTeam(r *http.Request) (core.Access, core.Team, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Participant)
	if err != nil {
		return x, core.Team{}, err
	}
	t, err := participantTeam(r.Context(), h.a.DB, x)
	return x, t, err
}

// card is an entry's summary card as the screens show it.
func card(s state) map[string]any {
	e := s.Entry
	var track any
	if s.Track != nil {
		track = map[string]string{"slug": s.Track.Slug, "name": s.Track.Name}
	}
	out := map[string]any{"title": e.Title, "tagline": e.Tagline, "problem": e.Problem, "audience": e.Audience, "tools": e.Tools,
		"maturity": e.Maturity, "description": e.Description, "video_url": e.VideoURL, "code_url": e.CodeURL,
		"has_screenshot": e.HasScreenshot, "track": track, "site_url": ""}
	if s.Site.Exists && s.Site.LiveVersion > 0 && !s.Site.TakenDown {
		out["site_url"] = s.Site.Address
	}
	if e.Exists {
		out["updated_at"] = e.UpdatedAt.UTC()
	}
	if out["tools"] == nil {
		out["tools"] = []string{}
	}
	return out
}

func rulesView(w world) map[string]any {
	return map[string]any{"fields": w.rules, "summary": hackentries.RulesSummary(w.rules), "has_tracks": w.hasTracks}
}

func deadlineOf(ev core.Event, t core.Team) any {
	if d := t.Deadline(ev); d.Valid {
		return d.Time.UTC().Format(time.RFC3339)
	}
	return nil
}

// mine is GET (and PUT's answer of) E/entry: the card, the rules, what is
// missing, the status, and whether the team can still change it.
func (h *handler) mine(ctx context.Context, q db.Q, ev core.Event, t core.Team) (map[string]any, error) {
	w, s, err := teamState(ctx, h.a, q, ev, t)
	if err != nil {
		return nil, err
	}
	c := card(s)
	if s.Entry.SubmittedAt.Valid {
		c["submitted_at"] = s.Entry.SubmittedAt.Time.UTC()
		c["changed_since_submit"] = s.Entry.UpdatedAt.After(s.Entry.SubmittedAt.Time)
		if s.Entry.SubmittedBy.Valid {
			person, err := h.a.People.Get(ctx, s.Entry.SubmittedBy.String)
			if err != nil {
				return nil, err
			}
			c["submitted_by_name"] = person.DisplayName
		}
	}
	why := closedFor(ev, t)
	out := map[string]any{"team": t.Slug, "entry": c, "rules": rulesView(w), "status": s.Status, "missing": s.Check.Missing,
		"missing_text": hackentries.MissingMessage(s.Check.Missing, w.rules), "complete": s.Check.Complete, "editable": why == "",
		"deadline": deadlineOf(ev, t), "site": map[string]any{"exists": s.Site.Exists, "live_version": s.Site.LiveVersion}}
	if why != "" {
		out["refusal"] = why
	}
	return out, nil
}

func (h *handler) getEntry(w http.ResponseWriter, r *http.Request) error {
	x, t, err := h.myTeam(r)
	if err != nil {
		return err
	}
	out, err := h.mine(r.Context(), h.a.DB, x.Event, t)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// writable runs fn on the caller's team in one transaction, holding the
// event, while the entry still takes changes; the answer is GET E/entry's.
func (h *handler) writable(w http.ResponseWriter, r *http.Request, fn func(ctx context.Context, tx *sql.Tx, x core.Access, t core.Team) error) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Participant)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var out map[string]any
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		t, err := participantTeam(ctx, tx, x)
		if err != nil {
			return err
		}
		x.Event = ev
		switch closedFor(ev, t) {
		case "":
		case "entries_not_open":
			return errNotYet
		case "event_taken_down":
			return core.ErrTakenDown
		case "event_closed":
			return core.ErrEnded
		default:
			return errClosed
		}
		if err := fn(ctx, tx, x, t); err != nil {
			return err
		}
		if t, err = core.TeamByID(ctx, tx, t.ID); err != nil {
			return err
		}
		out, err = h.mine(ctx, tx, ev, t)
		return err
	})
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// putEntry saves the supplied card fields, track and optional screenshot together.
func (h *handler) putEntry(w http.ResponseWriter, r *http.Request) error {
	c, err := readEntryChange(w, r)
	if err != nil {
		return err
	}
	return h.writable(w, r, func(ctx context.Context, tx *sql.Tx, x core.Access, t core.Team) error {
		if c.track != nil {
			if *c.track != "" {
				tracks, err := core.Tracks.Get(ctx, h.a, tx, x.Event.ID)
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(tracks, func(k core.Track) bool { return k.Slug == *c.track }) {
					return errTrack
				}
			}
			if _, err := core.UpdateTeam(ctx, tx, t, core.TeamChange{Track: c.track}); err != nil {
				return err
			}
		}
		if c.screenshot != nil {
			if err := setShot(ctx, tx, t, c.screenshot, c.mime); err != nil {
				return err
			}
		}
		return saveText(ctx, tx, t, c)
	})
}

func (h *handler) submitEntry(w http.ResponseWriter, r *http.Request) error {
	return h.writable(w, r, func(ctx context.Context, tx *sql.Tx, x core.Access, t core.Team) error {
		w, s, err := teamState(ctx, h.a, tx, x.Event, t)
		if err != nil {
			return err
		}
		if !s.Check.Complete {
			return web.Refuse(http.StatusUnprocessableEntity, "entry_incomplete", "Add these first: "+hackentries.MissingMessage(s.Check.Missing, w.rules)+".")
		}
		return recordSubmit(ctx, tx, t, x.PersonID)
	})
}

func (h *handler) putShot(w http.ResponseWriter, r *http.Request) error {
	data, mime, err := readImage(w, r)
	if err != nil {
		return err
	}
	return h.writable(w, r, func(ctx context.Context, tx *sql.Tx, _ core.Access, t core.Team) error {
		return setShot(ctx, tx, t, data, mime)
	})
}

func (h *handler) deleteShot(w http.ResponseWriter, r *http.Request) error {
	return h.writable(w, r, func(ctx context.Context, tx *sql.Tx, _ core.Access, t core.Team) error {
		return setShot(ctx, tx, t, nil, "")
	})
}

func (h *handler) getShot(w http.ResponseWriter, r *http.Request) error {
	_, t, err := h.myTeam(r)
	if err != nil {
		return err
	}
	return h.serveShot(w, r, t.ID)
}

func (h *handler) serveShot(w http.ResponseWriter, r *http.Request, teamID string) error {
	data, mime, err := shotOf(r.Context(), h.a.DB, teamID)
	if err != nil {
		return err
	}
	if data == nil {
		return errNoShot
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
	return nil
}

// getRules is GET E/entry-rules: the rules, for anyone in the event.
func (h *handler) getRules(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	wo, err := worldOf(r.Context(), h.a, h.a.DB, x.Event)
	if err == nil {
		web.JSON(w, http.StatusOK, map[string]any{"rules": rulesView(wo), "editable": rulesOpen(x.Event)})
	}
	return err
}

// rulesOpen: entry rules change until the event's deadline (card 7), and
// never from Judging on.
func rulesOpen(ev core.Event) bool {
	return hackentries.RulesEditable(ev.Stage) && !ev.TakenDown() && !(ev.Deadline.Valid && !core.Now().Before(ev.Deadline.Time))
}

// putRules is PUT E/entry-rules {fields}: an organiser sets each item as
// required, optional, off or one of a group. The answer names the teams
// the change leaves short of an item they had; with ?dry_run=1 nothing is
// saved, so the organiser sees them first.
func (h *handler) putRules(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err != nil {
		return err
	}
	var in struct {
		Fields map[string]string `json:"fields"`
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	for f, m := range in.Fields {
		if !slices.Contains(hackentries.RuleFields, f) || !hackentries.RuleModeOK[m] || m == "one_of" && !hackentries.OneOfFields[f] {
			return errRule
		}
	}
	dry := r.URL.Query().Get("dry_run") == "1"
	ctx := r.Context()
	var out map[string]any
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if !rulesOpen(ev) {
			return errRulesLocked
		}
		before, states, err := all(ctx, h.a, tx, ev)
		if err != nil {
			return err
		}
		after := before
		after.rules = hackentries.NormaliseRules(mergeRules(before.rules, in.Fields))
		affected := []string{}
		for _, s := range states {
			now, err := after.judge(ctx, h.a, tx, s.Team, s.Entry)
			if err != nil {
				return err
			}
			if hackentries.NewlyShort(s.Check, now.Check) {
				affected = append(affected, s.Team.Name)
			}
		}
		out = map[string]any{"rules": rulesView(after), "affected": affected, "saved": !dry}
		if dry {
			return nil
		}
		return saveRules(ctx, tx, ev.ID, after.rules)
	})
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// mergeRules is the rules with the items sent changed.
func mergeRules(rules, sent map[string]string) map[string]string {
	out := map[string]string{}
	for f, m := range rules {
		out[f] = m
	}
	for f, m := range sent {
		out[f] = m
	}
	return out
}

// list is GET E/entries: an organiser's view of every team's entry with
// its status, the counts, and the rules.
func (h *handler) list(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return err
	}
	wo, states, err := all(r.Context(), h.a, h.a.DB, x.Event)
	if err != nil {
		return err
	}
	counts := map[string]int{core.EntryReady: 0, core.EntryMissing: 0, core.EntryIncomplete: 0, core.EntryExcluded: 0}
	out := []map[string]any{}
	for _, s := range states {
		counts[s.Status]++
		c := card(s)
		c["team"] = map[string]string{"slug": s.Team.Slug, "name": s.Team.Name}
		c["status"], c["missing"], c["excluded"] = s.Status, s.Check.Missing, s.Excluded
		c["incomplete"] = s.Status == core.EntryIncomplete
		c["site_exists"], c["site_taken_down"] = s.Site.Exists, s.Site.TakenDown
		c["past_deadline"] = s.Team.PastDeadline(x.Event, core.Now())
		if s.Entry.SubmittedAt.Valid {
			c["submitted_at"] = s.Entry.SubmittedAt.Time.UTC()
		}
		c["deadline"] = deadlineOf(x.Event, s.Team)
		out = append(out, c)
	}
	web.JSON(w, http.StatusOK, map[string]any{"entries": out, "counts": counts, "rules": rulesView(wo)})
	return nil
}

// orgTeam runs fn as an organiser's change to one team, holding the event.
func (h *handler) orgTeam(r *http.Request, fn func(ctx context.Context, tx *sql.Tx, ev core.Event, t core.Team) error) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err != nil {
		return err
	}
	ctx := r.Context()
	return core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		t, err := core.TeamBySlug(ctx, tx, ev.ID, r.PathValue("team"))
		if err != nil {
			return err
		}
		return fn(ctx, tx, ev, t)
	})
}

// exclude takes a team's entry out of judging, or puts it back (card 7).
func (h *handler) exclude(out bool) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		var team string
		err := h.orgTeam(r, func(ctx context.Context, tx *sql.Tx, _ core.Event, t core.Team) error {
			team = t.Slug
			return setExcluded(ctx, tx, t, out)
		})
		if err == nil {
			web.JSON(w, http.StatusOK, map[string]any{"team": team, "excluded": out})
		}
		return err
	}
}

// deadline is PUT E/teams/{team}/deadline: one team's extra time (card 8);
// an empty deadline gives it the event's again. Moving it later reopens
// the team's site and entry until then, before Judging (R2).
func (h *handler) deadline(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Deadline *string `json:"deadline"`
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	var at sql.NullTime
	if in.Deadline != nil && *in.Deadline != "" {
		t, err := time.Parse(time.RFC3339, *in.Deadline)
		if err != nil {
			return errDeadline
		}
		at = sql.NullTime{Time: t, Valid: true}
	}
	var out map[string]any
	err := h.orgTeam(r, func(ctx context.Context, tx *sql.Tx, ev core.Event, t core.Team) error {
		t, err := core.SetTeamDeadline(ctx, h.a, tx, ev, t, at)
		if err == nil {
			out = map[string]any{"team": t.Slug, "deadline": deadlineOf(ev, t), "extended": t.OwnDeadline.Valid}
		}
		return err
	})
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// teamShot is a team's screenshot for organisers, and for judges once the
// team's entry is judged.
func (h *handler) teamShot(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser, core.Judge)
	if err != nil {
		return err
	}
	ctx := r.Context()
	t, err := core.TeamBySlug(ctx, h.a.DB, x.Event.ID, r.PathValue("team"))
	if err != nil {
		return err
	}
	if !x.Organiser() {
		ids, err := core.Judgeable.Get(ctx, h.a, h.a.DB, x.Event.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(ids, t.ID) {
			return core.ErrTeamNotFound
		}
	}
	return h.serveShot(w, r, t.ID)
}

// shown is the entries everyone in the event sees from Judging on (card
// 11): every entry not excluded, without scores.
func (h *handler) shown(r *http.Request) ([]state, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser, core.Judge, core.Participant)
	if err != nil {
		return nil, err
	}
	if hackevents.StageIndex(x.Event.Stage) < hackevents.StageIndex(core.Judging) {
		return nil, errNotOpen
	}
	_, states, err := all(r.Context(), h.a, h.a.DB, x.Event)
	return slices.DeleteFunc(states, func(s state) bool { return s.Excluded }), err
}

func (h *handler) submissions(w http.ResponseWriter, r *http.Request) error {
	states, err := h.shown(r)
	if err != nil {
		return err
	}
	out := []map[string]any{}
	for _, s := range states {
		c := card(s)
		c["team"], c["team_name"] = s.Team.Slug, s.Team.Name
		if s.Entry.HasScreenshot {
			c["screenshot_url"] = "/v1/hack/events/" + r.PathValue("slug") + "/submissions/" + s.Team.Slug + "/screenshot"
		}
		out = append(out, c)
	}
	web.JSON(w, http.StatusOK, map[string]any{"submissions": out})
	return nil
}

func (h *handler) submissionShot(w http.ResponseWriter, r *http.Request) error {
	states, err := h.shown(r)
	if err != nil {
		return err
	}
	for _, s := range states {
		if s.Team.Slug == r.PathValue("team") {
			return h.serveShot(w, r, s.Team.ID)
		}
	}
	return core.ErrTeamNotFound
}
