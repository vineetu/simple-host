package entries

import (
	"context"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
)

// entries' facts: a team's entry, every entry's status, the teams judges
// score, and every card.
func init() {
	core.EntryRules.Provide("entries", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (map[string]string, error) {
		return rulesOf(ctx, q, eventID)
	})
	core.EntryOf.Provide("entries", func(ctx context.Context, a *app.App, q db.Q, teamID string) (core.Entry, error) {
		t, err := core.TeamByID(ctx, q, teamID)
		if err != nil {
			return core.Entry{}, err
		}
		ev, err := core.EventByID(ctx, q, t.EventID)
		if err != nil {
			return core.Entry{}, err
		}
		_, s, err := teamState(ctx, a, q, ev, t)
		return s.fact(), err
	})
	core.EntryStatuses.Provide("entries", func(ctx context.Context, a *app.App, q db.Q, eventID string) (map[string]string, error) {
		states, err := statesOf(ctx, a, q, eventID)
		out := map[string]string{}
		for _, s := range states {
			out[s.Team.ID] = s.Status
		}
		return out, err
	})
	// Judgeable: past the team's deadline (or Judging on) and not excluded.
	core.Judgeable.Provide("entries", func(ctx context.Context, a *app.App, q db.Q, eventID string) ([]string, error) {
		states, err := statesOf(ctx, a, q, eventID)
		out := []string{}
		for _, s := range states {
			if hackentries.Judgeable(s.Team.PastDeadline(s.ev, core.Now()), s.Excluded) {
				out = append(out, s.Team.ID)
			}
		}
		return out, err
	})
	core.Screenshot.Provide("entries", func(ctx context.Context, _ *app.App, q db.Q, teamID string) (core.Shot, error) {
		data, mime, err := shotOf(ctx, q, teamID)
		return core.Shot{Data: data, Type: mime}, err
	})
	core.Cards.Provide("entries", func(ctx context.Context, a *app.App, q db.Q, eventID string) ([]core.Entry, error) {
		states, err := statesOf(ctx, a, q, eventID)
		out := []core.Entry{}
		for _, s := range states {
			out = append(out, s.fact())
		}
		return out, err
	})
}

func statesOf(ctx context.Context, a *app.App, q db.Q, eventID string) ([]state, error) {
	ev, err := core.EventByID(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	_, states, err := all(ctx, a, q, ev)
	return states, err
}
