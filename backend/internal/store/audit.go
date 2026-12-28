package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type AuditEntry struct {
	ID        int64     `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	TargetID  string    `json:"targetId"`
	Target    string    `json:"target"`
	CreatedAt time.Time `json:"createdAt"`
}

// AuditLog returns the latest actions. It names incidents, never their reporters.
func (s *Store) AuditLog(ctx context.Context) ([]AuditEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT l.id, coalesce(u.name, ''), l.action, l.target_id, coalesce(i.title, o.title, t.name, ''), l.created_at
		FROM audit_log l
		LEFT JOIN users u ON u.id=l.actor_id
		LEFT JOIN incidents i ON i.id=l.target_id
		LEFT JOIN official_updates o ON o.id=l.target_id
		LEFT JOIN users t ON t.id=l.target_id
		ORDER BY l.id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AuditEntry])
}

// Reporter reveals who sent an anonymous report, and records that it was asked.
func (s *Store) Reporter(ctx context.Context, admin User, id string) (Person, error) {
	var p Person
	err := s.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT u.id, u.name, u.role FROM incidents i JOIN users u ON u.id=i.reported_by WHERE i.id=$1`, id).
			Scan(&p.ID, &p.Name, &p.Role)
		if err != nil {
			return notFound(err)
		}
		return audit(ctx, tx, admin.ID, "reporter.view", id, "")
	})
	return p, err
}
