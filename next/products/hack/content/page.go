package content

// The built-in event page at <event>.<domain>/ and <domain>/e/<event>, and
// E/public, the public facts a custom event site reads in the visitor's
// browser. Both show what other packages keep through core's facts: the
// sign-up switches (people), announcements (messages), entry cards and
// team sites (entries, sites) and published results (results).
//
// A draft shows only to its organisers (at <domain>/e/<event>, where their
// session is); a taken-down event says so, with 410.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

func (h *handler) eventPage(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, r.PathValue("slug"))
}

// hostPage is <event>.<domain>/ (the organisers' own site, when the event
// uses it, is served by the platform instead: core.Places).
func (h *handler) hostPage(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(web.Host(r))
	label, ok := strings.CutSuffix(host, "."+h.a.Config.AppDomain)
	if !ok || label == "" || strings.Contains(label, ".") {
		http.NotFound(w, r)
		return
	}
	h.serve(w, r, label)
}

func (h *handler) serve(w http.ResponseWriter, r *http.Request, slug string) {
	ctx := r.Context()
	app := core.Origin(h.a)
	ev, err := core.EventBySlug(ctx, h.a.DB, slug)
	privateDraft := err == nil && ev.Stage == core.Draft && !h.organiserOf(r, ev)
	if privateDraft || errors.Is(err, core.ErrEventNotFound) {
		v := eventView{NotFound: !privateDraft, PrivateDraft: privateDraft, Title: "Event not found", AppURL: app}
		if privateDraft {
			v.Title = "This event isn’t open yet."
		}
		b, err := h.page.execute("hack-event.html", v)
		if err != nil {
			web.Fail(w, r, err)
			return
		}
		write(w, r, app, http.StatusNotFound, true, b)
		return
	}
	var d pageData
	if err == nil {
		d, err = h.load(ctx, ev)
	}
	var b []byte
	if err == nil {
		b, err = h.page.assemble(d)
	}
	if err != nil {
		web.Fail(w, r, err)
		return
	}
	status := http.StatusOK
	if ev.TakenDown() {
		status = http.StatusGone
	}
	write(w, r, app, status, ev.TakenDown() || ev.Stage == core.Draft, b)
}

// organiserOf: the signed-in caller runs the event (or is the operator).
func (h *handler) organiserOf(r *http.Request, ev core.Event) bool {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return false
	}
	org, err := core.IsOrganiser(r.Context(), h.a.DB, ev.ID, c.ID)
	return err == nil && (org || c.Operator)
}

