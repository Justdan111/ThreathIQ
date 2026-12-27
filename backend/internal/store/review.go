package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

var transitions = map[string][]string{
	"pending":  {"verified", "rejected"},
	"verified": {"resolved", "rejected"},
	"rejected": {"pending"},
	"resolved": {"verified"},
}

// Review moves an incident to a new status and returns who was notified. A note
// is kept only for a rejection, which just admins and the reporter can see.
func (s *Store) Review(ctx context.Context, admin User, id, to, note string) ([]string, error) {
	if to != "rejected" {
		note = ""
	}
	var told []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		from, reporter, redacted, err := lock(ctx, tx, admin, id)
		if err != nil {
			return err
		}
		if reporter != nil && *reporter == admin.ID {
			return ErrOwnReport
		}
		if redacted && to == "verified" {
			return ErrTooOld // it could be the admin's own, and we can no longer tell
		}
		allowed := false
		for _, t := range transitions[from] {
			allowed = allowed || t == to
		}
		if !allowed {
			return ErrState
		}
		var title, place string
		err = tx.QueryRow(ctx, `UPDATE incidents SET status=$2, review_note=$3, reviewed_by=$4, reviewed_at=now(), updated_at=now()
			WHERE id=$1 RETURNING title, location`, id, to, note, admin.ID).Scan(&title, &place)
		if err != nil {
			return err
		}
		if err := audit(ctx, tx, admin.ID, "incident."+to, id, note); err != nil {
			return err
		}
		if reporter != nil && to != "pending" {
			body := title
			if note != "" {
				body += ": " + note
			}
			if err := notify(ctx, tx, []string{*reporter}, "review", "Your report was "+to, body, &id); err != nil {
				return err
			}
			told = append(told, *reporter)
		}
		if from == "pending" && to == "verified" {
			// Blurred, so that following many small areas can't locate a report. The
			// extra 1.5 km makes up for the blur: better one alert too many.
			rows, err := tx.Query(ctx, `
				SELECT DISTINCT a.user_id FROM alert_areas a JOIN incidents i ON i.id=$1
				WHERE i.lat IS NOT NULL AND a.user_id IS DISTINCT FROM i.reported_by
				  AND severity_rank(i.severity) >= severity_rank(a.min_severity)
				  AND distance_km(a.lat, a.lng, i.public_lat, i.public_lng) <= a.radius_km + 1.5`, id)
			if err != nil {
				return err
			}
			near, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			if err := notify(ctx, tx, near, "area", title, "Verified near an area you follow: "+place, &id); err != nil {
				return err
			}
			told = append(told, near...)
		}
		return nil
	})
	return told, err
}
