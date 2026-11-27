package results

// What results reads from judging and entries for a team's comments, the
// results sheet and the entries zip.

import (
	"context"
	"strings"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// judgePoints is one judge's points by criterion id for one team.
type judgePoints struct {
	JudgeID, TeamID string
	Points          map[string]int
}

// commentsOf is the judges' comments that count, by team id, without names.
func commentsOf(ctx context.Context, a *app.App, q db.Q, eventID string) (map[string][]string, error) {
	scores, err := core.Scores.Get(ctx, a, q, eventID)
	out := map[string][]string{}
	for _, s := range scores {
		if c := strings.TrimSpace(s.Comment); c != "" {
			out[s.TeamID] = append(out[s.TeamID], c)
		}
	}
	return out, err
}

// pointsOf is every counting score's points.
func pointsOf(ctx context.Context, a *app.App, q db.Q, eventID string) ([]judgePoints, error) {
	scores, err := core.Scores.Get(ctx, a, q, eventID)
	var out []judgePoints
	for _, s := range scores {
		out = append(out, judgePoints{JudgeID: s.JudgeID, TeamID: s.TeamID, Points: s.Points})
	}
	return out, err
}

// screenshotOf is the team's screenshot and its type (nil when none).
func screenshotOf(ctx context.Context, a *app.App, q db.Q, teamID string) ([]byte, string, error) {
	s, err := core.Screenshot.Get(ctx, a, q, teamID)
	return s.Data, s.Type, err
}