// load reads everything the page shows. A taken-down event shows only its
// name and the reason.
func (h *handler) load(ctx context.Context, ev core.Event) (pageData, error) {
	a := h.a
	p, err := read(ctx, a.DB, ev.ID)
	if err != nil {
		return pageData{}, err
	}
	l := look(ev, p)
	d := pageData{Slug: ev.Slug, Title: ev.Name, Stage: ev.Stage, TimeZone: ev.TimeZone, AppURL: core.Origin(a),
		IconURL: IconURL(a, ev.Slug, l.IconVersion), Color: l.Color, Theme: l.Theme, TakenDown: ev.TakenDown(), TakenDownReason: ev.TakenDownReason}
	if ev.TakenDown() {
		return d, nil
	}
	if d.OrganiserNames, err = core.OrganiserNames.Get(ctx, a, a.DB, ev.ID); err != nil {
		return d, err
	}
	d.Tagline, d.About, d.Rules, d.Prizes, d.Doc = p.Tagline, p.About, p.Rules, p.Prizes, p.Doc
	d.Doc.Schedule = publicSchedule(d.Doc.Schedule)
	d.StartsAt, d.EndsAt, d.Deadline = ev.StartsAt.Time, ev.EndsAt.Time, ev.Deadline.Time
	ts, err := tracks(ctx, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	for _, t := range ts {
		d.Tracks = append(d.Tracks, trackView{Name: t.Name, Challenge: t.Challenge, Prize: t.Prize})
	}
	su, err := core.SignupOf.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	d.AcceptNewPeople = su.AcceptNewPeople
	if d.Voting, err = core.PeoplesChoice.Get(ctx, a, a.DB, ev.ID); err != nil {
		return d, err
	}
	d.SignUpURL = signUpURL(core.Origin(a), ev, su)
	ms, err := core.Members(ctx, a.DB, ev.ID, core.Participant)
	if err != nil {
		return d, err
	}
	for _, m := range ms {
		if m.In() {
			d.Participants++
		}
	}
	teams, err := core.Teams(ctx, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	d.Teams = len(teams)
	as, err := core.Announcements.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	var in []announcementIn
	for _, x := range as {
		in = append(in, announcementIn{Title: x.Title, Text: x.Text, At: x.At, Pinned: x.Pinned})
	}
	loc, _ := eventLocation(ev.TimeZone)
	d.Announcements = announcementLines(in, loc)
	fi := fixedInputs{Event: ev}
	if fi.JudgingCloses, err = core.JudgingClosesAt.Get(ctx, a, a.DB, ev.ID); err != nil {
		return d, err
	}
	pub, err := core.PublishedOf.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	if pub.Done {
		fi.PublishedAt = pub.At
	}
	d.Fixed = fixedSchedule(fi)
	shown, err := core.ResultsShown.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return d, err
	}
	cards := map[string]*card{}
	if hackevents.SubmissionsClosedStage(ev.Stage) && (shown.EntriesPublic || pub.Done) {
		if d.Submissions, cards, err = h.entries(ctx, ev, teams, ts, shown.EntriesPublic); err != nil {
			return d, err
		}
	}
	if pub.Done {
		d.Results = results(pub.Snapshot, cards)
	}
	return d, nil
}

// signUpURL is the event's public sign-up, while a listed event takes new
// people (R1); "" otherwise.
func signUpURL(app string, ev core.Event, su core.Signup) string {
	if !su.Listed || !su.AcceptNewPeople || ev.TakenDown() || (ev.Stage != core.Open && ev.Stage != core.Building) {
		return ""
	}
	return app + "/e/" + url.PathEscape(ev.Slug) + "/apply"
}

// entries are the event's entry cards from Judging on (R4), excluded ones
// left out, each with its live team site; shown only when the organisers
// show entries publicly, and always as the cards of published results.
func (h *handler) entries(ctx context.Context, ev core.Event, teams []core.Team, ts []core.Track, show bool) ([]submission, map[string]*card, error) {
	a := h.a
	es, err := core.Cards.Get(ctx, a, a.DB, ev.ID)
	if err != nil {
		return nil, nil, err
	}
	names, tracks := map[string]string{}, map[string]string{}
	for _, t := range teams {
		names[t.ID] = t.Name
	}
	for _, t := range ts {
		tracks[t.Slug] = t.Name
	}
	var subs []submission
	cards := map[string]*card{}
	for _, e := range es {
		if e.Excluded {
			continue
		}
		c := cardOf(e)
		if s, err := core.TeamSiteState.Get(ctx, a, a.DB, e.TeamID); err != nil {
			return nil, nil, err
		} else if s.Exists && s.LiveVersion > 0 && !s.TakenDown {
			c.SiteURL = s.Address
		}
		cards[e.TeamID] = &c
		if !show {
			continue
		}
		sub := submission{card: c, TeamID: e.TeamID, TeamName: names[e.TeamID], TrackName: tracks[e.Track], MaturityLabel: maturityLabels[c.Maturity]}
		if e.HasScreenshot {
			sub.ScreenshotURL = core.Origin(a) + "/v1/hack/events/" + ev.Slug + "/submissions/" + teamSlug(teams, e.TeamID) + "/screenshot"
		}
		subs = append(subs, sub)
	}
	return subs, cards, nil
}

func teamSlug(teams []core.Team, id string) string {
	for _, t := range teams {
		if t.ID == id {
			return t.Slug
		}
	}
	return ""
}

func cardOf(e core.Entry) card {
	c := card{Title: e.Title, Tagline: e.OneLine, Problem: e.Fields["problem"], Audience: e.Fields["audience"], Maturity: e.Fields["maturity"],
		VideoURL: e.Evidence["video_url"], CodeURL: e.Evidence["code_url"]}
	_ = json.Unmarshal([]byte(e.Fields["tools"]), &c.Tools)
	c.VideoHost, c.CodeHost = host(c.VideoURL), host(c.CodeURL)
	return c
}

func host(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

// publishedRow is one row of results' public snapshot.
type publishedRow struct {
	TeamID      string   `json:"team_id"`
	TeamName    string   `json:"team_name"`
	Rank        *int     `json:"rank"`
	Tied        bool     `json:"tied"`
	Total       *float64 `json:"total"`
	TrackWinner bool     `json:"track_winner"`
	Prize       string   `json:"prize"`
	Track       *struct {
		Name  string `json:"name"`
		Prize string `json:"prize"`
	} `json:"track"`
}

// results is the published results as the page shows them: the winners,
// or the full ranking, as the organisers chose.
func results(snapshot json.RawMessage, cards map[string]*card) *resultsView {
	var s struct {
		FullRanking bool           `json:"full_ranking"`
		ShowTotals  bool           `json:"show_totals"`
		Ranking     []publishedRow `json:"ranking"`
		Winners     []publishedRow `json:"winners"`
	}
	if json.Unmarshal(snapshot, &s) != nil {
		return nil
	}
	rows := s.Winners
	if s.FullRanking {
		rows = s.Ranking
	}
	v := &resultsView{FullRanking: s.FullRanking, ShowTotals: s.ShowTotals}
	for _, r := range rows {
		if r.Rank == nil {
			continue
		}
		row := resultRow{TeamID: r.TeamID, TeamName: r.TeamName, Rank: *r.Rank, Tied: r.Tied, TrackWinner: r.TrackWinner,
			Overall: *r.Rank == 1, Card: cards[r.TeamID]}
		if r.Prize != "" {
			row.OverallPrize = []string{"1st", "2nd", "3rd"}[min(*r.Rank, 3)-1] + " · " + r.Prize
		}
		if r.Track != nil {
			row.TrackName, row.TrackPrize = r.Track.Name, r.Track.Prize
		}
		if r.Total != nil && s.ShowTotals {
			row.Score = strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(*r.Total, 'f', 2, 64), "0"), ".")
		}
		if row.Card != nil {
			row.URL = row.Card.SiteURL
		}
		v.Rows = append(v.Rows, row)
	}
	return v
}

