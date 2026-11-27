package core

// How one Hack package reaches another: the only way (COMMON.md "How a
// slice plugs in"). A package imports core and platform packages, never a
// sibling. Whatever it needs from another package is one of three kinds of
// plug, each declared by name in plugs.go and filled by its owner in the
// owner's own init:
//
//   - a Fact is a read the owner answers (tracks of an event, a team's entry);
//   - a Setting is one field of the event that PATCH E sets and GET E shows,
//     checked and stored by its owner inside events' transaction;
//   - a Hook is a moment (a stage change, a team deleted) the package that
//     performs it emits inside its transaction, and other packages act on.
//
// Pending lists a fact or setting no owner filled; the program ships with
// none (TestPlugs).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"simplehost/app"
	"simplehost/core/db"
)

// plugs is every declared plug, for Pending and the duplicate check.
var plugs []interface{ pending() []string }

// Fact is a named read of something Owner keeps, keyed by In (usually an
// event or team id). The owner calls Provide once; anyone calls Get.
type Fact[In, Out any] struct {
	Name, Owner string
	fn          func(context.Context, *app.App, db.Q, In) (Out, error)
}

func newFact[In, Out any](name, owner string) *Fact[In, Out] {
	f := &Fact[In, Out]{Name: name, Owner: owner}
	plugs = append(plugs, f)
	return f
}

// Provide fills the fact; only its owner may, once. fn reads in q (a
// transaction when the caller holds one).
func (f *Fact[In, Out]) Provide(owner string, fn func(context.Context, *app.App, db.Q, In) (Out, error)) {
	if owner != f.Owner || f.fn != nil {
		panic(fmt.Sprintf("hack core: fact %q is %s's, provided by %s or twice", f.Name, f.Owner, owner))
	}
	f.fn = fn
}

// Get reads the fact in q (a.DB, or the caller's transaction).
func (f *Fact[In, Out]) Get(ctx context.Context, a *app.App, q db.Q, in In) (Out, error) {
	if f.fn == nil {
		var zero Out
		return zero, fmt.Errorf("hack core: fact %q has no provider (%s)", f.Name, f.Owner)
	}
	return f.fn(ctx, a, q, in)
}

func (f *Fact[In, Out]) pending() []string {
	if f.fn == nil {
		return []string{"fact " + f.Name + " (" + f.Owner + ")"}
	}
	return nil
}

// Setting is one field of the event aggregate (PATCH E's body, GET E's
// view) that Owner keeps in its own table. Check turns the sent value into
// the one to store or refuses it (ev is the event before the change);
// Apply stores it in events' transaction; Read is its value for the view
// and for any package (a setting is also a fact).
type Setting[T any] struct {
	Field, Owner string
	check        func(ev Event, v T) (T, error)
	apply        func(ctx context.Context, tx *sql.Tx, ev Event, v T) error
	read         func(ctx context.Context, q db.Q, eventID string) (T, error)
}

// settings is every setting in declaration order: PATCH E checks them in
// this order (plugs.go keeps the old server's field order).
var settings []interface {
	field() string
	stage(ev Event, raw json.RawMessage) (func(context.Context, *sql.Tx, Event) error, error)
	value(ctx context.Context, q db.Q, eventID string) (any, error)
}

func newSetting[T any](field, owner string) *Setting[T] {
	s := &Setting[T]{Field: field, Owner: owner}
	plugs = append(plugs, s)
	settings = append(settings, s)
	return s
}

// Own fills the setting; only its owner may, once. check may be nil when
// every value of T is valid.
func (s *Setting[T]) Own(owner string, check func(Event, T) (T, error),
	apply func(context.Context, *sql.Tx, Event, T) error, read func(context.Context, db.Q, string) (T, error)) {
	if owner != s.Owner || s.apply != nil {
		panic(fmt.Sprintf("hack core: setting %q is %s's, owned by %s or twice", s.Field, s.Owner, owner))
	}
	s.check, s.apply, s.read = check, apply, read
}

// Get reads the setting's value for the event.
func (s *Setting[T]) Get(ctx context.Context, q db.Q, eventID string) (T, error) {
	if s.read == nil {
		var zero T
		return zero, fmt.Errorf("hack core: setting %q has no owner (%s)", s.Field, s.Owner)
	}
	return s.read(ctx, q, eventID)
}

