package sites

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"simplehost/core/limits"
)

// VersionDir is where version n of a site lives.
func (s *Sites) VersionDir(siteID string, n int) string {
	return filepath.Join(s.Dir, "sites", siteID, fmt.Sprintf("v%d", n))
}

// Stage makes an empty folder to write a new version into. Commit it, or
// remove it.
func (s *Sites) Stage(site *Site) (string, error) {
	b := make([]byte, 8)
	rand.Read(b)
	dir := filepath.Join(s.Dir, "sites", site.ID, "staging-"+hex.EncodeToString(b))
	return dir, os.MkdirAll(dir, 0o755)
}

// LockVersion serializes publishing, switching and deleting versions. Read
// the live number and closing time again under the lock before any change.
func LockVersion(ctx context.Context, tx *sql.Tx, site *Site) (int, error) {
	if err := PublishOpen(site.PublishClosed); err != nil {
		return 0, err
	}
	var live int
	var closed sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT live_version, publish_closed_at FROM sites WHERE id = $1 FOR UPDATE`, site.ID).Scan(&live, &closed); err != nil {
		return 0, err
	}
	return live, PublishOpen(closed.Time)
}

// Commit makes a staged folder the site's next version and puts it live on
// every address at once. Versions beyond the kept count are removed.
func (s *Sites) Commit(ctx context.Context, site *Site, dir, authorID string) (int, error) {
	var bytes int64
	filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				bytes += info.Size()
			}
		}
		return nil
	})
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	previous, err := LockVersion(ctx, tx, site)
	if err != nil {
		return 0, err
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(max(n), 0) + 1 FROM versions WHERE site_id = $1`, site.ID).Scan(&n); err != nil {
		return 0, err
	}
	var author any
	if authorID != "" {
		author = authorID
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO versions (site_id, n, author_id, bytes) VALUES ($1, $2, $3, $4)`, site.ID, n, author, bytes); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sites SET live_version = $2, changed_at = now() WHERE id = $1`, site.ID, n); err != nil {
		return 0, err
	}
	// Keep the previous selection for Undo, then fill the remaining slots
	// with the newest versions. Deleted numbers leave gaps.
	rows, err := tx.QueryContext(ctx, `DELETE FROM versions WHERE site_id = $1 AND n IN (
		SELECT n FROM versions WHERE site_id = $1 ORDER BY n = $2 DESC, n = $3 DESC, n DESC OFFSET $4
	) RETURNING n`, site.ID, n, previous, limits.KeptVersions.N)
	if err != nil {
		return 0, err
	}
	var pruned []int
	for rows.Next() {
		var old int
		if err := rows.Scan(&old); err != nil {
			rows.Close()
			return 0, err
		}
		pruned = append(pruned, old)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	final := s.VersionDir(site.ID, n)
	os.RemoveAll(final) // left by an interrupted publish or delete; n has no version yet
	if err := os.Rename(dir, final); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	s.Forget(site.OwnerID, site.ID)
	for _, old := range pruned {
		os.RemoveAll(s.VersionDir(site.ID, old))
	}
	return n, nil
}

// Version is one kept version of a site.
type Version struct {
	N      int       `json:"n"`
	Author string    `json:"author"` // the author's handle or email, "" when gone
	At     time.Time `json:"at"`
	Bytes  int64     `json:"bytes"`
}

// Versions is the site's kept versions, newest first.
func (s *Sites) Versions(ctx context.Context, siteID string) ([]Version, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT v.n, COALESCE(n.name, p.email, ''), v.created_at, v.bytes FROM versions v
		LEFT JOIN people p ON p.id = v.author_id LEFT JOIN names n ON n.person_id = p.id AND n.kind = 'handle' AND n.retired_at IS NULL
		WHERE v.site_id = $1 ORDER BY v.n DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.N, &v.Author, &v.At, &v.Bytes); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
