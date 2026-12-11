// Package account is Simple Hack's thin layer over the platform's account
// (HK3 SPEC b1 account, card 21): sign-in, sessions, keys, connected apps and
// download my data are the platform's own routes, as they are. Hack adds the
// email-updates switch (GET, PATCH /v1/hack/preferences) and its own
// DELETE /v1/me: refused while the person is the only organiser of an event
// that has not ended; otherwise the person leaves every event and team
// (a team past its deadline is kept, with its site), then the platform
// erases the account.
package account

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/lib/pq"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/ops/erase"
	"simplehost/products/hack/core"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

// Mount mounts the preferences and the account delete.
func Mount(a *app.App, r *core.Router) {
	r.Handle("account", "GET /v1/hack/preferences", func(w http.ResponseWriter, req *http.Request) error {
		c, err := signedIn(req)
		if err != nil {
			return err
		}
		return answer(w, req.Context(), a.DB, c.ID)
	})
	r.Handle("account", "PATCH /v1/hack/preferences", func(w http.ResponseWriter, req *http.Request) error {
		c, err := signedIn(req)
		if err != nil {
			return err
		}
		var in struct {
			EmailUpdates *bool `json:"email_updates"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, req.Body, 4<<10)).Decode(&in) != nil || in.EmailUpdates == nil {
			return errPreferences
		}
		if _, err := a.DB.ExecContext(req.Context(), `INSERT INTO hack_preferences (person_id, email_updates) VALUES ($1, $2)
			ON CONFLICT (person_id) DO UPDATE SET email_updates = EXCLUDED.email_updates`, c.ID, *in.EmailUpdates); err != nil {
			return err
		}
		return answer(w, req.Context(), a.DB, c.ID)
	})
	r.Handle("account", "DELETE /v1/me", func(w http.ResponseWriter, req *http.Request) error { return deleteMe(a, w, req) })
}

var (
	errPreferences   = web.Refuse(http.StatusBadRequest, "bad_json", `Send {"email_updates": true} or {"email_updates": false}.`)
	errOnlyOrganiser = web.Refuse(http.StatusConflict, "only_organiser",
		"You are the only organiser of an event that has not ended: add another organiser, or end the event, then delete your account.")
)

func signedIn(r *http.Request) (web.Caller, error) {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return c, core.ErrSignIn
	}
	return c, nil
}

// emailRecipients keeps people with no preference row or with updates on.
func emailRecipients(ctx context.Context, q db.Q, people []string) ([]string, error) {
	var recipients []string
	err := q.QueryRowContext(ctx, `SELECT ARRAY(
		SELECT person_id FROM unnest($1::uuid[]) AS audience(person_id)
		WHERE NOT EXISTS (SELECT 1 FROM hack_preferences p WHERE p.person_id = audience.person_id AND NOT p.email_updates)
	)`, pq.Array(people)).Scan(pq.Array(&recipients))
	return recipients, err
}

func answer(w http.ResponseWriter, ctx context.Context, q db.Q, personID string) error {
	recipients, err := emailRecipients(ctx, q, []string{personID})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"email_updates": len(recipients) > 0})
	return nil
}

// deleteMe is DELETE /v1/me (the platform's delete_account tool replays it).
func deleteMe(a *app.App, w http.ResponseWriter, req *http.Request) error {
	c, err := signedIn(req)
	if err != nil {
		return err
	}
	ctx := req.Context()
	var gone erase.Erased
	err = core.InTx(ctx, a, func(tx *sql.Tx) error {
		events, err := core.EventsOf(ctx, a, tx, c.ID)
		if err != nil {
			return err
		}
		// Every refusal first, so nothing changes when one applies.
		for _, ev := range events {
			if sole, err := soleOrganiser(ctx, tx, ev, c.ID); err != nil {
				return err
			} else if sole && !ev.Ended() {
				return errOnlyOrganiser
			}
		}
		for _, ev := range events {
			if err := leave(ctx, a, tx, ev, c.ID); err != nil {
				return err
			}
		}
		gone, err = erase.Person(ctx, tx, c.ID)
		return err
	})
	if err != nil {
		return err
	}
	gone.Done(a)
	access.SetCookie(w, req, "sh_session", "", 0)
	web.JSON(w, http.StatusOK, map[string]any{"deleted": true, "sites": len(gone.Sites)})
	return nil
}

func soleOrganiser(ctx context.Context, q db.Q, ev core.Event, personID string) (bool, error) {
	ids, err := core.Organisers(ctx, q, ev.ID)
	return len(ids) == 1 && ids[0] == personID, err
}

// leave takes the person out of one event before the account goes: off its
// participants or judges (MemberLeft, so teams does its part), off their
// team (kept after its deadline, deleted when left empty before it), and
// off its organisers. The last organiser of an ended event leaves it with
// none, so erasing the account never takes the event with it.
func leave(ctx context.Context, a *app.App, tx *sql.Tx, ev core.Event, personID string) error {
	if _, err := core.MemberOf(ctx, tx, ev.ID, personID); err == nil {
		if err := core.RemoveMember(ctx, a, tx, ev, personID); err != nil {
			return err
		}
	} else if !errors.Is(err, core.ErrNotMember) {
		return err
	}
	if t, err := core.TeamOf(ctx, tx, ev.ID, personID); err == nil {
		if _, err := core.LeaveTeam(ctx, a, tx, t, personID); err != nil {
			return err
		}
	} else if !errors.Is(err, core.ErrTeamNotFound) {
		return err
	}
	ids, err := core.Organisers(ctx, tx, ev.ID)
	switch {
	case err != nil:
		return err
	case len(ids) == 1 && ids[0] == personID:
		return core.RemoveLastOrganiser(ctx, a, tx, ev, personID)
	}
	for _, id := range ids {
		if id == personID {
			return core.RemoveOrganiser(ctx, a, tx, ev, personID)
		}
	}
	return nil
}
