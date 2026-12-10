package people

// The one sign-up form (card 3): the join link, the judge link and a listed
// event's public sign-up preview and accept the same way. A participant
// answers the organiser's questions; everyone accepts the code of conduct.
// A join-link sign-up waits only when approval is on; a public sign-up
// (E/apply) always waits for an organiser (R1).

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/model"
)

// How someone signs up.
type way struct {
	kind   string // join, judge or apply
	role   string // participant or judge
	public bool   // a listed event's public sign-up
}

var (
	byJoin  = way{"join", core.Participant, false}
	byJudge = way{"judge", core.Judge, false}
	byApply = way{"apply", core.Participant, true}
)

var (
	errConduct   = web.Refuse(http.StatusBadRequest, "accept_code_of_conduct", "Accept the code of conduct to sign up.")
	errClosed    = web.Refuse(http.StatusConflict, "signup_closed", "Sign-up is open only while the event is in Sign-up open or Building. Ask the organisers.")
	errNotNew    = web.Refuse(http.StatusConflict, "applications_off", "The organisers are not accepting new people right now. Ask them.")
	errNotListed = web.Refuse(http.StatusForbidden, "not_listed", "This event takes people only by its sign-up link. Ask the organisers for it.")
	errName      = web.Refuse(http.StatusBadRequest, "invalid_name", "Give a name of at most 100 characters.")
	errOtherRole = web.Refuse(http.StatusConflict, "already_in_event", "You are in this event already, in another role. Leave it first.")
)

// open is nil when the way of signing up works now, else why not.
func open(ev core.Event, s core.Signup, w way) error {
	switch {
	case ev.TakenDown():
		return core.ErrTakenDown
	case ev.Ended():
		return core.ErrEnded
	case w.role == core.Judge:
		return nil
	case ev.Stage != core.Open && ev.Stage != core.Building:
		return errClosed
	case !s.AcceptNewPeople:
		return errNotNew
	case w.public && !s.Listed:
		return errNotListed
	}
	return nil
}

func (h *handler) previewJoin(w http.ResponseWriter, r *http.Request) error {
	ev, err := eventOfCode(r.Context(), h.a.DB, colJoin, r.PathValue("code"))
	if err != nil {
		return err
	}
	return h.preview(w, r, ev, byJoin)
}

func (h *handler) previewJudge(w http.ResponseWriter, r *http.Request) error {
	ev, err := eventOfCode(r.Context(), h.a.DB, colJudge, r.PathValue("code"))
	if err != nil {
		return err
	}
	return h.preview(w, r, ev, byJudge)
}

// publicEvent is the event a public sign-up names: a draft or taken-down
// event is not found.
func publicEvent(ctx context.Context, q db.Q, slug string) (core.Event, error) {
	ev, err := core.EventBySlug(ctx, q, slug)
	if err == nil && (ev.Stage == core.Draft || ev.TakenDown()) {
		err = core.ErrEventNotFound
	}
	return ev, err
}

func (h *handler) previewApply(w http.ResponseWriter, r *http.Request) error {
	ev, err := publicEvent(r.Context(), h.a.DB, r.PathValue("slug"))
	if err != nil {
		return err
	}
	return h.preview(w, r, ev, byApply)
}

// organiserNames reads only the public display names, in membership order.
func organiserNames(ctx context.Context, a *app.App, q db.Q, eventID string) (string, error) {
	ids, err := core.Organisers(ctx, q, eventID)
	if err != nil {
		return "", err
	}
	var names []string
	for _, id := range ids {
		person, err := a.People.Get(ctx, id)
		if err != nil {
			return "", err
		}
		if name := strings.TrimSpace(person.DisplayName); name != "" {
			names = append(names, name)
		}
	}
	if len(names) < 2 {
		return strings.Join(names, ""), nil
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last], nil
}

