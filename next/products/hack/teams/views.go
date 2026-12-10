package teams

// What the team lists show (cards 4 and 5). Contact details never appear on
// the finding lists; teammates see each other's sign-in email (decision 10),
// and organisers see everyone's.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

// someone is a person on a list; Email only where the viewer may see it.
// The organisers' screens read the name as display_name, the team screen's
// as name: both carry it.
type someone struct {
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email,omitempty"`
	Intro       string `json:"intro,omitempty"`
}

func (h *handler) someone(ctx context.Context, id string, email bool) (someone, error) {
	p, err := h.a.People.Get(ctx, id)
	s := someone{UserID: id, Name: p.DisplayName, DisplayName: p.DisplayName}
	if email {
		s.Email = p.Email
	}
	return s, err
}

// teamView is a team as its teammates and organisers see it (Members and
// the link), or as others see an open team (size only).
type teamView struct {
	Slug         string     `json:"slug"`
	Name         string     `json:"name"`
	Note         string     `json:"note"`
	Track        any        `json:"track"` // the track's slug; organisers get the track itself ({slug, name}, or null)
	Locked       bool       `json:"locked"`
	Size         int        `json:"size"`
	Full         bool       `json:"full"`
	Deadline     *time.Time `json:"deadline"`
	PastDeadline bool       `json:"past_deadline"`
	SiteURL      string     `json:"site_url"`
	Members      []someone  `json:"members,omitempty"`
	LinkCode     string     `json:"link_code,omitempty"`
	LinkURL      string     `json:"link_url,omitempty"`
	*organised
}

// organised is what the organisers' Teams, Team detail and Entries screens
// read of a team besides: its id, link (as code and link), its site's
// state, its own deadline ("extended") and whether it is kept with nobody on
// it after its deadline.
type organised struct {
	ID               string         `json:"id"`
	Code             string         `json:"code"`
	Link             string         `json:"link"`
	Site             map[string]any `json:"site"`
	Extended         bool           `json:"extended"`
	DeadlineOverride *time.Time     `json:"deadline_override"`
	Kept             bool           `json:"kept"`
}

// view is the team for a viewer; inside (a teammate or an organiser) adds
// the members with their emails and the team link.
func (h *handler) view(ctx context.Context, q db.Q, ev core.Event, t core.Team, inside bool) (teamView, error) {
	r, err := rules(ctx, q, ev.ID)
	if err != nil {
		return teamView{}, err
	}
	members := core.TeamMembers
	if t.PastDeadline(ev, core.Now()) {
		members = core.JudgedRoster
	}
	ids, err := members(ctx, q, t.ID)
	if err != nil {
		return teamView{}, err
	}
	v := teamView{Slug: t.Slug, Name: t.Name, Note: t.Note, Track: t.Track, Locked: t.Locked, Size: len(ids),
		Full: len(ids) >= r.MaxTeamSize, PastDeadline: t.PastDeadline(ev, core.Now()), SiteURL: core.TeamSiteURL(h.a, ev.Slug, t.Slug)}
	if d := t.Deadline(ev); d.Valid {
		v.Deadline = &d.Time
	}
	if !inside {
		return v, nil
	}
	v.LinkCode, v.LinkURL, v.Members = t.LinkCode, core.TeamLinkURL(h.a, t.LinkCode), []someone{}
	for _, id := range ids {
		s, err := h.someone(ctx, id, true)
		if err != nil {
			return v, err
		}
		v.Members = append(v.Members, s)
	}
	return v, nil
}

// organise adds what the organisers' screens read to a team's view.
func (h *handler) organise(ctx context.Context, q db.Q, ev core.Event, t core.Team, v *teamView, tracks []core.Track) error {
	site, err := core.TeamSiteState.Get(ctx, h.a, q, t.ID)
	if err != nil {
		return err
	}
	o := &organised{ID: t.ID, Code: v.LinkCode, Link: v.LinkURL, Extended: t.OwnDeadline.Valid,
		Kept: v.Size == 0 && v.PastDeadline,
		Site: map[string]any{"exists": site.Exists && site.LiveVersion > 0, "taken_down": site.TakenDown, "taken_down_reason": site.Reason, "url": v.SiteURL}}
	if t.OwnDeadline.Valid {
		o.DeadlineOverride = &t.OwnDeadline.Time
	}
	v.Track = nil
	for i := range tracks {
		if tracks[i].Slug == t.Track && t.Track != "" {
			v.Track = map[string]string{"slug": tracks[i].Slug, "name": tracks[i].Name}
		}
	}
	v.organised = o
	return nil
}

