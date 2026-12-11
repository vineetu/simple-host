package content

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"simplehost/core/web"
	"simplehost/products/hack/core/rules/hackevents"
)

// The built-in event page's view and its rendering: the page's data
// (pageData, from page.go) becomes the template's view (eventView), each
// present section renders in the stage's order, and the page goes out with
// its security headers. The template and the themes are the old page's
// (page/hack-event.html, page/themes.css), kept as the organisers chose.
// The page holds no per-request value, so the same content is the same
// page: its one script is allowed by its hash, not a nonce.

//go:embed page
var pageFiles embed.FS

// pageNow is the page's clock.
var pageNow = time.Now

// pageData is everything the page shows, read once.
type pageData struct {
	OrganiserNames                             string
	Slug, Title, Tagline, About, Rules, Prizes string
	Stage, TimeZone                            string
	StartsAt, EndsAt, Deadline                 time.Time // zero: not set
	Participants, Teams                        int
	AppURL, SignUpURL, IconURL                 string
	Color, Theme                               string
	TakenDown                                  bool
	TakenDownReason                            string
	AcceptNewPeople                            bool
	Voting                                     bool // people's choice is on
	Submissions                                []submission
	Tracks                                     []trackView
	Results                                    *resultsView
	Doc                                        Doc
	Announcements                              []announcementLine
	Fixed                                      []FixedRow
}

type trackView struct{ Name, Challenge, Prize string }

// card is one team's public summary card.
type card struct {
	Title, Tagline, Problem, Audience, Maturity string
	Tools                                       []string
	SiteURL, VideoURL, VideoHost, CodeURL       string
	CodeHost                                    string
}

// submission is a shown entry, by team.
type submission struct {
	card
	TeamID, TeamName, TrackName, ScreenshotURL string
	MaturityLabel                              string
}

// resultsView is the published results as the page shows them.
type resultsView struct {
	FullRanking bool
	ShowTotals  bool
	Rows        []resultRow
}

type resultRow struct {
	TeamID, TeamName, URL string
	Rank                  int
	Tied, TrackWinner     bool
	TrackName, TrackPrize string
	OverallPrize          string
	Overall               bool
	Score                 string
	Card                  *card
}

type announcementLine struct {
	Title, Body, When string
	BodyHTML          template.HTML // the rules' rendering, which escapes every character of the organiser's text
	Pinned            bool
}

type sponsorView struct {
	Name, Tier, URL string
	Logo            template.URL
	Avatar          string
}

type scheduleView struct {
	Title, Description, When, Status string
	Fixed                            bool
}

type cta struct {
	Label, URL string
	Strong     bool
}

type chip struct{ ID, Label string }

type stageCard struct {
	Kicker, Heading, Body, Note      string
	Primary, Secondary, Extra        *cta
	CountdownInNote, CountdownInBody bool
}

type resultsBlock struct {
	Heading, ScoreNote         string
	AnyRanked, ShowScoreHeader bool
	HasCards                   bool
	Rows                       []resultRowView
}

type resultRowView struct {
	resultRow
	Avatar, TrackPill, ShotLetter, MaturityLabel string
	WinnerPill                                   bool
	Shot                                         string
}

// eventView is the template's data.
type eventView struct {
	OrganiserNames           string
	Title, Tagline           string
	DateRange, ZoneNote      string
	StagePill                string
	IconURL, Initial, Color  string
	Ink, Theme, Slug, AppURL string
	TakenDown                bool
	TakenDownReason          string
	NotFound, PrivateDraft   bool
	CountLine                string
	MetaDescription, OGImage string
	Chips                    []chip
	StageCard                *stageCard
	Results                  *resultsBlock
	Sections                 []template.HTML
	Deadline, CountdownText  string

	About, Rules, Prizes                [][]string
	Tracks                              []trackView
	FAQ                                 []FAQ
	Schedule                            []scheduleView
	RulesCollapsed                      bool
	Sponsors                            []sponsorView
	AnnouncementLines, AnnouncementMore []announcementLine
	Submissions                         []submission
}

// pages holds the parsed template.
type pages struct {
	once sync.Once
	tmpl *template.Template
	err  error
}

func newPages() *pages { return &pages{} }

func (p *pages) template() (*template.Template, error) {
	p.once.Do(func() {
		p.tmpl, p.err = template.New("hack-event.html").Funcs(template.FuncMap{"themesVersion": themesVersion}).
			ParseFS(pageFiles, "page/hack-event.html")
	})
	return p.tmpl, p.err
}

