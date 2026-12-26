package content

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestWriteEventPages is not a check: with SH_HACK_PAGES set to a folder it
// writes the public event page in every state and every Look there, for the
// web app's catalogue (make hack-web-pages). The clock is the catalogue's
// (web/hack/src/catalogue/fixtures.ts NOW), so countdowns and Now/Next marks
// stay put; links to the app are root-relative, so the catalogue serves them.
func TestWriteEventPages(t *testing.T) {
	dir := os.Getenv("SH_HACK_PAGES")
	if dir == "" {
		t.Skip("SH_HACK_PAGES not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	pageNow = func() time.Time { return now }
	defer func() { pageNow = time.Now }()
	pages := newPages()
	write := func(name string, p pageData) {
		b, err := pages.assemble(p)
		if err != nil {
			t.Fatal(err)
		}
		corner := "account-corner"
		if name == "event-classic-invitation" {
			corner = "account-signed-in"
		}
		b = bytes.ReplaceAll(b, []byte(`src="/account-corner"`), []byte(`src="/catalogue-pages/`+corner+`.html"`))
		if err := os.WriteFile(filepath.Join(dir, name+".html"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, look := range []string{"", "poster", "confetti", "boardroom", "garden", "terminal"} {
		name := look
		if name == "" {
			name = "classic"
		}
		open := cataloguePage(now, "open")
		open.Theme = look
		write("event-"+name+"-open", open)
		res := cataloguePage(now, "results")
		res.Theme = look
		write("event-"+name+"-results", res)
	}
	for _, stage := range []string{"draft", "building", "judging"} {
		write("event-classic-"+stage, cataloguePage(now, stage))
	}
	winners := cataloguePage(now, "results")
	winners.Results = &resultsView{Rows: []resultRow{
		{TeamID: "t1", Rank: 1, TeamName: "Lumbung", Overall: true, URL: "#result-t1"},
		{TeamID: "t2", Rank: 1, TeamName: "Ojek AI", TrackName: "Getting around", TrackWinner: true, TrackPrize: "Rp 2,500,000"},
	}}
	write("event-classic-winners", winners)
	plain := pageData{Slug: "quiet-night", Title: "Quiet Night", Stage: "open", TimeZone: "UTC", Color: "#267b79"}
	write("event-classic-bare", plain)
	plain.AcceptNewPeople = true
	write("event-classic-invitation", plain)
	plain.Stage, plain.SignUpURL = "building", "/e/quiet-night/apply"
	write("event-classic-building-apply", plain)
	gone := cataloguePage(now, "open")
	gone.TakenDown, gone.TakenDownReason, gone.Theme = true, "It broke the rules for public pages.", "poster"
	write("event-takendown", gone)
	for name, v := range map[string]eventView{
		"event-notfound": {NotFound: true, Title: "Event not found"},
		"event-unopened": {PrivateDraft: true, Title: "This event isn’t open yet."},
	} {
		b, err := pages.execute("hack-event.html", v)
		if err != nil {
			t.Fatal(err)
		}
		b = bytes.ReplaceAll(b, []byte(`src="/account-corner"`), []byte(`src="/catalogue-pages/account-corner.html"`))
		if err := os.WriteFile(filepath.Join(dir, name+".html"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// cataloguePage is a full event: every section, at one stage.
func cataloguePage(now time.Time, stage string) pageData {
	at := func(d time.Duration) string { return now.Add(d).Format(time.RFC3339) }
	p := pageData{
		Slug: "jakarta-ai-night", Title: "Jakarta AI Night", Tagline: "Build something useful for your city in one weekend.",
		About:  "A weekend of making with AI tools, for anyone who lives or works in Jakarta.\n\nBring a laptop and an idea, or join a team on the night.",
		Rules:  "Teams of up to four.\nEverything you show must be built during the event.",
		Prizes: "Overall winner: Rp 10,000,000.\nEach track winner: Rp 2,500,000.",
		Stage:  stage, TimeZone: "Asia/Jakarta",
		StartsAt: now.Add(-24 * time.Hour), EndsAt: now.Add(30 * time.Hour), Participants: 48, Teams: 12,
		Color: "#d15d48",
		Tracks: []trackView{
			{Name: "Food", Challenge: "Help street vendors and co-ops run their day.", Prize: "Rp 2,500,000"},
			{Name: "Getting around", Challenge: "Make the commute calmer.", Prize: ""},
		},
		Doc: Doc{
			Sponsors: []Sponsor{
				{Name: "Kopi Kenangan", Tier: "Gold", URL: "https://example.com/kopi", LogoData: "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 28 28'%3E%3Crect width='28' height='28' rx='6' fill='%23267b79'/%3E%3C/svg%3E"},
				{Name: "Gojek Labs", Tier: "", URL: ""},
			},
			FAQ: []FAQ{
				{Question: "Do I need a team?", Answer: "No. Come on your own and find one on the night,\nor ask the organisers to place you."},
				{Question: "Can I use any AI tool?", Answer: "Yes, any tool you like."},
			},
			Schedule: []ScheduleItem{
				{Title: "Doors open", Description: "Coffee, name tags and team finding.", StartAt: at(-2 * time.Hour), EndAt: at(-1 * time.Hour)},
				{Title: "Build", Description: "Heads down.", StartAt: at(-1 * time.Hour), EndAt: at(5 * time.Hour)},
				{Title: "Demos", StartAt: at(6 * time.Hour), EndAt: at(8 * time.Hour)},
			},
		},
		Announcements: []announcementLine{
			{Title: "Wi-Fi password", Body: "It is on the whiteboard by the door.", BodyHTML: "It is on the whiteboard by the door.", When: "20 Nov 2026", Pinned: true},
			{Title: "Lunch is here", Body: "Second floor.", BodyHTML: "Second floor.", When: "20 Nov 2026"},
			{Title: "Welcome", Body: "See you on Friday.", BodyHTML: "See you on Friday.", When: "20 Nov 2026"},
			{Title: "Tracks are out", Body: "Two tracks this year.", BodyHTML: "Two tracks this year.", When: "20 Nov 2026"},
		},
	}
	if stage == "open" {
		p.AcceptNewPeople = true
		p.SignUpURL = "/e/jakarta-ai-night/apply"
		p.Deadline = now.Add(50 * time.Hour)
		p.StartsAt, p.EndsAt = now.Add(48*time.Hour), now.Add(80*time.Hour)
	}
	if stage == "building" {
		p.Deadline = now.Add(26*time.Hour + 5*time.Minute)
	}
	if stage == "judging" || stage == "results" {
		p.Submissions = []submission{
			{card: card{Title: "Rice Ledger", Tagline: "A shared ledger farmers keep by voice message.", Problem: "Village co-ops lose track of who lent what.", Audience: "Rice co-ops", Tools: []string{"Claude", "Sheets"}, Maturity: "working", SiteURL: "https://lumbung.example/", VideoURL: "https://youtu.be/abc", VideoHost: "YouTube"}, TeamName: "Lumbung", ScreenshotURL: "/og-hack.png"},
			{card: card{Title: "Ride Buddy", Problem: "Drivers wait hours between rides.", Maturity: "concept", CodeURL: "https://github.com/example/ride", CodeHost: "GitHub"}, TeamName: "Ojek AI"},
		}
		p.Voting = stage == "judging"
	}
	if stage == "results" {
		entry := func(title, problem, maturity string) *card {
			return &card{Title: title, Tagline: "One line on what it does.", Problem: problem, Audience: "People in Jakarta", Tools: []string{"Claude"}, Maturity: maturity, SiteURL: "https://example.com/", VideoURL: "https://youtu.be/abc", VideoHost: "YouTube"}
		}
		p.Results = &resultsView{FullRanking: true, Rows: []resultRow{
			{TeamID: "t1", Rank: 1, TeamName: "Lumbung", Overall: true, OverallPrize: "Overall winner", Score: "86.50", Card: entry("Rice Ledger", "Co-ops lose track.", "working")},
			{TeamID: "t2", Rank: 2, TeamName: "Ojek AI", TrackName: "Getting around", TrackWinner: true, TrackPrize: "Rp 2,500,000", Score: "80.25", Card: entry("Ride Buddy", "Drivers wait.", "partial")},
			{TeamID: "t3", Rank: 3, TeamName: "Kopi", Score: "71.00", Tied: true, Card: entry("Kopi Club", "Warungs lose regulars.", "concept")},
			{TeamID: "t4", Rank: 3, TeamName: "Batik Bot", Score: "71.00", Tied: true, Card: &card{Title: "Batik Bot", Maturity: "concept"}},
		}}
	}
	return p
}

func TestNextScheduleRow(t *testing.T) {
	now := time.Now().UTC()
	for _, stage := range []string{"building", "results", "archived"} {
		next := []string{}
		for _, row := range view(cataloguePage(now, stage), now).Schedule {
			if row.Status == "Next" {
				next = append(next, row.Title)
			}
		}
		if (stage == "building" && (len(next) != 1 || next[0] != "Demos")) || (stage != "building" && len(next) != 0) {
			t.Errorf("%s: Next on %v", stage, next)
		}
	}
}
