package sites

import (
	"context"

	"simplehost/core/db"
)

// OwnedIDs includes sites in the bin. Owner-wide changes must also apply to
// those sites if someone subsequently restores them.
func OwnedIDs(ctx context.Context, q db.Q, ownerID string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM sites WHERE owner_id = $1`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