func (p *pages) execute(name string, data any) ([]byte, error) {
	t, err := p.template()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = t.ExecuteTemplate(&buf, name, data)
	return buf.Bytes(), err
}

func themesVersion() string {
	b, _ := fs.ReadFile(pageFiles, "page/themes.css")
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:5])
}

func themesCSS(w http.ResponseWriter, r *http.Request) {
	b, _ := fs.ReadFile(pageFiles, "page/themes.css")
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	web.ServeAsset(w, r, "themes.css", "", time.Time{}, b)
}

// stageOrder is each stage's order of sections (the stage card, results and
// people's choice are placed under the header).
var stageOrder = map[string][]string{
	"draft":    {"about", "tracks", "prizes", "schedule", "rules", "faq", "sponsors", "announcements"},
	"open":     {"about", "tracks", "prizes", "schedule", "faq", "rules", "sponsors", "announcements"},
	"building": {"announcements", "schedule", "tracks", "about", "prizes", "rules", "faq", "sponsors"},
	"judging":  {"submissions", "announcements", "schedule", "tracks", "about", "prizes", "rules", "faq", "sponsors"},
	"results":  {"submissions", "sponsors", "tracks", "about", "prizes", "announcements", "schedule", "rules", "faq"},
	"archived": {"submissions", "sponsors", "tracks", "about", "prizes", "announcements", "schedule", "rules", "faq"},
}

var chipLabel = map[string]string{"about": "About", "tracks": "Tracks", "prizes": "Prizes", "schedule": "Schedule", "faq": "FAQ",
	"rules": "Rules", "sponsors": "Sponsors", "announcements": "Announcements", "submissions": "Entries"}

var present = map[string]func(v *eventView) bool{
	"about":         func(v *eventView) bool { return len(v.About) > 0 },
	"tracks":        func(v *eventView) bool { return len(v.Tracks) > 0 },
	"prizes":        func(v *eventView) bool { return len(v.Prizes) > 0 },
	"schedule":      func(v *eventView) bool { return len(v.Schedule) > 0 },
	"faq":           func(v *eventView) bool { return len(v.FAQ) > 0 },
	"rules":         func(v *eventView) bool { return len(v.Rules) > 0 },
	"sponsors":      func(v *eventView) bool { return len(v.Sponsors) > 0 },
	"announcements": func(v *eventView) bool { return len(v.AnnouncementLines) > 0 },
	"submissions":   func(v *eventView) bool { return len(v.Submissions) > 0 },
}

// assemble renders the whole page: the view first, then each present
// section in the stage's order.
func (p *pages) assemble(d pageData) ([]byte, error) {
	v := view(d, pageNow())
	if v.Results != nil {
		v.Chips = append(v.Chips, chip{ID: "results", Label: v.Results.Heading})
	}
	for _, key := range stageOrder[d.Stage] {
		if !present[key](&v) {
			continue
		}
		b, err := p.execute("sec-"+key, &v)
		if err != nil {
			return nil, err
		}
		v.Sections = append(v.Sections, template.HTML(b))
		v.Chips = append(v.Chips, chip{ID: key, Label: chipLabel[key]})
	}
	return p.execute("hack-event.html", v)
}

// The page's one script (the deadline countdown), allowed by its hash.
var scriptHash = func() string {
	b, _ := fs.ReadFile(pageFiles, "page/hack-event.html")
	s := string(b)
	i := strings.Index(s, "<script>")
	j := strings.Index(s, "</script>")
	if i < 0 || j < i {
		return ""
	}
	sum := sha256.Sum256([]byte(s[i+len("<script>") : j]))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}()

// write sends a rendered page with its headers. A draft, a taken-down
// event and a missing one are never indexed.
func write(w http.ResponseWriter, r *http.Request, app string, status int, noindex bool, page []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", fmt.Sprintf("default-src 'none'; script-src %s; style-src %s 'unsafe-inline'; img-src 'self' %[2]s data:; font-src %[2]s; frame-src %[2]s; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
		scriptHash, app))
	if noindex {
		w.Header().Set("X-Robots-Tag", "noindex")
	}
	sum := sha256.Sum256(page)
	etag := `"` + hex.EncodeToString(sum[:12]) + `"`
	w.Header().Set("ETag", etag)
	if status == http.StatusOK && r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(page)
	}
}

