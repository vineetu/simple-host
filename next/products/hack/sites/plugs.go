package sites

import (
	"context"
	"database/sql"

	"github.com/lib/pq"

	"simplehost/app"
	"simplehost/products/hack/core"
	platformsites "simplehost/sites/core"
	"simplehost/sites/manage"
)

// sites' plugs: the team site's state, a deleted team's site going to the
// bin with its webhooks, and a teammate's webhooks going when they leave.
func init() {
	core.TeamSiteState.Provide("sites", teamSiteState)
	core.TeamLeft.On("sites", func(ctx context.Context, _ *app.App, tx *sql.Tx, m core.TeamPerson) error {
		ids, err := platformsites.OwnedIDs(ctx, tx, m.Team.ID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM hack_site_hooks WHERE site_id = ANY($1::uuid[]) AND created_by = $2`, pq.Array(ids), m.PersonID)
		return err
	})
	core.TeamDeleted.On("sites", func(ctx context.Context, a *app.App, tx *sql.Tx, m core.TeamGone) error {
		s, err := core.TeamSite(ctx, a, m.Team)
		if err != nil || s == nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM hack_site_hooks WHERE site_id = $1`, s.ID); err != nil {
			return err
		}
		return manage.Bin(ctx, tx, s)
	})
}
