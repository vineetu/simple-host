package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/lib/pq"

	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// Page is the event's content row: the page's words, its content document,
// its look, its website mode and its icon state. An event with no row has
// the defaults (read).
type Page struct {
	Tagline, About, Rules, Prizes, CocText string
	OverallPrizes                          []string
	Doc                                    Doc
	AccentColor, Theme                     string
	WebsiteMode                            string // builtin or custom
	IconMediaType                          string // "" when the event has no icon
	IconChangedAt                          sql.NullTime
}

// read is the event's content row, or the defaults when it has none.
func read(ctx context.Context, q db.Q, eventID string) (Page, error) {
	p := Page{WebsiteMode: "builtin", OverallPrizes: []string{}, Doc: Doc{Sponsors: []Sponsor{}, FAQ: []FAQ{}, Schedule: []ScheduleItem{}}}
	var prizes, sponsors, faq, schedule []byte
	err := q.QueryRowContext(ctx, `SELECT tagline, about, rules, prizes, overall_prizes, coc_text, sponsors, faq, schedule, accent_color, theme,
		website_mode, icon_media_type, icon_changed_at FROM hack_event_content WHERE event_id = $1`, eventID).Scan(
		&p.Tagline, &p.About, &p.Rules, &p.Prizes, &prizes, &p.CocText, &sponsors, &faq, &schedule, &p.AccentColor, &p.Theme,
		&p.WebsiteMode, &p.IconMediaType, &p.IconChangedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	for _, x := range []struct {
		raw []byte
		v   any
	}{{prizes, &p.OverallPrizes}, {sponsors, &p.Doc.Sponsors}, {faq, &p.Doc.FAQ}, {schedule, &p.Doc.Schedule}} {
		if err := json.Unmarshal(x.raw, x.v); err != nil {
			return p, err
		}
	}
	return p, nil
}

// set stores one column's value on the event's row, making the row when
// there is none.
func set(ctx context.Context, q db.Q, eventID, col string, v any) error {
	return upsert(ctx, q, eventID, []string{col}, []any{v})
}

// upsert sets cols to vals on the event's row, making it when there is none.
func upsert(ctx context.Context, q db.Q, eventID string, cols []string, vals []any) error {
	marks, sets := []string{"$1"}, []string{"updated_at = now()"}
	for i, c := range cols {
		marks = append(marks, "$"+strconv.Itoa(i+2))
		sets = append(sets, c+" = EXCLUDED."+c)
	}
	_, err := q.ExecContext(ctx, `INSERT INTO hack_event_content (event_id, `+strings.Join(cols, ", ")+`) VALUES (`+strings.Join(marks, ", ")+`)
		ON CONFLICT (event_id) DO UPDATE SET `+strings.Join(sets, ", "), append([]any{eventID}, vals...)...)
	return err
}

// saveDoc stores the content document.
func saveDoc(ctx context.Context, q db.Q, eventID string, d Doc) error {
	sponsors, _ := json.Marshal(d.Sponsors)
	faq, _ := json.Marshal(d.FAQ)
	schedule, _ := json.Marshal(d.Schedule)
	return upsert(ctx, q, eventID, []string{"sponsors", "faq", "schedule"}, []any{sponsors, faq, schedule})
}

// setIcon stores the icon (typ "" and body nil clear it).
func setIcon(ctx context.Context, q db.Q, eventID, typ string, body []byte) error {
	return upsert(ctx, q, eventID, []string{"icon_media_type", "icon_bytes", "icon_changed_at"}, []any{typ, body, core.Now()})
}

// icon is the event's icon bytes and type ("" when none).
func icon(ctx context.Context, q db.Q, eventID string) (string, []byte, error) {
	var typ string
	var body []byte
	err := q.QueryRowContext(ctx, `SELECT icon_media_type, icon_bytes FROM hack_event_content WHERE event_id = $1`, eventID).Scan(&typ, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	return typ, body, err
}

// tracks reads the event's tracks in order.
func tracks(ctx context.Context, q db.Q, eventID string) ([]core.Track, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, slug, name, challenge, prize FROM hack_tracks WHERE event_id = $1 ORDER BY position, id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []core.Track{}
	for rows.Next() {
		var t core.Track
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Challenge, &t.Prize); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// replaceTracks makes the event's tracks exactly ts, in order: a track
// whose slug stays keeps its id; one that goes is deleted.
func replaceTracks(ctx context.Context, q db.Q, eventID string, ts []core.Track) error {
	slugs := make([]string, 0, len(ts))
	for i, t := range ts {
		if _, err := q.ExecContext(ctx, `INSERT INTO hack_tracks (event_id, slug, name, challenge, prize, position) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (event_id, slug) DO UPDATE SET name = EXCLUDED.name, challenge = EXCLUDED.challenge, prize = EXCLUDED.prize, position = EXCLUDED.position`,
			eventID, t.Slug, t.Name, t.Challenge, t.Prize, i); err != nil {
			return err
		}
		slugs = append(slugs, t.Slug)
	}
	_, err := q.ExecContext(ctx, `DELETE FROM hack_tracks WHERE event_id = $1 AND NOT (slug = ANY($2))`, eventID, pq.Array(slugs))
	return err
}
