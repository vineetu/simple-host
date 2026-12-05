// Package reviewfixtures prepares the five reviewer cases on a composed Hack app.
package reviewfixtures

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/web"
	"simplehost/ops/erase"
	"simplehost/products/hack/core"
	sites "simplehost/sites/core"
)

const (
	buildDay    = "review-build-day"
	teamDay     = "review-team-day"
	judgingDay  = "review-judging-day"
	events      = "/v1/hack/events/"
	sampleOrg   = "review-sample-1@simple-hack.app"
	samplePixel = "review-sample-2@simple-hack.app"
	sampleOther = "review-sample-3@simple-hack.app"
)

type fixtures struct {
	ctx      context.Context
	a        *app.App
	reviewer access.Person
}

func (f fixtures) account(email, name string) (access.Person, error) {
	p, err := f.a.People.Ensure(f.ctx, email)
	if err != nil || p.Operator || p.IsTeam || p.Suspended {
		return p, errors.New("an active ordinary account is required for " + name)
	}
	if p.DisplayName == "" {
		if err := f.a.People.Rename(f.ctx, p.ID, name); err != nil {
			return p, errors.New("could not set the display name for " + name)
		}
	}
	return p, nil
}

// call replays a mounted route as its person, as the MCP tools do. No keys,
// sessions or servers are needed. Diagnostics never include a request or reply body.
func (f fixtures) call(who access.Person, method, path, body string, out any) error {
	req, err := http.NewRequestWithContext(f.ctx, method, core.Origin(f.a)+path, strings.NewReader(body))
	if err != nil {
		return errors.New("invalid fixture request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	f.a.Routes.Platform.ServeHTTP(w, web.WithCaller(req, web.Caller{ID: who.ID, Email: who.Email, Via: "app"}))
	if w.Code/100 != 2 {
		return fmt.Errorf("%s %s returned HTTP %d", method, path, w.Code)
	}
	if out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
		return fmt.Errorf("invalid reply for %s", path)
	}
	return nil
}

// retiredSites records the files belonging to the accounts about to be
// deleted. Finish the platform's file cleanup only after the deletion commits.
func (f fixtures) retiredSites(tx *sql.Tx, ev core.Event, includeEvent bool) (erase.Erased, error) {
	var gone erase.Erased
	teams, err := core.Teams(f.ctx, tx, ev.ID)
	if err != nil {
		return gone, err
	}
	for _, team := range teams {
		gone.Owners = append(gone.Owners, team.ID)
	}
	if includeEvent {
		gone.Owners = append(gone.Owners, ev.ID)
	}
	for _, owner := range gone.Owners {
		ids, err := sites.OwnedIDs(f.ctx, tx, owner)
		if err != nil {
			return gone, err
		}
		gone.Sites = append(gone.Sites, ids...)
	}
	return gone, nil
}

// jam walks the permanently reserved names in the order they were offered.
// It deletes only a prior case organised by this reviewer, in reset mode.
func (f fixtures) jam(reset bool) (string, error) {
	for i := 1; ; i++ {
		slug := "review-jam"
		if i > 1 {
			slug += "-" + strconv.Itoa(i)
		}
		err := core.NameFree(f.ctx, f.a.DB, slug)
		if err == nil {
			return slug, nil
		}
		var ref *web.Refusal
		if !errors.As(err, &ref) || ref.Code != "name_taken" {
			return "", errors.New("could not check the Jam address")
		}
		ev, err := core.EventBySlug(f.ctx, f.a.DB, slug)
		if errors.Is(err, core.ErrEventNotFound) {
			continue // already retired
		}
		if err != nil {
			return "", errors.New("could not read the previous Jam")
		}
		var gone erase.Erased
		err = core.InTx(f.ctx, f.a, func(tx *sql.Tx) error {
			locked, err := core.LockEvent(f.ctx, tx, ev.ID)
			if err != nil {
				return err
			}
			owned, err := core.IsOrganiser(f.ctx, tx, locked.ID, f.reviewer.ID)
			if err != nil || !owned {
				return err
			}
			if !reset {
				return errors.New("previous Jam still exists")
			}
			gone, err = f.retiredSites(tx, locked, true)
			if err != nil {
				return err
			}
			return core.DeleteEvent(f.ctx, f.a, tx, locked)
		})
		if err != nil {
			return "", fmt.Errorf("reset the previous Jam at %s", slug)
		}
		gone.Done(f.a)
	}
}

// draft creates an unused event or starts its programme again under the same
// organiser and permanent address. A collision with another organiser is left alone.
func (f fixtures) draft(slug, title string, org access.Person) (core.Event, error) {
	var ev core.Event
	var gone erase.Erased
	err := core.InTx(f.ctx, f.a, func(tx *sql.Tx) error {
		var err error
		ev, err = core.EventBySlug(f.ctx, tx, slug)
		if errors.Is(err, core.ErrEventNotFound) {
			ev, err = core.CreateEvent(f.ctx, f.a, tx, core.NewEvent{Slug: slug, Name: title, CreatorID: org.ID})
			return err
		}
		if err != nil {
			return err
		}
		if ev, err = core.LockEvent(f.ctx, tx, ev.ID); err != nil {
			return err
		}
		owned, err := core.IsOrganiser(f.ctx, tx, ev.ID, org.ID)
		if err != nil {
			return err
		}
		if !owned {
			return errors.New("another organiser owns this address")
		}
		gone, err = f.retiredSites(tx, ev, false)
		if err != nil {
			return err
		}
		ev, err = core.ResetEvent(f.ctx, f.a, tx, ev, title)
		return err
	})
	if err != nil {
		return ev, fmt.Errorf("could not prepare %s under its fixture organiser (check address ownership and retirement)", slug)
	}
	gone.Done(f.a)
	return ev, nil
}

const rubric = `{"criteria":[
	{"name":"Idea","weight":40,"max_points":5},
	{"name":"Execution","weight":40,"max_points":5},
	{"name":"Demo","weight":20,"max_points":5}]}`

func (f fixtures) build() error {
	if _, err := f.draft(buildDay, "Review Build Day", f.reviewer); err != nil {
		return err
	}
	for _, step := range []struct{ method, suffix, body string }{
		{"PATCH", "", `{"about":"Build a small tool for your community.","tagline":"One day to build together"}`},
		{"PUT", "/content", `{"faq":[{"question":"What should I bring?","answer":"Bring a project idea and a laptop."}]}`},
		{"PUT", "/tracks", `{"tracks":[{"slug":"learning","name":"Learning"},{"slug":"community","name":"Community"}]}`},
		{"PUT", "/registration", `{"questions":[{"id":"idea","prompt":"What would you like to build?","required":true}]}`},
		{"PUT", "/rubric", rubric},
	} {
		if err := f.call(f.reviewer, step.method, events+buildDay+step.suffix, step.body, nil); err != nil {
			return err
		}
	}
	return nil
}

// seedTeam adds consenting sample participants directly, with no invitations.
func (f fixtures) seedTeam(tx *sql.Tx, ev core.Event, name string, members ...access.Person) error {
	for _, p := range members {
		if err := core.AddMember(f.ctx, tx, ev, p.ID, core.Participant, core.StatusIn); err != nil {
			return err
		}
	}
	t, err := core.CreateTeam(f.ctx, f.a, tx, ev, core.NewTeam{Name: name, CreatorID: members[0].ID})
	if err != nil {
		return err
	}
	for _, p := range members[1:] {
		if err := core.JoinTeam(f.ctx, f.a, tx, t, p.ID, false); err != nil {
			return err
		}
	}
	return nil
}

func (f fixtures) building(slug, title string, org access.Person, seed func(*sql.Tx, core.Event) error) (core.Event, error) {
	ev, err := f.draft(slug, title, org)
	if err != nil {
		return ev, err
	}
	err = core.InTx(f.ctx, f.a, func(tx *sql.Tx) error {
		if ev, err = core.MoveStage(f.ctx, f.a, tx, ev.ID, core.Open); err != nil {
			return err
		}
		if err := seed(tx, ev); err != nil {
			return err
		}
		ev, err = core.MoveStage(f.ctx, f.a, tx, ev.ID, core.Building)
		return err
	})
	if err != nil {
		return ev, fmt.Errorf("could not prepare teams for %s", slug)
	}
	return ev, nil
}

func (f fixtures) study(org, mate access.Person) error {
	_, err := f.building(teamDay, "Review Team Day", org, func(tx *sql.Tx, ev core.Event) error {
		at := sql.NullTime{Time: core.Now().Add(30 * 24 * time.Hour), Valid: true}
		if _, err := core.SetDeadline(f.ctx, f.a, tx, ev, at); err != nil {
			return err
		}
		return f.seedTeam(tx, ev, "Study Buddies", f.reviewer, mate)
	})
	if err != nil {
		return err
	}
	if err := f.call(org, "PUT", events+teamDay+"/entry-rules", `{"fields":{"site":"optional","video_url":"optional"}}`, nil); err != nil {
		return err
	}
	return f.call(f.reviewer, "PUT", events+teamDay+"/entry", `{"title":"Focus Sessions","tagline":"Make time to study together","tools":["JavaScript"],"maturity":"partial"}`, nil)
}

func (f fixtures) judging(org, pixel, other access.Person) error {
	ev, err := f.building(judgingDay, "Review Judging Day", org, func(tx *sql.Tx, ev core.Event) error {
		if err := f.seedTeam(tx, ev, "Pixel Pushers", pixel); err != nil {
			return err
		}
		return f.seedTeam(tx, ev, "Paper Planes", other)
	})
	if err != nil {
		return err
	}
	if err := f.call(org, "PUT", events+judgingDay+"/rubric", rubric, nil); err != nil {
		return err
	}
	if err := f.call(pixel, "PUT", "/v1/sites/pixel-pushers?owner="+judgingDay+"&create=1", `{"files":{"index.html":"<!doctype html><title>Pixel Garden</title><h1>Pixel Garden</h1><p>A colour palette for a community garden.</p>"}}`, nil); err != nil {
		return err
	}
	if err := f.call(pixel, "PUT", events+judgingDay+"/entry", `{"title":"Pixel Garden","tagline":"Plan a garden in colour","problem":"Gardeners need a shared planting plan","tools":["JavaScript"],"maturity":"working"}`, nil); err != nil {
		return err
	}
	// Moving to Judging notifies existing judges. Add the reviewer afterwards.
	err = core.InTx(f.ctx, f.a, func(tx *sql.Tx) error {
		if _, err := core.MoveStage(f.ctx, f.a, tx, ev.ID, core.Judging); err != nil {
			return err
		}
		return core.AddMember(f.ctx, tx, ev, f.reviewer.ID, core.Judge, core.StatusIn)
	})
	if err != nil {
		return errors.New("could not open judging and seat the reviewer")
	}
	return nil
}

// Reset restores the fixtures using the review account named by Simple Hack.
func Reset(ctx context.Context, a *app.App, out io.Writer) error {
	f := fixtures{ctx: ctx, a: a}
	email := strings.ToLower(strings.TrimSpace(a.Config.ReviewEmail))
	switch email {
	case "":
		return errors.New("set SH_REVIEW_EMAIL")
	case sampleOrg, samplePixel, sampleOther:
		return errors.New("the reviewer must be distinct from the sample accounts")
	}
	// Route handlers commit independently. Serialize complete resets so one
	// run cannot remove a team while another is publishing its entry.
	return core.InTx(ctx, a, func(lock *sql.Tx) error {
		if _, err := lock.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('hack-review-fixtures', 0))`); err != nil {
			return errors.New("could not lock the review fixtures")
		}
		return f.reset(email, out)
	})
}

func (f fixtures) reset(email string, out io.Writer) error {
	var err error
	if f.reviewer, err = f.account(email, "Review Account"); err != nil {
		return err
	}
	org, err := f.account(sampleOrg, "Sample Organiser")
	if err != nil {
		return err
	}
	pixel, err := f.account(samplePixel, "Sample Designer")
	if err != nil {
		return err
	}
	other, err := f.account(sampleOther, "Sample Maker")
	if err != nil {
		return err
	}
	for _, sample := range []access.Person{org, pixel, other} {
		if err := f.call(sample, "PATCH", "/v1/hack/preferences", `{"email_updates":false}`, nil); err != nil {
			return err
		}
	}
	slug, err := f.jam(true)
	if err != nil {
		return err
	}
	if err := f.build(); err != nil {
		return err
	}
	if err := f.study(org, pixel); err != nil {
		return err
	}
	if err := f.judging(org, pixel, other); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "P1 free slug:", slug)
	return err
}