func (s *Setting[T]) field() string { return s.Field }

func (s *Setting[T]) stage(ev Event, raw json.RawMessage) (func(context.Context, *sql.Tx, Event) error, error) {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, ErrBadJSON
	}
	if s.apply == nil {
		return nil, fmt.Errorf("hack core: setting %q has no owner (%s)", s.Field, s.Owner)
	}
	if s.check != nil {
		var err error
		if v, err = s.check(ev, v); err != nil {
			return nil, err
		}
	}
	return func(ctx context.Context, tx *sql.Tx, ev Event) error { return s.apply(ctx, tx, ev, v) }, nil
}

func (s *Setting[T]) value(ctx context.Context, q db.Q, eventID string) (any, error) {
	return s.Get(ctx, q, eventID)
}

func (s *Setting[T]) pending() []string {
	if s.apply == nil {
		return []string{"setting " + s.Field + " (" + s.Owner + ")"}
	}
	return nil
}

// Staged is a checked event change of settings, to store with Apply.
type Staged []func(context.Context, *sql.Tx, Event) error

// StageSettings checks the settings sent in body (PATCH E's JSON object),
// in declaration order; the first refusal wins and nothing is staged.
// Fields that are not settings are left to the caller.
func StageSettings(ev Event, body map[string]json.RawMessage) (Staged, error) {
	var out Staged
	var first error
	for _, s := range settings {
		raw, ok := body[s.field()]
		if !ok || first != nil {
			continue
		}
		apply, err := s.stage(ev, raw)
		if err != nil {
			first = err
			continue
		}
		out = append(out, apply)
	}
	return out, first
}

// Apply stores the staged settings in tx (ev is the event as changed).
func (st Staged) Apply(ctx context.Context, tx *sql.Tx, ev Event) error {
	for _, apply := range st {
		if err := apply(ctx, tx, ev); err != nil {
			return err
		}
	}
	return nil
}

// SettingValues is every setting's value for the event, by field: what
// GET E adds to the event's own fields.
func SettingValues(ctx context.Context, q db.Q, eventID string) (map[string]any, error) {
	out := map[string]any{}
	for _, s := range settings {
		v, err := s.value(ctx, q, eventID)
		if err != nil {
			return nil, err
		}
		out[s.field()] = v
	}
	return out, nil
}

// Hook is a named moment with payload P. The package that performs the
// moment calls Emit inside its transaction; every subscriber runs there, in
// the order of their owners' names (a fixed order no subscriber may rely
// on), and the first error fails the whole action.
type Hook[P any] struct {
	Name string
	subs []subscriber[P]
}

type subscriber[P any] struct {
	owner string
	fn    func(context.Context, *app.App, *sql.Tx, P) error
}

func newHook[P any](name string) *Hook[P] {
	h := &Hook[P]{Name: name}
	plugs = append(plugs, h)
	return h
}

// On subscribes owner's fn to the moment (once per owner).
func (h *Hook[P]) On(owner string, fn func(context.Context, *app.App, *sql.Tx, P) error) {
	for _, s := range h.subs {
		if s.owner == owner {
			panic(fmt.Sprintf("hack core: %s subscribes to %s twice", owner, h.Name))
		}
	}
	h.subs = append(h.subs, subscriber[P]{owner, fn})
	sort.SliceStable(h.subs, func(i, j int) bool { return h.subs[i].owner < h.subs[j].owner })
}

// Emit runs every subscriber in tx.
func (h *Hook[P]) Emit(ctx context.Context, a *app.App, tx *sql.Tx, p P) error {
	for _, s := range h.subs {
		if err := s.fn(ctx, a, tx, p); err != nil {
			return fmt.Errorf("%s (%s): %w", h.Name, s.owner, err)
		}
	}
	return nil
}

// A hook needs no subscriber, so none is pending.
func (h *Hook[P]) pending() []string { return nil }

// Pending is every fact or setting no owner filled: what the owners left to
// build. It is empty (TestPlugs).
func Pending() []string {
	var out []string
	for _, p := range plugs {
		out = append(out, p.pending()...)
	}
	return out
}
