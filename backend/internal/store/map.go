package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Nearby finds recent reports that may describe the same event. It compares with
// blurred positions, or searching from many spots would reveal the real one.
func (s *Store) Nearby(ctx context.Context, viewer User, category string, lat, lng float64) ([]Incident, error) {
	rows, err := s.pool.Query(ctx, incidentSelect+`
		WHERE i.category=$2 AND i.status IN ('pending','verified') AND i.created_at > now() - interval '12 hours'
		  AND distance_km(i.public_lat, i.public_lng, $3, $4) <= 2.5
		ORDER BY distance_km(i.public_lat, i.public_lng, $3, $4) LIMIT 3`, viewer.ID, category, lat, lng)
	if err != nil {
		return nil, err
	}
	return collectIncidents(rows, viewer)
}

type MapPoint struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Location  string    `json:"location"`
	Category  string    `json:"category"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) MapPoints(ctx context.Context, days int) ([]MapPoint, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, title, location, category, severity, status, public_lat, public_lng, created_at FROM incidents
		WHERE lat IS NOT NULL AND status <> 'rejected' AND created_at > now() - make_interval(days => $1)
		ORDER BY created_at DESC LIMIT 5000`, days)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[MapPoint])
}
