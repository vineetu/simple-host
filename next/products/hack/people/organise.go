package people

// The organisers' side of sign-up: settings and links, Find a hackathon,
// the people and their answers, decisions and removal.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
	"simplehost/products/hack/core/rules/model"
)

// registrationView is the sign-up settings with the two links.
func (h *handler) registrationView(s core.Signup) map[string]any {
	return map[string]any{"questions": s.Questions, "approval_required": s.Approval, "applications_open": s.AcceptNewPeople,
		"listed": s.Listed, "join_code": s.JoinCode, "join_url": core.JoinURL(h.a, s.JoinCode),
		"judge_code": s.JudgeCode, "judge_url": core.JudgeURL(h.a, s.JudgeCode)}
}

func (h *handler) registration(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false)
	if err != nil {
		return err
	}
	s, err := signup(r.Context(), h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, h.registrationView(s))
	return nil
}

// setRegistration sets the questions, the approval switch and "Accept new
// people"; a field left out stays as it is.
func (h *handler) setRegistration(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Questions *[]model.SignupQuestion `json:"questions"`
		Approval  *bool                   `json:"approval_required"`
		Accept    *bool                   `json:"applications_open"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var s core.Signup
	err = h.tx(ctx, func(tx *sql.Tx) error {
		if in.Questions != nil {
			qs, bad := hackevents.Questions(*in.Questions)
			if bad != nil {
				return refusal(bad)
			}
			raw, err := json.Marshal(qs)
			if err == nil {
				err = set(ctx, tx, x.Event.ID, colQuestions, string(raw))
			}
			if err != nil {
				return err
			}
		}
		if in.Approval != nil {
			if err := set(ctx, tx, x.Event.ID, colApproval, *in.Approval); err != nil {
				return err
			}
		}
		if in.Accept != nil {
			if err := set(ctx, tx, x.Event.ID, colAccept, *in.Accept); err != nil {
				return err
			}
		}
		s, err = signup(ctx, tx, x.Event.ID)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, h.registrationView(s))
	return nil
}

// setListed shows the event in Find a hackathon, which also opens its
// public sign-up, or hides it.
func (h *handler) setListed(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Listed *bool `json:"listed"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if in.Listed == nil {
		return web.Refuse(http.StatusBadRequest, "listed_missing", "Send listed: true or false.")
	}
	if err := set(r.Context(), h.a.DB, x.Event.ID, colListed, *in.Listed); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"listed": *in.Listed})
	return nil
}

// directory is Find a hackathon: the listed events past Draft and not
// ended or taken down, soonest first, each with whether it takes sign-ups now.
func (h *handler) directory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ids, err := listedEvents(ctx, h.a.DB)
	if err != nil {
		return err
	}
	out := []map[string]any{}
	for _, id := range ids {
		ev, err := core.EventByID(ctx, h.a.DB, id)
		if err != nil {
			return err
		}
		if ev.Stage == core.Draft || ev.Ended() || ev.TakenDown() {
			continue
		}
		s, err := signup(ctx, h.a.DB, id)
		if err != nil {
			return err
		}
		e := h.brief(ev)
		e["open"] = open(ev, s, byApply) == nil
		out = append(out, e)
	}
	web.JSON(w, http.StatusOK, map[string]any{"events": out})
	return nil
}

// member is a participant or judge as the organisers see them.
type member struct {
	person
	Role     string               `json:"role"`
	Status   string               `json:"status"`
	JoinedAt time.Time            `json:"joined_at"`
	Answers  []model.SignupAnswer `json:"answers"`
}

