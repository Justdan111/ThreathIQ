package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Notification struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	IncidentID *string    `json:"incidentId"`
	UpdateID   *string    `json:"updateId"`
	ReadAt     *time.Time `json:"readAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

func notify(ctx context.Context, tx pgx.Tx, users []string, kind, title, body string, incident *string) error {
	for _, u := range users {
		if _, err := tx.Exec(ctx, `INSERT INTO notifications (id, user_id, kind, title, body, incident_id) VALUES ($1,$2,$3,$4,$5,$6)`,
			NewID("ntf"), u, kind, title, body, incident); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Notifications(ctx context.Context, userID string) ([]Notification, int, error) {
	var unread int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id=$1 AND read_at IS NULL`, userID).Scan(&unread); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, kind, title, body, incident_id, update_id, read_at, created_at FROM notifications
		WHERE user_id=$1 ORDER BY created_at DESC, id LIMIT 100`, userID)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Notification])
	return list, unread, err
}

// MarkRead marks one notification, or all of them when id is empty.
func (s *Store) MarkRead(ctx context.Context, userID, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET read_at=now() WHERE user_id=$1 AND read_at IS NULL AND ($2='' OR id=$2)`, userID, id)
	return err
}

type AlertArea struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	RadiusKm    float64 `json:"radiusKm"`
	MinSeverity string  `json:"minSeverity"`
}

func (s *Store) AlertAreas(ctx context.Context, userID string) ([]AlertArea, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, label, lat, lng, radius_km, min_severity FROM alert_areas WHERE user_id=$1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AlertArea])
}

func (s *Store) AddAlertArea(ctx context.Context, userID string, a AlertArea) (AlertArea, error) {
	a.ID = NewID("area")
	tag, err := s.pool.Exec(ctx, `INSERT INTO alert_areas (id, user_id, label, lat, lng, radius_km, min_severity)
		SELECT $1,$2,$3,$4,$5,$6,$7 WHERE (SELECT count(*) FROM alert_areas WHERE user_id=$2) < 10`,
		a.ID, userID, a.Label, a.Lat, a.Lng, a.RadiusKm, a.MinSeverity)
	if err == nil && tag.RowsAffected() == 0 {
		return a, ErrLimit
	}
	return a, err
}

func (s *Store) DeleteAlertArea(ctx context.Context, userID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM alert_areas WHERE id=$1 AND user_id=$2`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
