package core

import (
	"context"
	"time"

	"simplehost/core/db"
)

// News is one thing that happened to a person in an event (approved, turned
// down, given more time, site taken down, a message), shown on their event
// home until they open it (card 16).
type News struct {
	ID, Kind, Text string
	At             time.Time
}

// Notify records news for the person in the event. Write it in the same
// transaction as the change it is about.
func Notify(ctx context.Context, q db.Q, eventID, personID, kind, text string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO hack_news (event_id, person_id, kind, text) VALUES ($1, $2, $3, $4)`, eventID, personID, kind, text)
	return err
}

// Unseen is the person's news in the event not opened yet, oldest first.
func Unseen(ctx context.Context, q db.Q, eventID, personID string) ([]News, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, kind, text, created_at FROM hack_news WHERE event_id = $1 AND person_id = $2 AND seen_at IS NULL
		ORDER BY created_at, id`, eventID, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []News{}
	for rows.Next() {
		var n News
		if err := rows.Scan(&n.ID, &n.Kind, &n.Text, &n.At); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// SeeNews marks all the person's news in the event opened.
func SeeNews(ctx context.Context, q db.Q, eventID, personID string) error {
	_, err := q.ExecContext(ctx, `UPDATE hack_news SET seen_at = now() WHERE event_id = $1 AND person_id = $2 AND seen_at IS NULL`, eventID, personID)
	return err
}