// preview is what a sign-up link opens: the event, the questions, the code
// of conduct, whether signing up works now (and why not), whether it waits
// for an organiser, and where the signed-in caller stands. The Join, Judge
// and Apply screens read the event's facts at the top level (slug, title,
// tagline, dates), the questions as signup_questions, the code of conduct
// as coc_default (the standing text every event has, card 3) and coc_text
// (the organisers' own), and the caller's name as account_name.
func (h *handler) preview(w http.ResponseWriter, r *http.Request, ev core.Event, by way) error {
	ctx := r.Context()
	if ev.TakenDown() {
		return core.ErrTakenDown
	}
	s, err := signup(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	coc, err := core.CocText.Get(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	tagline, err := core.Tagline.Get(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	waits := by.role == core.Participant && (by.public || s.Approval)
	questions := []model.SignupQuestion{}
	if by.role == core.Participant {
		questions = s.Questions
	}
	out := map[string]any{"kind": by.kind, "role": by.role, "event": h.brief(ev), "code_of_conduct": coc,
		"questions": questions, "open": true, "waits": waits, "me": nil,
		"slug": ev.Slug, "title": ev.Name, "tagline": tagline, "stage": ev.Stage, "time_zone": ev.TimeZone,
		"starts_at": stamp(ev.StartsAt), "ends_at": stamp(ev.EndsAt), "joinable": true, "applications_open": true,
		"approval_required": waits, "signup_questions": questions, "coc_default": hackevents.DefaultCoC, "coc_text": coc}
	if by == byJoin || by == byJudge {
		name, err := organiserNames(ctx, h.a, h.a.DB, ev.ID)
		if err != nil {
			return err
		}
		if name != "" {
			out["organiser_name"] = name
		}
	}
	var ref *web.Refusal
	if err := open(ev, s, by); errors.As(err, &ref) {
		out["open"], out["joinable"], out["applications_open"], out["closed_reason"], out["closed_text"] = false, false, false, ref.Code, ref.Fix
	}
	if c := web.CallerOf(r); c.ID != "" && !c.Visitor() {
		if out["me"], err = standing(ctx, h.a.DB, ev, c.ID); err != nil {
			return err
		}
		p, err := h.a.People.Get(ctx, c.ID)
		if err != nil {
			return err
		}
		out["account_name"] = p.DisplayName
	}
	w.Header().Set("Cache-Control", "no-store")
	web.JSON(w, http.StatusOK, out)
	return nil
}

// standing is where the person is in the event: nil when nowhere. The
// Apply screen reads the status in its words as approval_status.
func standing(ctx context.Context, q db.Q, ev core.Event, personID string) (any, error) {
	if org, err := core.IsOrganiser(ctx, q, ev.ID, personID); err != nil || org {
		return map[string]string{"role": core.Organiser, "status": core.StatusIn, "approval_status": "approved"}, err
	}
	m, err := core.MemberOf(ctx, q, ev.ID, personID)
	if errors.Is(err, core.ErrNotMember) {
		return nil, nil
	}
	words := map[string]string{core.StatusWaiting: "pending", core.StatusIn: "approved", core.StatusTurnedDown: "rejected"}
	return map[string]string{"role": m.Role, "status": m.Status, "approval_status": words[m.Status]}, err
}

func (h *handler) acceptJoin(w http.ResponseWriter, r *http.Request) error {
	ev, err := eventOfCode(r.Context(), h.a.DB, colJoin, r.PathValue("code"))
	if err != nil {
		return err
	}
	return h.signUp(w, r, ev, byJoin)
}

func (h *handler) acceptJudge(w http.ResponseWriter, r *http.Request) error {
	ev, err := eventOfCode(r.Context(), h.a.DB, colJudge, r.PathValue("code"))
	if err != nil {
		return err
	}
	return h.signUp(w, r, ev, byJudge)
}

func (h *handler) apply(w http.ResponseWriter, r *http.Request) error {
	ev, err := publicEvent(r.Context(), h.a.DB, r.PathValue("slug"))
	if err != nil {
		return err
	}
	return h.signUp(w, r, ev, byApply)
}

// signUp puts the caller in the event: answers checked, the code of conduct
// accepted, then in or waiting. Someone already in it in the same role gets
// their status again.
func (h *handler) signUp(w http.ResponseWriter, r *http.Request, ev core.Event, by way) error {
	c, err := signedIn(r)
	if err != nil {
		return err
	}
	var in struct {
		AcceptCoC   bool              `json:"accept_coc"`
		Answers     map[string]string `json:"answers"`
		DisplayName string            `json:"display_name"` // the name to appear as, when the account has none yet
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if !in.AcceptCoC {
		return errConduct
	}
	ctx := r.Context()
	if name := strings.TrimSpace(in.DisplayName); name != "" {
		if len(name) > 100 {
			return errName
		}
		p, err := h.a.People.Get(ctx, c.ID)
		if err != nil {
			return err
		}
		if p.DisplayName == "" {
			if err := h.a.People.Rename(ctx, c.ID, name); err != nil {
				return err
			}
		}
	}
	status := core.StatusIn
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err = core.LockEvent(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		s, err := signup(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		if err := open(ev, s, by); err != nil {
			return err
		}
		if m, err := core.MemberOf(ctx, tx, ev.ID, c.ID); err == nil {
			if m.Role != by.role {
				return errOtherRole
			}
			status = m.Status
			return nil
		} else if !errors.Is(err, core.ErrNotMember) {
			return err
		}
		answers := []model.SignupAnswer{}
		if by.role == core.Participant {
			var bad *hackevents.ValidationError
			if answers, bad = hackevents.SignupAnswers(s.Questions, in.Answers); bad != nil {
				return refusal(bad)
			}
			if by.public || s.Approval {
				status = core.StatusWaiting
			}
		}
		if err := core.AddMember(ctx, tx, ev, c.ID, by.role, status); err != nil {
			return err
		}
		if err := saveAnswers(ctx, tx, ev.ID, c.ID, answers); err != nil || status != core.StatusWaiting {
			return err
		}
		if err := core.Notify(ctx, tx, ev.ID, c.ID, "signup_waiting", "Your sign-up waits for the organisers. You will hear when they decide."); err != nil {
			return err
		}
		return notifyOrganisers(ctx, tx, ev, "signup_new", c.Email+" signed up and waits for your decision.")
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"event": h.brief(ev), "role": by.role, "status": status})
	return nil
}
