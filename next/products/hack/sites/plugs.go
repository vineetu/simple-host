package sites

import (
	"context"
	"database/sql"

	"simplehost/app"
	"simplehost/products/hack/core"
	"simplehost/sites/manage"
)

// sites' plugs: the team site's state, and a deleted team's site going to
// the bin with its webhooks.
func init() {
	core.TeamSiteState.Provide("sites", teamSiteState)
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
