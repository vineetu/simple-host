package results

// What results needs from judging and entries that core/plugs.go does not
// declare yet (reported to the orchestrator, HK3 4A): the judges' comments
// for each team (card 13), every judge's points per criterion (card 17's
// results sheet), and a team's screenshot (card 17's zip). Until those
// facts exist, these answer nothing: no comments, no judge lines, no
// screenshot. Branch hk3-4a-plugs adds the facts and fills these from them.

import (
	"context"

	"simplehost/app"
	"simplehost/core/db"
)

// judgePoints is one judge's points by criterion id for one team.
type judgePoints struct {
	JudgeID, TeamID string
	Points          map[string]int
}

// commentsOf is the judges' comments that count, by team id.
func commentsOf(ctx context.Context, a *app.App, q db.Q, eventID string) (map[string][]string, error) {
	return map[string][]string{}, nil
}

// pointsOf is every counting score's points.
func pointsOf(ctx context.Context, a *app.App, q db.Q, eventID string) ([]judgePoints, error) {
	return nil, nil
}

// screenshotOf is the team's screenshot and its type (nil when none).
func screenshotOf(ctx context.Context, a *app.App, q db.Q, teamID string) ([]byte, string, error) {
	return nil, "", nil
}
