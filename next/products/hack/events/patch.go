package events

// Changing an event (PATCH E): its own fields, then every package's
// settings, checked first and stored together.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// PATCH E: the event's own fields (title, time_zone, starts_at, ends_at,
// submission_deadline: a time, null for none, or "now" for "Close entries
// now") and every package's settings, all checked first, then stored in
// one transaction. A field the event does not have is refused.
func (h *handler) patch(w http.ResponseWriter, r *http.Request) error {
	x, err := h.caller(r, true, core.Organiser)
	if err != nil {
		return err
	}
	var body map[string]json.RawMessage
	if err := readJSON(r, &body); err != nil {
		return err
	}
	ctx := r.Context()
	err = core.InTx(ctx, h.a, func(tx *sql.Tx) error {
		ev, err := core.LockEvent(ctx, tx, x.Event.ID)
		if err != nil {
			return err
		}
		if ev.Ended() {
			return core.ErrEnded
		}
		ch, deadline, rest, err := ownFields(ev, body)
		if err != nil {
			return err
		}
		staged, err := core.StageSettings(ev, rest)
		if err != nil {
			return err
		}
		values, err := core.SettingValues(ctx, tx, ev.ID)
		if err != nil {
			return err
		}
		for k := range rest {
			if _, ok := values[k]; !ok {
				return web.Refuse(http.StatusBadRequest, "unknown_field", k+" is not something an event has. Use the names reading the event shows.")
			}
		}
		if ev, err = core.UpdateEvent(ctx, tx, ev, ch); err != nil {
			return err
		}
		if deadline != nil {
			if ev, err = core.SetDeadline(ctx, h.a, tx, ev, *deadline); err != nil {
				return err
			}
		}
		return staged.Apply(ctx, tx, ev)
	})
	if err != nil {
		return err
	}
	if x.Event, err = core.EventByID(ctx, h.a.DB, x.Event.ID); err != nil {
		return err
	}
	out, err := h.view(ctx, x)
	if err == nil {
		web.JSON(w, http.StatusOK, out)
	}
	return err
}

// ownFields reads the event's own fields from a PATCH E body; rest is
// every other field (the settings).
func ownFields(ev core.Event, body map[string]json.RawMessage) (ch core.EventChange, deadline *sql.NullTime, rest map[string]json.RawMessage, err error) {
	rest = map[string]json.RawMessage{}
	for k, v := range body {
		rest[k] = v
	}
	text := func(field string) (*string, error) {
		raw, ok := rest[field]
		if !ok {
			return nil, nil
		}
		delete(rest, field)
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return nil, web.Refuse(http.StatusBadRequest, "bad_"+field, "Send "+field+" as text.")
		}
		return &s, nil
	}
	if ch.Name, err = text("title"); err != nil {
		return
	}
	if ch.TimeZone, err = text("time_zone"); err != nil {
		return
	}
	zone := ev.TimeZone
	if ch.TimeZone != nil {
		zone = *ch.TimeZone
	}
	loc, lerr := time.LoadLocation(zone)
	if lerr != nil {
		err = errZone
		return
	}
	when := func(field string, now bool) (*sql.NullTime, error) {
		raw, ok := rest[field]
		if !ok {
			return nil, nil
		}
		delete(rest, field)
		var s *string
		if json.Unmarshal(raw, &s) != nil {
			return nil, errTime
		}
		switch {
		case s == nil || *s == "":
			return &sql.NullTime{}, nil
		case now && *s == "now":
			return &sql.NullTime{Time: core.Now(), Valid: true}, nil
		}
		t, err := optTime(*s, loc)
		return &t, err
	}
	if ch.StartsAt, err = when("starts_at", false); err != nil {
		return
	}
	if ch.EndsAt, err = when("ends_at", false); err != nil {
		return
	}
	deadline, err = when("submission_deadline", true)
	return
}