// members is the event's participants and judges (only the waiting ones,
// when waiting), with their answers.
func (h *handler) members(r *http.Request, eventID string, waiting bool) ([]member, error) {
	ctx := r.Context()
	ms, err := core.Members(ctx, h.a.DB, eventID, "")
	if err != nil {
		return nil, err
	}
	answers, err := answersOf(ctx, h.a.DB, eventID)
	if err != nil {
		return nil, err
	}
	out := []member{}
	for _, m := range ms {
		if waiting && m.Status != core.StatusWaiting {
			continue
		}
		p, err := h.person(ctx, m.PersonID)
		if err != nil {
			return nil, err
		}
		a := answers[m.PersonID]
		if a == nil {
			a = []model.SignupAnswer{}
		}
		out = append(out, member{person: p, Role: m.Role, Status: m.Status, JoinedAt: m.JoinedAt, Answers: a})
	}
	return out, nil
}

func (h *handler) applications(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false)
	if err != nil {
		return err
	}
	ms, err := h.members(r, x.Event.ID, true)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"applications": ms})
	return nil
}

// people is the organisers, and the participants and judges with their
// answers and status (waiting ones included).
func (h *handler) people(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, false)
	if err != nil {
		return err
	}
	ms, err := h.members(r, x.Event.ID, false)
	if err != nil {
		return err
	}
	ids, err := core.Organisers(r.Context(), h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	orgs := []person{}
	for _, id := range ids {
		p, err := h.person(r.Context(), id)
		if err != nil {
			return err
		}
		orgs = append(orgs, p)
	}
	web.JSON(w, http.StatusOK, map[string]any{"organisers": orgs, "people": ms})
	return nil
}

var errNotWaiting = web.Refuse(http.StatusConflict, "not_waiting", "Only a participant who waits can be let in or turned down.")

// decide lets a waiting participant in or turns them down. They hear it on
// their home, and by email (messages, on ApplicationDecided).
func (h *handler) decide(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	var in struct {
		Decision string `json:"decision"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	approved := in.Decision == "approved"
	if !approved && in.Decision != "rejected" {
		return web.Refuse(http.StatusBadRequest, "bad_decision", "Send decision: approved or rejected.")
	}
	ctx, user := r.Context(), r.PathValue("user")
	status := core.StatusTurnedDown
	if approved {
		status = core.StatusIn
	}
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		m, err := core.MemberOf(ctx, tx, ev.ID, user)
		if errors.Is(err, core.ErrNotMember) || err == nil && (m.Role != core.Participant || m.Status != core.StatusWaiting) {
			return errNotWaiting
		}
		if err == nil {
			err = core.UpdateMember(ctx, tx, ev.ID, user, status)
		}
		if err == nil {
			err = decided(ctx, tx, ev.ID, user, x.PersonID)
		}
		if err != nil {
			return err
		}
		news := "You are in " + ev.Name + "."
		if !approved {
			news = "The organisers of " + ev.Name + " turned down your sign-up."
		}
		if err := core.Notify(ctx, tx, ev.ID, user, "signup_decided", news); err != nil {
			return err
		}
		return core.ApplicationDecided.Emit(ctx, h.a, tx, core.Decision{Event: ev, PersonID: user, Approved: approved})
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]string{"user_id": user, "status": status})
	return nil
}

// remove takes a participant or judge out of the event (an organiser is
// removed as one, below). A judge's scores keep counting (R5).
func (h *handler) remove(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		return core.RemoveMember(ctx, h.a, tx, ev, r.PathValue("user"))
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"removed": true})
	return nil
}

// newCode makes a new join or judge link; the old one stops working.
func (h *handler) newCode(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r, true)
	if err != nil {
		return err
	}
	kind, column, link := r.PathValue("kind"), colJoin, core.JoinURL
	switch kind {
	case "join":
	case "judge":
		column, link = colJudge, core.JudgeURL
	default:
		return web.Refuse(http.StatusBadRequest, "bad_kind", "Ask for a join or a judge link.")
	}
	code := core.NewLinkCode()
	if err := set(r.Context(), h.a.DB, x.Event.ID, column, code); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]string{"kind": kind, "code": code, "url": link(h.a, code)})
	return nil
}
