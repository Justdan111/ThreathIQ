package store

import "context"

// Metric compares the last 7 days with the 7 before. Change is null when there
// is nothing to compare against.
type Metric struct {
	Value  int      `json:"value"`
	Change *float64 `json:"change"`
}

func metric(value, now, before int) Metric {
	m := Metric{Value: value}
	if before > 0 {
		c := float64(now-before) / float64(before) * 100
		m.Change = &c
	}
	return m
}

type Stats struct {
	Active        Metric     `json:"activeIncidents"`
	HighRiskAreas Metric     `json:"highRiskAreas"`
	Total         Metric     `json:"totalIncidents"`
	Confirmations Metric     `json:"communityReports"`
	Recent        []Incident `json:"recentIncidents"`
}

func (s *Store) Stats(ctx context.Context, viewer User) (Stats, error) {
	var out Stats
	var active, activeNow, activePrev, total, totalNow, totalPrev, votes, votesNow, votesPrev, areas int
	err := s.pool.QueryRow(ctx, `
		WITH i AS (SELECT *, created_at > now() - interval '7 days' AS cur,
				created_at BETWEEN now() - interval '14 days' AND now() - interval '7 days' AS prev
			FROM incidents WHERE status <> 'rejected'),
		v AS (SELECT created_at > now() - interval '7 days' AS cur,
				created_at BETWEEN now() - interval '14 days' AND now() - interval '7 days' AS prev
			FROM incident_votes WHERE vote='confirm')
		SELECT (SELECT count(*) FROM i WHERE status<>'resolved' AND created_at > now() - interval '30 days'),
			(SELECT count(*) FROM i WHERE status<>'resolved' AND cur), (SELECT count(*) FROM i WHERE status<>'resolved' AND prev),
			(SELECT count(*) FROM i), (SELECT count(*) FROM i WHERE cur), (SELECT count(*) FROM i WHERE prev),
			(SELECT count(*) FROM v), (SELECT count(*) FROM v WHERE cur), (SELECT count(*) FROM v WHERE prev),
			-- An area is a grid square of about 11 km with two or more serious active incidents.
			(SELECT count(*) FROM (SELECT 1 FROM i WHERE lat IS NOT NULL AND status<>'resolved' AND severity IN ('high','critical')
				AND created_at > now() - interval '30 days' GROUP BY round(public_lat::numeric,1), round(public_lng::numeric,1) HAVING count(*) >= 2) a)`).
		Scan(&active, &activeNow, &activePrev, &total, &totalNow, &totalPrev, &votes, &votesNow, &votesPrev, &areas)
	if err != nil {
		return out, err
	}
	out.Active = metric(active, activeNow, activePrev)
	out.Total = metric(total, totalNow, totalPrev)
	out.Confirmations = metric(votes, votesNow, votesPrev)
	out.HighRiskAreas = Metric{Value: areas}
	out.Recent, _, err = s.ListIncidents(ctx, viewer, Filter{Page: 1, Limit: 6})
	return out, err
}
