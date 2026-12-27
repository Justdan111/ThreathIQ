package store

import "context"

// PhotoVisible checks that the photo exists on an incident the viewer may see.
func (s *Store) PhotoVisible(ctx context.Context, viewer User, id string) error {
	var one int
	return notFound(s.pool.QueryRow(ctx, `SELECT 1 FROM evidence e JOIN incidents i ON i.id=e.incident_id
		WHERE e.id=$2 AND $1::text IS NOT NULL AND `+visible(viewer), viewer.ID, id).Scan(&one))
}