// view decides everything the page shows before any section renders.
func view(d pageData, now time.Time) eventView {
	loc, zone := eventLocation(d.TimeZone)
	color := d.Color
	v := eventView{Slug: d.Slug, Title: d.Title, Tagline: d.Tagline, OrganiserNames: d.OrganiserNames, StagePill: stagePills[d.Stage], IconURL: d.IconURL,
		Initial: initials(d.Title), Color: color, Ink: ink(color), Theme: d.Theme, AppURL: d.AppURL,
		TakenDown: d.TakenDown, TakenDownReason: d.TakenDownReason, DateRange: dateRange(d.StartsAt, d.EndsAt, loc), MetaDescription: d.Tagline}
	if v.DateRange != "" {
		first := d.StartsAt
		if first.IsZero() {
			first = d.EndsAt
		}
		v.ZoneNote = "times in " + zoneAbbr(first.In(loc), zone)
	}
	if d.Teams > 0 && d.Stage != "draft" {
		v.CountLine = plural(d.Teams, "team") + " · " + plural(d.Participants, "participant")
	}
	if v.MetaDescription == "" {
		v.MetaDescription = strings.TrimSpace(d.Title + " · " + v.StagePill)
	}
	if !d.TakenDown {
		v.OGImage = d.IconURL
	}
	v.About, v.Rules, v.Prizes = paras(d.About), paras(d.Rules), paras(d.Prizes)
	v.Tracks, v.FAQ, v.Submissions = d.Tracks, d.Doc.FAQ, d.Submissions
	v.Sponsors = sponsorViews(d.Doc.Sponsors)
	finished := d.Stage == "results" || d.Stage == "archived"
	v.Schedule = scheduleViews(d.Doc.Schedule, d.Fixed, loc, zone, now, !finished)
	v.RulesCollapsed = finished
	for i, a := range d.Announcements {
		if i < 3 {
			v.AnnouncementLines = append(v.AnnouncementLines, a)
		} else {
			v.AnnouncementMore = append(v.AnnouncementMore, a)
		}
	}
	in := stageInput{Stage: d.Stage, AppURL: d.AppURL, VoteURL: d.AppURL + "/e/" + d.Slug + "/vote", SignUpURL: d.SignUpURL, AcceptNewPeople: d.AcceptNewPeople, Voting: d.Voting, ResultsPublished: d.Results != nil}
	if !d.Deadline.IsZero() {
		dl := d.Deadline.In(loc)
		abbr := zoneAbbr(dl, zone)
		in.DeadlineNote = dl.Format("Mon 2 Jan 2006, 3:04 pm") + " " + abbr
		in.DeadlineHeading = dl.Format("Mon 2 Jan, 3:04 pm") + " " + abbr
		v.Deadline = d.Deadline.UTC().Format(time.RFC3339)
		if d.Stage == "open" || d.Stage == "building" {
			in.Countdown, in.DeadlinePassed = now.Before(d.Deadline), !now.Before(d.Deadline)
		}
		if in.Countdown {
			v.CountdownText = countdown(now, d.Deadline)
		}
	}
	v.StageCard = buildStageCard(in)
	if d.Results != nil {
		v.Results = buildResults(d.Results)
	}
	return v
}

// stagePills are the header's stage words (the app's own).
var stagePills = map[string]string{"draft": "Not open yet", "open": "Sign-up open", "building": "Building",
	"judging": "Judging", "results": "Results", "archived": "Ended"}

type stageInput struct {
	Stage, AppURL, SignUpURL      string
	VoteURL                       string
	DeadlineNote, DeadlineHeading string
	AcceptNewPeople, Voting       bool
	Countdown, DeadlinePassed     bool
	ResultsPublished              bool
}

