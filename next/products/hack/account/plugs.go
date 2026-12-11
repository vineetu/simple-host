package account

import (
	"context"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/products/hack/core"
)

// account's plug: who gets Hack's emails (card 16).
func init() {
	core.EmailRecipients.Provide("account", func(ctx context.Context, _ *app.App, q db.Q, people []string) ([]string, error) {
		return emailRecipients(ctx, q, people)
	})
}