// requestView is a request or invite as the two sides see it.
type requestView struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Team      string    `json:"team"`
	TeamName  string    `json:"team_name"`
	Person    someone   `json:"person"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *handler) requestView(ctx context.Context, q db.Q, rq request, intro string) (requestView, error) {
	t, err := core.TeamByID(ctx, q, rq.TeamID)
	if err != nil {
		return requestView{}, err
	}
	p, err := h.someone(ctx, rq.PersonID, false)
	p.Intro = intro
	return requestView{ID: rq.ID, Kind: rq.Kind, Team: t.Slug, TeamName: t.Name, Person: p, CreatedAt: rq.CreatedAt}, err
}

// list is GET E/teams. Organisers: every team with its members, everyone
// looking, everyone on no team, every request. A participant: the open
// teams and the people looking (while team finding is on), their own team
// with their teammates' emails, and the requests to or from them or their
// team.
func (h *handler) list(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, false)
	if err != nil {
		return err
	}
	ctx, ev := r.Context(), x.Event
	rule, err := rules(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	ts, err := core.Teams(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	rows, err := requests(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	intro := map[string]string{} // person -> looking intro
	for _, rq := range rows {
		if rq.Kind == kindLooking {
			intro[rq.PersonID] = rq.Intro
		}
	}
	mine, err := core.TeamOf(ctx, h.a.DB, ev.ID, x.PersonID)
	if err != nil && !errors.Is(err, core.ErrTeamNotFound) {
		return err
	}
	out := map[string]any{"team_size_max": rule.MaxTeamSize, "team_finding": rule.TeamFinding, "my_team": nil}
	teams, looking, reqs := []teamView{}, []someone{}, []requestView{}
	showLists := x.Organiser() || rule.TeamFinding
	var tracks []core.Track
	if x.Organiser() {
		if tracks, err = core.Tracks.Get(ctx, h.a, h.a.DB, ev.ID); err != nil {
			return err
		}
	}
	for _, t := range ts {
		v, err := h.view(ctx, h.a.DB, ev, t, x.Organiser() || t.ID == mine.ID)
		if err != nil {
			return err
		}
		if x.Organiser() {
			if err := h.organise(ctx, h.a.DB, ev, t, &v, tracks); err != nil {
				return err
			}
		}
		if t.ID == mine.ID {
			out["my_team"] = v
		}
		if x.Organiser() || showLists && t.ID != mine.ID && !t.Locked && !v.Full && !v.PastDeadline {
			teams = append(teams, v)
		}
	}
	for _, rq := range rows {
		switch {
		case rq.Kind == kindLooking && showLists:
			s, err := h.someone(ctx, rq.PersonID, x.Organiser())
			if err != nil {
				return err
			}
			s.Intro = rq.Intro
			looking = append(looking, s)
		case rq.Kind != kindLooking && (x.Organiser() || rq.PersonID == x.PersonID || mine.ID != "" && rq.TeamID == mine.ID):
			v, err := h.requestView(ctx, h.a.DB, rq, intro[rq.PersonID])
			if err != nil {
				return err
			}
			reqs = append(reqs, v)
		}
	}
	out["teams"], out["looking"], out["requests"] = teams, looking, reqs
	_, out["me_looking"] = intro[x.PersonID]
	if x.Organiser() {
		if out["on_no_team"], err = h.noTeam(ctx, h.a.DB, ev); err != nil {
			return err
		}
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// noTeam is the participants who are in and on no team.
func (h *handler) noTeam(ctx context.Context, q db.Q, ev core.Event) ([]someone, error) {
	ms, err := core.Members(ctx, q, ev.ID, core.Participant)
	if err != nil {
		return nil, err
	}
	out := []someone{}
	for _, m := range ms {
		if !m.In() {
			continue
		}
		if _, err := core.TeamOf(ctx, q, ev.ID, m.PersonID); !errors.Is(err, core.ErrTeamNotFound) {
			if err != nil {
				return nil, err
			}
			continue
		}
		s, err := h.someone(ctx, m.PersonID, true)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// teamLink is what a team link opens: the event, the team (no names),
// whether it takes people now, and where the caller stands. It never joins.
func (h *handler) teamLink(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	t, err := core.TeamByCode(ctx, h.a.DB, r.PathValue("code"))
	if err != nil {
		return err
	}
	ev, err := core.EventByID(ctx, h.a.DB, t.EventID)
	if err != nil {
		return err
	}
	if ev.TakenDown() {
		return core.ErrTakenDown
	}
	v, err := h.view(ctx, h.a.DB, ev, t, false)
	if err != nil {
		return err
	}
	su, err := core.SignupOf.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	rule, err := rules(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	tracks, err := core.Tracks.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	// The Team link screen reads the team as member_count of team_size_max
	// with its track by name, why it is closed (reason) and where the caller
	// stands (you: status in its words, and the team they are on).
	team := map[string]any{"slug": v.Slug, "name": v.Name, "note": v.Note, "locked": v.Locked, "size": v.Size, "full": v.Full,
		"past_deadline": v.PastDeadline, "site_url": v.SiteURL, "member_count": v.Size, "team_size_max": rule.MaxTeamSize, "track": nil}
	for _, tr := range tracks {
		if tr.Slug == t.Track && t.Track != "" {
			team["track"] = map[string]string{"slug": tr.Slug, "name": tr.Name}
		}
	}
	out := map[string]any{"event": map[string]any{"slug": ev.Slug, "name": ev.Name, "title": ev.Name, "stage": ev.Stage, "url": core.EventURL(h.a, ev.Slug),
		"applications_open": hackevents.ApplicationsOpenNow(su.AcceptNewPeople, su.Listed, ev.Stage, ev.TakenDown())}, "team": team, "open": forming(ev) && !v.PastDeadline && !t.Locked && !v.Full, "me": "signed_out", "you": nil}
	switch {
	case !forming(ev) || v.PastDeadline:
		out["reason"] = "teams_closed"
	case t.Locked:
		out["reason"] = "locked"
	case v.Full:
		out["reason"] = "full"
	}
	if c := web.CallerOf(r); c.ID != "" && !c.Visitor() {
		me, err := h.linkStanding(ctx, h.a.DB, ev, t, c.ID)
		if err != nil {
			return err
		}
		you := map[string]any{"status": map[string]string{core.StatusWaiting: "pending", core.StatusTurnedDown: "rejected"}[me]}
		if you["status"] == "" {
			you["status"] = me
		}
		if me == "on_other_team" {
			if mine, err := core.TeamOf(ctx, h.a.DB, ev.ID, c.ID); err == nil {
				you["team_name"] = mine.Name
			}
		}
		out["me"], out["you"] = me, you
	}
	w.Header().Set("Cache-Control", "no-store")
	web.JSON(w, http.StatusOK, out)
	return nil
}

// linkStanding is where the person stands for a team link: organiser,
// not_in_event, waiting, turned_down, judge, on_this_team, on_other_team or
// no_team.
func (h *handler) linkStanding(ctx context.Context, q db.Q, ev core.Event, t core.Team, personID string) (string, error) {
	if org, err := core.IsOrganiser(ctx, q, ev.ID, personID); err != nil || org {
		return core.Organiser, err
	}
	m, err := core.MemberOf(ctx, q, ev.ID, personID)
	switch {
	case errors.Is(err, core.ErrNotMember):
		return "not_in_event", nil
	case err != nil:
		return "", err
	case m.Role == core.Judge:
		return core.Judge, nil
	case !m.In():
		return m.Status, nil
	}
	have, err := core.TeamOf(ctx, q, ev.ID, personID)
	switch {
	case errors.Is(err, core.ErrTeamNotFound):
		return "no_team", nil
	case err != nil:
		return "", err
	case have.ID == t.ID:
		return "on_this_team", nil
	}
	return "on_other_team", nil
}

// teamOf is the event's {team} of the path.
func teamOf(ctx context.Context, q db.Q, x core.Access, r *http.Request) (core.Team, error) {
	return core.TeamBySlug(ctx, q, x.Event.ID, r.PathValue("team"))
}

func isMember(ctx context.Context, q db.Q, t core.Team, personID string) (bool, error) {
	ids, err := core.TeamMembers(ctx, q, t.ID)
	return slices.Contains(ids, personID), err
}
