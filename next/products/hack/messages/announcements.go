package messages

// Announcements (card 14): an organiser posts to everyone in the event,
// emails it only when asked (and only to people with email updates on),
// pins one, edits (never emailed again) or deletes. Everyone in the event
// reads them, with an unread mark on their home; the public event page
// shows them through the Announcements fact.

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackevents"
)

var (
	errTitle        = web.Refuse(http.StatusBadRequest, "invalid_title", "Give the announcement a title of at most 120 characters.")
	errBody         = web.Refuse(http.StatusBadRequest, "invalid_body", "Write the announcement, in at most 3000 characters.")
	errAnnouncement = web.Refuse(http.StatusNotFound, "announcement_not_found", "Check the announcement's id in the event's list of announcements.")
)

// announcement is one row of hack_announcements, with the emails sent.
type announcement struct {
	ID, Title, Body string
	Pinned          bool
	CreatedAt       time.Time
	EmailsSent      int
}

func (x announcement) view() map[string]any {
	return map[string]any{"id": x.ID, "title": x.Title, "body": x.Body, "body_html": hackevents.AnnouncementHTML(x.Body),
		"pinned": x.Pinned, "created_at": x.CreatedAt.UTC(), "emails_sent": x.EmailsSent}
}

// list is the event's announcements, the pinned one first, then newest.
func list(ctx context.Context, q db.Q, eventID, id string) ([]announcement, error) {
	rows, err := q.QueryContext(ctx, `SELECT a.id, a.title, a.body, a.pinned, a.created_at,
		(SELECT count(*) FROM hack_deliveries d WHERE d.ref = a.id AND d.sent_at IS NOT NULL)
		FROM hack_announcements a WHERE a.event_id = $1 AND ($2 = '' OR a.id::text = $2)
		ORDER BY a.pinned DESC, a.created_at DESC, a.id DESC`, eventID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []announcement{}
	for rows.Next() {
		var x announcement
		if err := rows.Scan(&x.ID, &x.Title, &x.Body, &x.Pinned, &x.CreatedAt, &x.EmailsSent); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func one(ctx context.Context, q db.Q, eventID, id string) (announcement, error) {
	xs, err := list(ctx, q, eventID, id)
	if err == nil && len(xs) == 0 {
		err = errAnnouncement
	}
	if err != nil {
		return announcement{}, err
	}
	return xs[0], nil
}

// everyone is the ids of everyone in the event: its organisers, and the
// participants and judges who are in.
func everyone(ctx context.Context, q db.Q, eventID string) ([]string, error) {
	out, err := core.Organisers(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	ms, err := core.Members(ctx, q, eventID, "")
	for _, m := range ms {
		if m.In() {
			out = append(out, m.PersonID)
		}
	}
	return out, err
}

// writer is an organiser changing the event's messages: not once it ended.
func (h *handler) writer(r *http.Request) (core.Access, error) {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Organiser)
	if err == nil && x.Event.Ended() {
		err = core.ErrEnded
	}
	return x, err
}

func checkTitle(s *string) error {
	if s != nil {
		*s = strings.TrimSpace(*s)
		if *s == "" || utf8.RuneCountInString(*s) > 120 || strings.ContainsAny(*s, "\r\n") {
			return errTitle
		}
	}
	return nil
}

func checkBody(s *string) error {
	if s != nil {
		*s = strings.TrimSpace(*s)
		if *s == "" || utf8.RuneCountInString(*s) > 3000 {
			return errBody
		}
	}
	return nil
}

// GET E/announcements: everyone in the event.
func (h *handler) announcements(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser, core.Participant, core.Judge)
	if err != nil {
		return err
	}
	xs, err := list(r.Context(), h.a.DB, x.Event.ID, "")
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(xs))
	for _, a := range xs {
		out = append(out, a.view())
	}
	web.JSON(w, http.StatusOK, map[string]any{"announcements": out})
	return nil
}

// POST E/announcements: post to everyone, and email it when asked.
func (h *handler) post(w http.ResponseWriter, r *http.Request) error {
	x, err := h.writer(r)
	if err != nil {
		return err
	}
	var in struct {
		Title, Body string
		Email       bool `json:"email_participants"`
		Pinned      bool
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	if err := firstOf(checkTitle(&in.Title), checkBody(&in.Body)); err != nil {
		return err
	}
	ctx := r.Context()
	var made announcement
	queued, copied := 0, false
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if in.Pinned {
			if _, err := tx.ExecContext(ctx, `UPDATE hack_announcements SET pinned = false WHERE event_id = $1 AND pinned`, x.Event.ID); err != nil {
				return err
			}
		}
		var id string
		if err := tx.QueryRowContext(ctx, `INSERT INTO hack_announcements (event_id, title, body, pinned) VALUES ($1, $2, $3, $4) RETURNING id`,
			x.Event.ID, in.Title, in.Body, in.Pinned).Scan(&id); err != nil {
			return err
		}
		people, err := everyone(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		for _, p := range people {
			if p == x.PersonID {
				copied = in.Email
				continue
			}
			if err := core.Notify(ctx, tx, x.Event.ID, p, "announcement", "New announcement: "+in.Title); err != nil {
				return err
			}
		}
		if in.Email {
			if queued, err = queue(ctx, h.a, tx, x.Event, people, announcementMail(h.a, x.Event, id, in.Title, in.Body)); err != nil {
				return err
			}
			if copied {
				copied, err = core.EmailUpdates.Get(ctx, h.a, tx, x.PersonID)
				if err != nil {
					return err
				}
			}
		}
		made, err = one(ctx, tx, x.Event.ID, id)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, map[string]any{"announcement": made.view(), "emails_queued": queued, "organiser_copied": copied})
	return nil
}

func firstOf(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// POST E/announcements/preview: the announcement as it will show.
func (h *handler) preview(w http.ResponseWriter, r *http.Request) error {
	if _, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser); err != nil {
		return err
	}
	var in struct{ Body string }
	if err := web.Read(r, &in); err != nil {
		return err
	}
	if err := checkBody(&in.Body); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"body_html": hackevents.AnnouncementHTML(in.Body)})
	return nil
}