// public is E/public: the public facts for the event's own site, read in
// the visitor's browser, with open CORS. A draft is not found; a
// taken-down event says so.
func (h *handler) public(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	ctx := r.Context()
	ev, err := core.EventBySlug(ctx, h.a.DB, r.PathValue("slug"))
	if err == nil && ev.Stage == core.Draft {
		err = core.ErrEventNotFound
	}
	if err == nil && ev.TakenDown() {
		err = core.ErrTakenDown
	}
	if err != nil {
		return err
	}
	d, err := h.load(ctx, ev)
	if err != nil {
		return err
	}
	stamp := func(t time.Time) any {
		if t.IsZero() {
			return nil
		}
		return t.UTC().Format(time.RFC3339)
	}
	sponsors := []map[string]any{}
	for _, s := range d.Doc.Sponsors {
		sponsors = append(sponsors, map[string]any{"name": s.Name, "tier": s.Tier, "url": s.URL, "logo_data": s.LogoData})
	}
	anns := []map[string]any{}
	for _, a := range d.Announcements {
		anns = append(anns, map[string]any{"title": a.Title, "body": a.Body, "body_html": string(a.BodyHTML), "pinned": a.Pinned})
	}
	subs := []map[string]any{}
	for _, s := range d.Submissions {
		subs = append(subs, map[string]any{"team_name": s.TeamName, "track": s.TrackName, "title": s.Title, "tagline": s.Tagline, "problem": s.Problem,
			"audience": s.Audience, "tools": nonNil(s.Tools), "maturity": s.Maturity, "site_url": s.SiteURL, "video_url": s.VideoURL, "code_url": s.CodeURL,
			"screenshot_url": s.ScreenshotURL})
	}
	res := []map[string]any{}
	if d.Results != nil {
		for _, row := range d.Results.Rows {
			x := map[string]any{"team_name": row.TeamName, "rank": row.Rank, "tied": row.Tied, "track_name": row.TrackName, "track_prize": row.TrackPrize,
				"track_winner": row.TrackWinner, "overall_prize": row.OverallPrize, "site_url": row.URL}
			if row.Score != "" {
				x["score"] = row.Score
			}
			res = append(res, x)
		}
	}
	trackList := []map[string]any{}
	for _, t := range d.Tracks {
		trackList = append(trackList, map[string]any{"name": t.Name, "challenge": t.Challenge, "prize": t.Prize})
	}
	web.JSON(w, http.StatusOK, map[string]any{
		"slug": ev.Slug, "title": ev.Name, "tagline": d.Tagline, "about": d.About, "rules": d.Rules, "prizes": d.Prizes,
		"stage": ev.Stage, "time_zone": ev.TimeZone, "starts_at": stamp(d.StartsAt), "ends_at": stamp(d.EndsAt), "submission_deadline": stamp(d.Deadline),
		"url": core.EventURL(h.a, ev.Slug), "builtin_url": core.Origin(h.a) + "/e/" + ev.Slug, "icon_url": d.IconURL, "color": d.Color, "theme": d.Theme,
		"sign_up_url": d.SignUpURL, "participants": d.Participants, "teams": d.Teams, "tracks": trackList,
		"sponsors": sponsors, "faq": d.Doc.FAQ, "schedule": d.Doc.Schedule, "fixed_schedule": d.Fixed, "announcements": anns,
		"submissions": subs, "results_published": d.Results != nil, "results": res,
	})
	return nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
