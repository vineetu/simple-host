package core

import (
	"context"
	_ "embed"
	"time"

	"github.com/lib/pq"

	"simplehost/app"
	"simplehost/core/db"
)

// NewsTeam gives a team notice its destination.
var NewsTeam = app.ProductStep{SQL: newsTeamSQL}

//go:embed upgrades/005/schema.sql
var newsTeamSQL string

// RetireTeamNews clears the stored notices replaced by current team state.
var RetireTeamNews = app.ProductStep{SQL: retireTeamNewsSQL}

//go:embed upgrades/006/schema.sql
var retireTeamNewsSQL string

// News is one thing that happened to a person in an event (approved, turned
// down, given more time, site taken down, a message), shown on their event
// home until they open it (card 16).
type News struct {
	ID, Kind, Text, Team string
	At                   time.Time
}

// Notify records news for the person in the event. Write it in the same
// transaction as the change it is about.
func Notify(ctx context.Context, q db.Q, eventID, personID, kind, text string) error {
	return NotifyTeam(ctx, q, eventID, personID, kind, text, "")
}

// NotifyTeam attaches the originating team when the notice opens its thread.
func NotifyTeam(ctx context.Context, q db.Q, eventID, personID, kind, text, teamID string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO hack_news (event_id, person_id, kind, text, team_id) VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid)`, eventID, personID, kind, text, teamID)
	return err
}

// Unseen is the person's news in the event not opened yet, oldest first.
func Unseen(ctx context.Context, q db.Q, eventID, personID string) ([]News, error) {
	rows, err := q.QueryContext(ctx, `SELECT n.id, n.kind, n.text, n.created_at, COALESCE(t.slug, '')
        FROM hack_news n LEFT JOIN hack_teams t ON t.id = n.team_id
        WHERE n.event_id = $1 AND n.person_id = $2 AND n.seen_at IS NULL ORDER BY n.created_at, n.id`, eventID, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []News{}
	for rows.Next() {
		var n News
		if err := rows.Scan(&n.ID, &n.Kind, &n.Text, &n.At, &n.Team); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// SeeNews marks the given notices opened. A nil list opens all news in the event.
func SeeNews(ctx context.Context, q db.Q, eventID, personID string, ids []string) error {
	_, err := q.ExecContext(ctx, `UPDATE hack_news SET seen_at = now() WHERE event_id = $1 AND person_id = $2 AND seen_at IS NULL
		AND ($3::uuid[] IS NULL OR id = ANY($3))`, eventID, personID, pq.Array(ids))
	return err
}