// PUT E/announcements/{id}: change the title, the text or the pin. It is
// not emailed again.
func (h *handler) edit(w http.ResponseWriter, r *http.Request) error {
	x, err := h.writer(r)
	if err != nil {
		return err
	}
	var in struct {
		Title, Body *string
		Pinned      *bool
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	if err := firstOf(checkTitle(in.Title), checkBody(in.Body)); err != nil {
		return err
	}
	ctx := r.Context()
	var after announcement
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		before, err := one(ctx, tx, x.Event.ID, r.PathValue("id"))
		if err != nil {
			return err
		}
		if in.Pinned != nil && *in.Pinned {
			if _, err := tx.ExecContext(ctx, `UPDATE hack_announcements SET pinned = false WHERE event_id = $1 AND pinned AND id <> $2`, x.Event.ID, before.ID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE hack_announcements SET title = COALESCE($2, title), body = COALESCE($3, body), pinned = COALESCE($4, pinned)
			WHERE id = $1`, before.ID, in.Title, in.Body, in.Pinned); err != nil {
			return err
		}
		after, err = one(ctx, tx, x.Event.ID, before.ID)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"announcement": after.view()})
	return nil
}

// DELETE E/announcements/{id}: its emails not sent yet go with it.
func (h *handler) remove(w http.ResponseWriter, r *http.Request) error {
	x, err := h.writer(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		a, err := one(ctx, tx, x.Event.ID, r.PathValue("id"))
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM hack_deliveries WHERE ref = $1 AND sent_at IS NULL`, a.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM hack_announcements WHERE id = $1`, a.ID)
		return err
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"deleted": true})
	return nil
}
