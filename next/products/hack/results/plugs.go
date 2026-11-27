package results

import (
	"context"
	"database/sql"
	"encoding/json"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// results' plugs: the published results (as the public sees them, for the
// event page and the checklist), what the public sees, and PATCH E's
// submissions_public (the same switch as the view's entries_public).
//
// Published.Snapshot is GET E/results' public answer: published,
// published_at, full_ranking, show_totals, then ranking (full) or winners
// (winners only: the places with an overall prize, at least first, and each
// track's winner), track_winners, and peoples_choice when it was on. Each
// row: team_id, team, team_name, rank, tied, tie_decider, total, raw_total,
// normalised_total (totals only when shown), deciding_mode, track, track_rank,
// track_winner, prize.
func init() {
	core.PeoplesChoice.Provide("results", func(ctx context.Context, a *app.App, q db.Q, eventID string) (bool, error) {
		s, err := setupOf(ctx, q, eventID)
		return s.Voting, err
	})
	core.PublishedOf.Provide("results", func(ctx context.Context, a *app.App, q db.Q, eventID string) (core.Published, error) {
		s, err := setupOf(ctx, q, eventID)
		if err != nil || !s.published() {
			return core.Published{}, err
		}
		prizes, err := core.OverallPrizes.Get(ctx, q, eventID)
		if err != nil {
			return core.Published{}, err
		}
		snap, err := json.Marshal(publicView(s, prizes))
		return core.Published{Done: true, At: s.PublishedAt.Time, Snapshot: snap}, err
	})
	core.ResultsShown.Provide("results", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (core.ResultsView, error) {
		s, err := setupOf(ctx, q, eventID)
		return core.ResultsView{FullRanking: s.FullRanking, ShowTotals: s.ShowTotals, EntriesPublic: s.EntriesPublic}, err
	})
	core.SubmissionsPublic.Own("results", nil, func(ctx context.Context, tx *sql.Tx, ev core.Event, on bool) error {
		return setView(ctx, tx, ev.ID, view{EntriesPublic: &on})
	}, func(ctx context.Context, q db.Q, eventID string) (bool, error) {
		s, err := setupOf(ctx, q, eventID)
		return s.EntriesPublic, err
	})
}
