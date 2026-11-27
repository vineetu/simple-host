package main

import (
	"context"
	"os"
	"path/filepath"

	"simplehost/cmd/shared-copy"
)

// appShape: the account has its own *.<handle>.<app domain> certificate on
// the old service (a marker named by its handle), so it keeps the two-label
// addresses. Everyone else already answers at <site>--<handle>.<site domain>.
func (r *runner) appShape(handle string) bool {
	_, err := os.Stat(filepath.Join(r.cfg.OldCertReady, handle))
	return handle != "" && err == nil
}

// addresses: every account with a handle, its home site and address shape.
func (r *runner) addresses(ctx context.Context, write bool) ([]sharedcopy.Row, error) {
	old, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT id::text, CASE WHEN home_site_id IN {copied} THEN home_site_id::text END, handle
		FROM users WHERE handle IS NOT NULL ORDER BY 1`))
	for i, x := range old {
		old[i] = sharedcopy.Row{x[0], x[1], sharedcopy.Text(map[bool]string{true: "true", false: "false"}[r.appShape(x[2].String)])}
	}
	return old, err
}
