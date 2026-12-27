package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// OldPhotos lists photos on reports older than the given number of days.
func (s *Store) OldPhotos(ctx context.Context, days int) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT e.id FROM evidence e JOIN incidents i ON i.id=e.incident_id
		WHERE i.created_at < now() - make_interval(days => $1)`, days)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// Redact forgets the photos whose files are gone. Then, on old reports with no
// photos left, it drops the exact position and the link to an anonymous reporter.
// Notifications go too, because "your report was verified" is also such a link.
func (s *Store) Redact(ctx context.Context, days int, photos []string) (int, error) {
	var ids []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM evidence WHERE id=ANY($1)`, photos); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `UPDATE incidents i SET lat=public_lat, lng=public_lng, redacted_at=now(),
				reported_by=CASE WHEN anonymous THEN NULL ELSE reported_by END
			WHERE redacted_at IS NULL AND created_at < now() - make_interval(days => $1)
			  AND NOT EXISTS (SELECT 1 FROM evidence e WHERE e.incident_id=i.id) RETURNING id`, days)
		if err != nil {
			return err
		}
		if ids, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM notifications WHERE incident_id=ANY($1)`, ids)
		return err
	})
	return len(ids), err
}
