package judging

import (
	"context"
	"database/sql"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/model"
)

// judging's plugs: the rubric, the live standings (results' input), a
// judge's work, the event's progress, when judging closes, whether judging
// is ready, and PATCH E's judging_ends_at. Judging needs no StageChanged
// subscriber: scoring is open in Judging and locked from Results on, read
// from the stage itself.
func init() {
	core.Rubric.Provide("judging", func(ctx context.Context, _ *app.App, q db.Q, eventID string) ([]model.RubricCriterion, error) {
		return rubricOf(ctx, q, eventID)
	})
	core.Standings.Provide("judging", func(ctx context.Context, a *app.App, q db.Q, eventID string) ([]core.Standing, error) {
		w, err := loadByID(ctx, a, q, eventID)
		if err != nil {
			return nil, err
		}
		tracks, err := core.Tracks.Get(ctx, a, q, eventID)
		if err != nil {
			return nil, err
		}
		return w.standings(tracks), nil
	})
	core.Scores.Provide("judging", func(ctx context.Context, a *app.App, q db.Q, eventID string) ([]core.Score, error) {
		w, err := loadByID(ctx, a, q, eventID)
		if err != nil {
			return nil, err
		}
		out := []core.Score{}
		for _, s := range w.scores {
			if w.counts(s.JudgeID, s.TeamID) {
				out = append(out, core.Score{JudgeID: s.JudgeID, TeamID: s.TeamID, Points: s.Points, Comment: s.Comment})
			}
		}
		return out, nil
	})
	core.JudgeWorkOf.Provide("judging", func(ctx context.Context, a *app.App, q db.Q, p core.EventPerson) (core.JudgeWork, error) {
		w, err := loadByID(ctx, a, q, p.EventID)
		if err != nil {
			return core.JudgeWork{}, err
		}
		return w.work(p.PersonID), nil
	})
	core.JudgingProgress.Provide("judging", func(ctx context.Context, a *app.App, q db.Q, eventID string) (core.Progress, error) {
		w, err := loadByID(ctx, a, q, eventID)
		if err != nil {
			return core.Progress{}, err
		}
		return w.progress(), nil
	})
	core.JudgingClosesAt.Provide("judging", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (sql.NullTime, error) {
		s, err := settingsOf(ctx, q, eventID)
		return s.ClosesAt, err
	})
	core.JudgingReady.Provide("judging", func(ctx context.Context, a *app.App, q db.Q, eventID string) (bool, error) {
		w, err := loadByID(ctx, a, q, eventID)
		if err != nil {
			return false, err
		}
		return len(w.rubric) > 0 && len(w.judges) > 0, nil
	})
	core.JudgingCloses.Own("judging", nil, func(ctx context.Context, tx *sql.Tx, ev core.Event, at *time.Time) error {
		return setClosesAt(ctx, tx, ev.ID, at)
	}, func(ctx context.Context, q db.Q, eventID string) (*time.Time, error) {
		s, err := settingsOf(ctx, q, eventID)
		if err != nil || !s.ClosesAt.Valid {
			return nil, err
		}
		return &s.ClosesAt.Time, nil
	})
}

func loadByID(ctx context.Context, a *app.App, q db.Q, eventID string) (*world, error) {
	ev, err := core.EventByID(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	return load(ctx, a, q, ev)
}
