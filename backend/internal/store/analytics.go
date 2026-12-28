package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Day struct {
	Date     string `json:"date"`
	Low      int    `json:"low"`
	Medium   int    `json:"medium"`
	High     int    `json:"high"`
	Critical int    `json:"critical"`
}

type Count struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

type Analytics struct {
	Daily             []Day    `json:"daily"`
	Categories        []Count  `json:"categories"`
	Statuses          []Count  `json:"statuses"`
	Locations         []Count  `json:"locations"`
	MedianReviewHours *float64 `json:"medianReviewHours"`
}

func (s *Store) Analytics(ctx context.Context, days int) (Analytics, error) {
	var out Analytics
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(d, 'YYYY-MM-DD'), count(i.*) FILTER (WHERE severity='low'), count(i.*) FILTER (WHERE severity='medium'),
			count(i.*) FILTER (WHERE severity='high'), count(i.*) FILTER (WHERE severity='critical')
		FROM generate_series((now() AT TIME ZONE 'UTC')::date - ($1::int - 1), (now() AT TIME ZONE 'UTC')::date, interval '1 day') d
		LEFT JOIN incidents i ON (i.created_at AT TIME ZONE 'UTC')::date = d::date AND i.status <> 'rejected'
		GROUP BY d ORDER BY d`, days)
	if err != nil {
		return out, err
	}
	if out.Daily, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Day]); err != nil {
		return out, err
	}
	since := ` created_at >= ((now() AT TIME ZONE 'UTC')::date - ($1::int - 1)) AT TIME ZONE 'UTC' `
	for _, q := range []struct {
		dst *[]Count
		sql string
	}{
		{&out.Categories, `SELECT category, count(*) FROM incidents WHERE status<>'rejected' AND` + since + `GROUP BY 1 ORDER BY 2 DESC, 1`},
		{&out.Statuses, `SELECT status, count(*) FROM incidents WHERE` + since + `GROUP BY 1 ORDER BY 2 DESC, 1`},
		{&out.Locations, `SELECT min(location), count(*) FROM incidents WHERE status<>'rejected' AND` + since + `GROUP BY lower(location) ORDER BY 2 DESC, 1 LIMIT 8`},
	} {
		rows, err := s.pool.Query(ctx, q.sql, days)
		if err != nil {
			return out, err
		}
		if *q.dst, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Count]); err != nil {
			return out, err
		}
	}
	err = s.pool.QueryRow(ctx, `SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM reviewed_at - created_at)::float8 / 3600)
		FROM incidents WHERE reviewed_at IS NOT NULL AND`+since, days).Scan(&out.MedianReviewHours)
	return out, err
}
