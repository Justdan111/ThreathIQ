package store

import (
	"context"
	"errors"
	"fmt"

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
// Each report is handled alone, so one that fails can't keep the others.
func (s *Store) Redact(ctx context.Context, days int, photos []string) (int, error) {
	if _, err := s.pool.Exec(ctx, `DELETE FROM evidence WHERE id=ANY($1)`, photos); err != nil {
		return 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id FROM incidents i WHERE redacted_at IS NULL
		AND created_at < now() - make_interval(days => $1)
		AND NOT EXISTS (SELECT 1 FROM evidence e WHERE e.incident_id=i.id)`, days)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	done := 0
	var errs []error
	for _, id := range ids {
		err := s.tx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE incidents SET lat=public_lat, lng=public_lng, redacted_at=now(),
				reported_by=CASE WHEN anonymous THEN NULL ELSE reported_by END WHERE id=$1`, id)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `DELETE FROM notifications WHERE incident_id=$1`, id)
			return err
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("redact %s: %w", id, err))
			continue
		}
		done++
	}
	return done, errors.Join(errs...)
}
