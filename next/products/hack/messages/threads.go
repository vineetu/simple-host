package messages

// The team <-> organisers channel (card 15): one thread per team, shared by
// the whole team and every organiser. A teammate writes to the organisers;
// an organiser writes to one team or the same note to several. A new
// message shows on the other side's home and is emailed to them. Not a
// chat product: no member-to-member or team-to-team messages, no files.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/limits"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// sends is the flood guard: one person's team messages in an hour.
var sends = limits.Limit{Name: "hack_team_messages", N: 30, Per: time.Hour,
	Fix: "You sent many messages in the last hour. Wait a while, or post an announcement to reach everyone."}

var (
	errText   = web.Refuse(http.StatusBadRequest, "invalid_text", "Write the message, in at most 1000 characters.")
	errTeams  = web.Refuse(http.StatusBadRequest, "invalid_team", "Send team_ids: 1 to 25 different ids of this event's teams.")
	errNoTeam = web.Refuse(http.StatusNotFound, "no_team", "Join or start a team first. Your team's thread with the organisers comes with it.")
)

// message is one message of a team's thread.
type message struct {
	ID, TeamID, Body, Sender string
	FromTeam                 bool
	CreatedAt                time.Time
}

func (m message) view() map[string]any {
	return map[string]any{"id": m.ID, "text": m.Body, "sender_name": m.Sender, "from_team": m.FromTeam, "created_at": m.CreatedAt.UTC()}
}

func checkText(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > 1000 {
		return "", errText
	}
	return s, nil
}

func addMessage(ctx context.Context, tx *sql.Tx, ev core.Event, t core.Team, sender, body string, fromTeam bool) (message, error) {
	m := message{TeamID: t.ID, Body: body, FromTeam: fromTeam}
	err := tx.QueryRowContext(ctx, `INSERT INTO hack_team_messages (event_id, team_id, sender_id, body, from_team) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`, ev.ID, t.ID, sender, body, fromTeam).Scan(&m.ID, &m.CreatedAt)
	return m, err
}

