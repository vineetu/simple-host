package people

import (
	"context"
	"database/sql"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/model"
)

// people's plugs: the sign-up facts and the three sign-up settings of
// PATCH E.
func init() {
	core.OrganiserNames.Provide("people", organiserNames)
	core.SignupOf.Provide("people", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (core.Signup, error) {
		return signup(ctx, q, eventID)
	})
	core.Waiting.Provide("people", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (int, error) {
		ms, err := core.Members(ctx, q, eventID, core.Participant)
		n := 0
		for _, m := range ms {
			if m.Status == core.StatusWaiting {
				n++
			}
		}
		return n, err
	})
	core.Answers.Provide("people", func(ctx context.Context, _ *app.App, q db.Q, k core.EventPerson) ([]model.SignupAnswer, error) {
		all, err := answersOf(ctx, q, k.EventID)
		if a := all[k.PersonID]; a != nil || err != nil {
			return a, err
		}
		return []model.SignupAnswer{}, nil
	})
	flag(core.Approval, colApproval, func(s core.Signup) bool { return s.Approval })
	flag(core.AcceptNewPeople, colAccept, func(s core.Signup) bool { return s.AcceptNewPeople })
	flag(core.Listed, colListed, func(s core.Signup) bool { return s.Listed })
}

// flag owns one on/off sign-up setting stored in column.
func flag(s *core.Setting[bool], column string, of func(core.Signup) bool) {
	s.Own("people", nil, func(ctx context.Context, tx *sql.Tx, ev core.Event, v bool) error {
		return set(ctx, tx, ev.ID, column, v)
	}, func(ctx context.Context, q db.Q, eventID string) (bool, error) {
		su, err := signup(ctx, q, eventID)
		return of(su), err
	})
}
