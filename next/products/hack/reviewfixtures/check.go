package reviewfixtures

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"time"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Check reports every case, including when the configured account has never
// signed in. It doesn't provision accounts, sign-in sessions or credentials.
func Check(ctx context.Context, a *app.App, out io.Writer) error {
	f := fixtures{ctx: ctx, a: a}
	email := strings.TrimSpace(a.Config.ReviewEmail)
	if email == "" {
		return errors.New("set SH_REVIEW_EMAIL")
	}
	p, err := a.People.ByEmail(ctx, email)
	f.reviewer = p
	missing := false
	var slug string
	for i, probe := range []func() error{
		func() error {
			var err error
			slug, err = f.jam(false)
			return err
		},
		f.checkDraft,
		func() error { return f.checkStudy(false) },
		func() error { return f.checkStudy(true) },
		f.checkJudge,
	} {
		result := "OK"
		if err != nil || p.IsTeam || p.Operator || p.Suspended || p.DisplayName == "" {
			result = "missing active ordinary reviewer account with a display name"
			missing = true
		} else if issue := probe(); issue != nil {
			result = issue.Error()
			missing = true
		} else if i == 0 {
			result += " " + slug
		}
		if _, err := fmt.Fprintf(out, "P%d %s\n", i+1, result); err != nil {
			return err
		}
	}
	if missing {
		return errors.New("review fixtures need reset")
	}
	return nil
}

func (f fixtures) checkDraft() error {
	var v struct {
		Role  string
		Event struct {
			Stage, About string
			Tracks       []core.Track
			TakenDown    bool `json:"taken_down"`
		}
		Next struct {
			Item string `json:"item_id"`
		} `json:"next_step"`
	}
	if err := f.call(f.reviewer, "GET", events+buildDay, "", &v); err != nil {
		return err
	}
	if v.Role != core.Organiser || v.Event.Stage != core.Draft || v.Event.TakenDown {
		return errors.New("review-build-day must be an available draft organised by the reviewer")
	}
	if v.Event.About == "" || len(v.Event.Tracks) == 0 {
		return errors.New("draft needs content and tracks")
	}
	if v.Next.Item != "o.open" {
		return errors.New("draft needs a prepared rubric and open sign-up as its next step")
	}
	var reg struct {
		Questions []struct{ Prompt string }
		JoinURL   string `json:"join_url"`
	}
	if err := f.call(f.reviewer, "GET", events+buildDay+"/registration", "", &reg); err != nil {
		return err
	}
	if len(reg.Questions) == 0 || reg.Questions[0].Prompt == "" || reg.JoinURL == "" {
		return errors.New("draft needs registration questions and a participant link")
	}
	return nil
}

func (f fixtures) checkStudy(site bool) error {
	ev, err := core.EventBySlug(f.ctx, f.a.DB, teamDay)
	if err != nil || ev.Stage != core.Building || ev.TakenDown() || !ev.Deadline.Valid || !ev.Deadline.Time.After(core.Now()) {
		return errors.New("review-team-day needs Building with a future deadline")
	}
	t, err := core.TeamOf(f.ctx, f.a.DB, ev.ID, f.reviewer.ID)
	if err != nil || t.Name != "Study Buddies" || t.Slug != "study-buddies" || t.Closed(ev, core.Now()) {
		return errors.New("reviewer needs an editable Study Buddies team")
	}
	mate, err := f.a.People.ByEmail(f.ctx, samplePixel)
	if err != nil {
		return errors.New("sample teammate is missing")
	}
	members, err := core.TeamMembers(f.ctx, f.a.DB, t.ID)
	if err != nil || len(members) != 2 || !slices.Contains(members, mate.ID) {
		return errors.New("Study Buddies needs its sample teammate")
	}
	if site {
		var v struct {
			Site struct {
				Ready, Frozen, Exists bool
				TakenDown             bool `json:"taken_down"`
				Name, Owner           string
			}
		}
		if err := f.call(f.reviewer, "GET", events+teamDay+"/site", "", &v); err != nil {
			return err
		}
		if !v.Site.Ready || v.Site.Frozen || v.Site.TakenDown || v.Site.Exists || v.Site.Owner != teamDay || v.Site.Name != t.Slug {
			return errors.New("Study Buddies needs an unpublished, writable site")
		}
		return nil
	}
	var v struct {
		Entry    struct{ Title string }
		Editable bool
		Deadline time.Time
		Missing  []string
	}
	if err := f.call(f.reviewer, "GET", events+teamDay+"/entry", "", &v); err != nil {
		return err
	}
	if !v.Editable || !v.Deadline.After(core.Now()) || v.Entry.Title == "" || v.Entry.Title == "Study Timer" || !slices.Equal(v.Missing, []string{"problem"}) {
		return errors.New("expected the editable starter title and one missing problem statement")
	}
	return nil
}

func (f fixtures) checkJudge() error {
	ev, err := core.EventBySlug(f.ctx, f.a.DB, judgingDay)
	if err != nil || ev.Stage != core.Judging || ev.TakenDown() {
		return errors.New("review-judging-day must be open for judging")
	}
	m, err := core.MemberOf(f.ctx, f.a.DB, ev.ID, f.reviewer.ID)
	if err != nil || m.Role != core.Judge || !m.In() {
		return errors.New("reviewer needs to be a judge")
	}
	criteria, err := core.Rubric.Get(f.ctx, f.a, f.a.DB, ev.ID)
	if err != nil || len(criteria) != 3 {
		return errors.New("expected three rubric criteria")
	}
	for _, c := range criteria {
		if c.MaxPoints != 5 {
			return errors.New("each criterion must allow five points")
		}
	}
	type scoredTeam struct {
		ID string `json:"team_id"`
	}
	var v struct {
		Queue []struct {
			Team             struct{ Slug, Name string }
			ID               string `json:"team_id"`
			Incomplete, Done bool
		}
		Scores []scoredTeam
	}
	if err := f.call(f.reviewer, "GET", events+judgingDay+"/judge/queue", "", &v); err != nil {
		return err
	}
	teams, err := core.Teams(f.ctx, f.a.DB, ev.ID)
	if err != nil || !slices.ContainsFunc(teams, func(t core.Team) bool { return t.Slug == "paper-planes" && t.Name == "Paper Planes" }) {
		return errors.New("second sample team is missing")
	}
	for _, row := range v.Queue {
		if row.Team.Slug != "pixel-pushers" || row.Team.Name != "Pixel Pushers" {
			continue
		}
		if row.Incomplete || row.Done || slices.ContainsFunc(v.Scores, func(s scoredTeam) bool { return s.ID == row.ID }) {
			return errors.New("Pixel Pushers needs a complete, unscored entry")
		}
		// Ask for the published file as a visitor. This also catches a wrong
		// data directory, an offline site or a site that requires sign-in.
		req := httptest.NewRequestWithContext(f.ctx, http.MethodHead, core.TeamSiteURL(f.a, ev.Slug, row.Team.Slug), nil)
		page := httptest.NewRecorder()
		f.a.ServeHTTP(page, req)
		if page.Code != http.StatusOK || !strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") {
			return errors.New("Pixel Pushers needs a published public page")
		}
		return nil
	}
	return errors.New("Pixel Pushers is missing from the reviewer's eligible judging queue")
}