// thread is the team's thread, newest first, each with its sender's name
// now ("" once the account is gone).
func thread(ctx context.Context, a *app.App, q db.Q, teamID string) ([]map[string]any, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, team_id, COALESCE(sender_id::text, ''), body, from_team, created_at
		FROM hack_team_messages WHERE team_id = $1 ORDER BY created_at DESC, id DESC`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ms []message
	for rows.Next() {
		var m message
		if err := rows.Scan(&m.ID, &m.TeamID, &m.Sender, &m.Body, &m.FromTeam, &m.CreatedAt); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	names := map[string]string{"": ""}
	out := make([]map[string]any, 0, len(ms))
	for _, m := range ms {
		name, ok := names[m.Sender]
		if !ok {
			name = displayName(ctx, a, m.Sender)
			names[m.Sender] = name
		}
		m.Sender = name
		out = append(out, m.view())
	}
	return out, nil
}

// displayName is the person's name now ("" when they are gone).
func displayName(ctx context.Context, a *app.App, id string) string {
	p, err := a.People.Get(ctx, id)
	if err != nil {
		return ""
	}
	return p.DisplayName
}

// POST E/team-messages: an organiser writes to 1 to 25 teams; each lands in
// that team's thread only.
func (h *handler) messageTeams(w http.ResponseWriter, r *http.Request) error {
	x, err := h.writer(r)
	if err != nil {
		return err
	}
	var in struct {
		TeamIDs []string `json:"team_ids"`
		Text    string
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	text, err := checkText(in.Text)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, id := range in.TeamIDs {
		if seen[id] {
			return errTeams
		}
		seen[id] = true
	}
	if len(in.TeamIDs) < 1 || len(in.TeamIDs) > 25 {
		return errTeams
	}
	if err := limits.Allow(r, sends, ""); err != nil {
		return err
	}
	ctx := r.Context()
	sender := displayName(ctx, h.a, x.PersonID)
	out := []map[string]any{}
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		for _, id := range in.TeamIDs {
			t, err := core.TeamByID(ctx, tx, id)
			if errors.Is(err, core.ErrTeamNotFound) || err == nil && t.EventID != x.Event.ID {
				return errTeams
			}
			if err != nil {
				return err
			}
			m, err := addMessage(ctx, tx, x.Event, t, x.PersonID, text, false)
			if err != nil {
				return err
			}
			members, err := core.TeamMembers(ctx, tx, t.ID)
			if err != nil {
				return err
			}
			for _, p := range members {
				if err := core.Notify(ctx, tx, x.Event.ID, p, "team_message", "The organisers wrote to your team."); err != nil {
					return err
				}
			}
			if _, err := queue(ctx, h.a, tx, x.Event, members, toTeamMail(h.a, x.Event, t, text)); err != nil {
				return err
			}
			m.Sender = sender
			v := m.view()
			v["team_id"], v["team_name"], v["recipients"] = t.ID, t.Name, len(members)
			out = append(out, v)
		}
		return nil
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, map[string]any{"messages": out, "sent": len(out)})
	return nil
}

// GET E/teams/{team}/messages: a team's thread, for organisers.
func (h *handler) teamThread(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return err
	}
	ctx := r.Context()
	t, err := core.TeamBySlug(ctx, h.a.DB, x.Event.ID, strings.TrimSpace(r.PathValue("team")))
	if err != nil {
		return err
	}
	ms, err := thread(ctx, h.a, h.a.DB, t.ID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"messages": ms})
	return nil
}

// GET E/team/messages: my team's thread (empty without a team).
func (h *handler) myThread(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Participant)
	if err != nil {
		return err
	}
	ctx := r.Context()
	ms := []map[string]any{}
	t, err := core.TeamOf(ctx, h.a.DB, x.Event.ID, x.PersonID)
	switch {
	case err == nil:
		ms, err = thread(ctx, h.a, h.a.DB, t.ID)
	case errors.Is(err, core.ErrTeamNotFound):
		err = nil
	}
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"messages": ms})
	return nil
}

// POST E/team/messages: a teammate writes to the organisers; every
// organiser is told.
func (h *handler) messageOrganisers(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), true, core.Participant)
	if err == nil && x.Event.Ended() {
		err = core.ErrEnded
	}
	if err != nil {
		return err
	}
	var in struct{ Text string }
	if err := web.Read(r, &in); err != nil {
		return err
	}
	text, err := checkText(in.Text)
	if err != nil {
		return err
	}
	ctx := r.Context()
	t, err := core.TeamOf(ctx, h.a.DB, x.Event.ID, x.PersonID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return errNoTeam
	}
	if err != nil {
		return err
	}
	if err := limits.Allow(r, sends, ""); err != nil {
		return err
	}
	var m message
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		if m, err = addMessage(ctx, tx, x.Event, t, x.PersonID, text, true); err != nil {
			return err
		}
		orgs, err := core.Organisers(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		for _, p := range orgs {
			if err := core.NotifyTeam(ctx, tx, x.Event.ID, p, "team_message", t.Name+" wrote to the organisers.", t.ID); err != nil {
				return err
			}
		}
		_, err = queue(ctx, h.a, tx, x.Event, orgs, toOrganisersMail(h.a, x.Event, t, text))
		return err
	})
	if err != nil {
		return err
	}
	m.Sender = displayName(ctx, h.a, x.PersonID)
	web.JSON(w, http.StatusCreated, map[string]any{"message": m.view(), "sent": 1})
	return nil
}

// POST E/notices/seen: the caller opened their news in the event.
func (h *handler) seen(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false)
	if err != nil {
		return err
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if r.ContentLength != 0 {
		if err := web.Read(r, &in); err != nil {
			return err
		}
	}
	if err := core.SeeNews(r.Context(), h.a.DB, x.Event.ID, x.PersonID, in.IDs); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"cleared": true})
	return nil
}

// GET E/reminders: whether the event sends its fixed reminders.
func (h *handler) reminders(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return err
	}
	on, err := remindersOn(r.Context(), h.a.DB, x.Event.ID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, remindersView(on))
	return nil
}

// PUT E/reminders: {"on": true|false}.
func (h *handler) setReminders(w http.ResponseWriter, r *http.Request) error {
	x, err := h.writer(r)
	if err != nil {
		return err
	}
	var in struct{ On *bool }
	if err := web.Read(r, &in); err != nil {
		return err
	}
	if in.On == nil {
		return web.Refuse(http.StatusBadRequest, "invalid_reminders", `Send {"on": true} to send the reminders, or {"on": false} to stop them.`)
	}
	if _, err := h.a.DB.ExecContext(r.Context(), `INSERT INTO hack_messaging (event_id, reminders) VALUES ($1, $2)
		ON CONFLICT (event_id) DO UPDATE SET reminders = EXCLUDED.reminders`, x.Event.ID, *in.On); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, remindersView(*in.On))
	return nil
}

func remindersView(on bool) map[string]any {
	return map[string]any{"on": on}
}
