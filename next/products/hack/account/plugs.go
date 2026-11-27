package account

import (
	"context"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// account's plug: whether a person gets Hack's emails (card 16).
func init() {
	core.EmailUpdates.Provide("account", func(ctx context.Context, _ *app.App, q db.Q, personID string) (bool, error) {
		return emailUpdates(ctx, q, personID)
	})
}
