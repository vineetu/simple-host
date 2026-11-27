package teams

// Fill teams (card 4): the organiser places people marked looking, never
// anyone already on a team. Teams with room are topped up to the size;
// then, before the event's deadline, new teams of the size are made. It
// previews by default and applies when asked.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// placement is one team of a fill plan.
type placement struct {
	Team    string    `json:"team"`
	Name    string    `json:"name"`
	New     bool      `json:"new"`
	Members []someone `json:"members"`
}

// skipped is a team with room the plan passed over because it is locked.
type skipped struct {
	Team   string `json:"team"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

func (h *handler) fill(w http.ResponseWriter, r *http.Request) error {
	x, err := h.organiser(r)
	if err != nil {
		return err
	}
	var in struct {
		Apply bool `json:"apply"`
		Size  *int `json:"size"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var plan []placement
	var skip []skipped
	size := 0
	err = h.tx(ctx, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if !forming(ev) {
			return errStage
		}
		rule, err := rules(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		size = min(4, rule.MaxTeamSize)
		if in.Size != nil {
			size = *in.Size
		}
		if size < 1 || size > rule.MaxTeamSize {
			return web.Refuse(http.StatusBadRequest, "bad_size", fmt.Sprintf("Pick a team size from 1 to %d.", rule.MaxTeamSize))
		}
		if plan, skip, err = h.plan(ctx, tx, ev, size); err != nil || !in.Apply {
			return err
		}
		return h.applyPlan(ctx, tx, ev, plan)
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"plan": plan, "skipped": skip, "applied": in.Apply, "size": size})
	return nil
}

// plan is who goes where: the people looking, first marked first.
func (h *handler) plan(ctx context.Context, tx *sql.Tx, ev core.Event, size int) ([]placement, []skipped, error) {
	rows, err := requests(ctx, tx, ev.ID)
	if err != nil {
		return nil, nil, err
	}
	var people []someone
	for _, rq := range rows {
		if rq.Kind != kindLooking {
			continue
		}
		if err := onNoTeam(ctx, tx, ev, rq.PersonID); err != nil {
			continue // on a team already: never moved
		}
		s, err := h.someone(ctx, rq.PersonID, true)
		if err != nil {
			return nil, nil, err
		}
		people = append(people, s)
	}
	take := func(n int) []someone {
		n = min(n, len(people))
		out := append([]someone{}, people[:n]...)
		people = people[n:]
		return out
	}
	ts, err := core.Teams(ctx, tx, ev.ID)
	if err != nil {
		return nil, nil, err
	}
	plan, skip := []placement{}, []skipped{}
	names := map[string]bool{}
	for _, t := range ts {
		names[t.Name], names[t.Slug] = true, true
		ids, err := core.TeamMembers(ctx, tx, t.ID)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case len(ids) >= size || len(people) == 0 || t.PastDeadline(ev, core.Now()):
		case t.Locked:
			skip = append(skip, skipped{Team: t.Slug, Name: t.Name, Reason: "locked"})
		default:
			plan = append(plan, placement{Team: t.Slug, Name: t.Name, Members: take(size - len(ids))})
		}
	}
	if ev.Deadline.Valid && !core.Now().Before(ev.Deadline.Time) {
		return plan, skip, nil
	}
	for n := 1; len(people) > 0; n++ {
		name, slug := fmt.Sprintf("Team %d", n), fmt.Sprintf("team-%d", n)
		if !names[name] && !names[slug] {
			plan = append(plan, placement{Team: slug, Name: name, New: true, Members: take(size)})
		}
	}
	return plan, skip, nil
}

func (h *handler) applyPlan(ctx context.Context, tx *sql.Tx, ev core.Event, plan []placement) error {
	for _, p := range plan {
		t, err := core.TeamBySlug(ctx, tx, ev.ID, p.Team)
		if p.New {
			t, err = core.CreateTeam(ctx, h.a, tx, ev, core.NewTeam{Slug: p.Team, Name: p.Name})
		}
		if err != nil {
			return err
		}
		for _, m := range p.Members {
			if err := core.JoinTeam(ctx, h.a, tx, t, m.UserID, true); err != nil {
				return err
			}
		}
	}
	return nil
}
