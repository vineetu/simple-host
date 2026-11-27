// Package erase is deleting an account (route 8, or a product's own route
// through Person): the person's sites with their files and saved data, keys,
// sign-ins and app connections go at once, and so does every team they are
// the only member of, with its sites. The handle is retired for good.
package erase

import (
	"context"
	"net/http"
	"os"
	"path/filepath"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
)

// Mount adds route 8.
func Mount(a *app.App) {
	a.Routes.Platform.Handle("DELETE /v1/me", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		return erase(w, r, a)
	}))
}

func erase(w http.ResponseWriter, r *http.Request, a *app.App) error {
	c := web.CallerOf(r)
	if c.ID == "" || c.Visitor() {
		return web.Refuse(http.StatusUnauthorized, "sign_in", "Sign in to the "+a.Config.Brand.Account+", or send your key as X-API-Key: <key>.")
	}
	ctx := r.Context()
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	gone, err := Person(ctx, tx, c.ID)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	gone.Done(a)
	access.SetCookie(w, r, "sh_session", "", 0)
	web.JSON(w, http.StatusOK, map[string]any{"deleted": true, "sites": len(gone.Sites)})
	return nil
}

// Erased is what Person removed: Owners is the person (first) and every
// team only they were in; Sites is every site those owned.
type Erased struct {
	Owners, Sites []string
}

// Person deletes a person for good inside tx (a product's own delete runs
// it in its transaction, after cleaning or before cleaning its own rows by
// what it returns): their sites with their saved data, keys, sign-ins and
// app connections, and every team they are the only member of, with its
// sites. Handles are retired. Call Done once tx commits. The caller has
// verified that personID is the signed-in person deleting their own account
// (or the operator); Person checks nothing.
func Person(ctx context.Context, tx db.Q, personID string) (Erased, error) {
	// The teams only this person is in go with them.
	gone := Erased{Owners: []string{personID}}
	rows, err := tx.QueryContext(ctx, `SELECT team_id FROM team_members m WHERE person_id = $1
		AND NOT EXISTS (SELECT 1 FROM team_members o WHERE o.team_id = m.team_id AND o.person_id <> $1)`, personID)
	if err != nil {
		return gone, err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return gone, err
		}
		gone.Owners = append(gone.Owners, id)
	}
	rows.Close()
	for _, owner := range gone.Owners {
		rows, err := tx.QueryContext(ctx, `SELECT id FROM sites WHERE owner_id = $1`, owner)
		if err != nil {
			return gone, err
		}
		for rows.Next() {
			var id string
			rows.Scan(&id)
			gone.Sites = append(gone.Sites, id)
		}
		rows.Close()
		// The person row's foreign keys take their sites, keys, sessions,
		// app connections and team rows with it.
		if err := access.Remove(ctx, tx, owner); err != nil {
			return gone, err
		}
	}
	return gone, nil
}

// Done finishes Person once its transaction committed: the addresses kept
// in memory are forgotten and the sites' files and saved data leave the
// disk.
func (e Erased) Done(a *app.App) {
	for _, owner := range e.Owners {
		a.Sites.Forget(owner, e.Sites...)
	}
	for _, id := range e.Sites {
		os.RemoveAll(filepath.Join(a.Config.DataDir, "sites", id))
	}
}