// buildStageCard is the one stage card under the header. A listed event
// shows "Sign up" while sign-up is on (R1); any other event asks for the
// organisers' join link.
func buildStageCard(in stageInput) *stageCard {
	signIn := &cta{Label: "Already joined? Sign in", URL: in.AppURL + "/events"}
	switch in.Stage {
	case "draft":
		return &stageCard{Kicker: "Not open yet", Heading: "The organisers are still setting this up",
			Body: "Details may change before sign-up opens. Check back here later."}
	case "open", "building":
		c := &stageCard{Kicker: "Sign-up is open", Heading: "Join with the link from the organisers",
			Body:      "The organisers share a join link, for example in a WhatsApp group or by email. Open it and sign in with your email.",
			Secondary: signIn}
		if in.Stage == "building" {
			c.Kicker, c.Heading, c.CountdownInBody = "Teams are building", "Building is under way", in.Countdown
			c.Body = "Sign-up is still open. Join with the link from the organisers."
			if in.DeadlinePassed {
				c.Heading = "Entries are closed"
			} else if in.DeadlineHeading != "" {
				c.Heading = "Entries close " + in.DeadlineHeading
			}
		} else {
			if in.DeadlinePassed {
				c.Note = "Entries are closed"
			} else if in.DeadlineNote != "" {
				c.Note, c.CountdownInNote = "Entries close "+in.DeadlineNote, in.Countdown
			}
		}
		switch {
		case !in.AcceptNewPeople:
			c.Body = "Sign-up is closed. People who already joined can sign in."
		case in.SignUpURL != "":
			c.Body = "Sign in with your email and fill in a short form. The organisers decide who joins. Have a join link from the organisers? Open that instead."
			c.Primary = &cta{Label: "Sign up", URL: in.SignUpURL, Strong: true}
		}
		return c
	case "judging":
		c := &stageCard{Kicker: "Judging is under way", Heading: "The judges are scoring every entry", Body: "Winners will be posted on this page."}
		if in.Voting { // card 12: people's choice is open during Judging, for anyone signed in
			c.Body = "Winners will be posted on this page. Pick the team you like best meanwhile: one vote each, and you can change it until judging ends."
			c.Primary = &cta{Label: "Vote for your favourite", URL: in.VoteURL, Strong: true}
		}
		return c
	case "results":
		if in.ResultsPublished {
			return nil
		}
		return &stageCard{Kicker: "Results coming soon", Heading: "Winners will be posted here", Body: "The organisers publish the results on this page."}
	case "archived":
		if in.ResultsPublished {
			return nil
		}
		return &stageCard{Kicker: "This event has ended", Heading: "Thanks to everyone who took part"}
	}
	return nil
}

func buildResults(res *resultsView) *resultsBlock {
	out := &resultsBlock{Heading: "Winners"}
	if res.FullRanking {
		out.Heading = "Results"
	}
	for _, row := range res.Rows {
		out.AnyRanked = out.AnyRanked || row.Rank > 0
		out.HasCards = out.HasCards || row.Card != nil
		if row.Score != "" {
			out.ShowScoreHeader = out.ShowScoreHeader || res.FullRanking
			out.ScoreNote = "Scores are the judges' totals."
		}
		rv := resultRowView{resultRow: row, Avatar: initials(row.TeamName), ShotLetter: initials(row.TeamName), WinnerPill: !res.FullRanking && row.Overall}
		if row.TrackWinner {
			rv.TrackPill = "Track winner"
			if row.TrackName != "" {
				rv.TrackPill = row.TrackName + " winner"
			}
			if row.TrackPrize != "" {
				rv.TrackPill += " · " + row.TrackPrize
			}
		}
		if row.Card != nil {
			rv.MaturityLabel = maturityLabels[row.Card.Maturity]
		}
		out.Rows = append(out.Rows, rv)
	}
	for i := range out.Rows {
		if out.HasCards && out.Rows[i].Card == nil {
			out.Rows[i].Card = &card{} // every row of the card layout has one
		}
	}
	return out
}

var maturityLabels = map[string]string{"working": "Demo-ready", "partial": "Partly working", "concept": "Concept"}

func sponsorViews(ss []Sponsor) []sponsorView {
	var out []sponsorView
	for _, s := range ss {
		v := sponsorView{Name: s.Name, Tier: s.Tier, URL: s.URL, Avatar: initials(s.Name)}
		if logoValid(s.LogoData) && s.LogoData != "" {
			v.Logo = template.URL(s.LogoData)
		}
		out = append(out, v)
	}
	return out
}

func announcementLines(as []announcementIn, loc *time.Location) []announcementLine {
	var out []announcementLine
	for _, a := range as {
		out = append(out, announcementLine{Title: a.Title, Body: a.Text, When: a.At.In(loc).Format("2 Jan 2006"), Pinned: a.Pinned,
			BodyHTML: template.HTML(hackevents.AnnouncementHTML(a.Text))})
	}
	return out
}

// announcementIn is an announcement as messages gives it.
type announcementIn struct {
	Title  string
	Text   string
	At     time.Time
	Pinned bool
}
