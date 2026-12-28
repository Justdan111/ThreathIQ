package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Update is a notice from an official body. Source is a key; see feeds.Sources
// and the agencies admins can post for.
type Update struct {
	ID          string     `json:"id"`
	Source      string     `json:"source"`
	ExternalID  string     `json:"-"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Instruction string     `json:"instruction"`
	Area        string     `json:"area"`
	Severity    string     `json:"severity"`
	URL         string     `json:"url"`
	Status      string     `json:"status"`
	PublishedAt time.Time  `json:"publishedAt"`
	ExpiresAt   *time.Time `json:"expiresAt"`
}

const updateCols = `id, source, external_id, title, summary, instruction, area, severity, url, status, published_at, expires_at`

// Updates lists one status. Warnings still in force come first.
func (s *Store) Updates(ctx context.Context, status string) ([]Update, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+updateCols+` FROM official_updates WHERE status=$1
		ORDER BY coalesce(expires_at > now(), false) DESC, published_at DESC, id LIMIT 50`, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Update])
}

// SaveFeedUpdate stores a notice once. It returns the new id, or "" when the
// notice was already known, in which case only its end time is refreshed.
func (s *Store) SaveFeedUpdate(ctx context.Context, u Update) (string, error) {
	id := NewID("upd")
	var got string
	err := s.pool.QueryRow(ctx, `INSERT INTO official_updates (`+updateCols+`) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (source, external_id) DO UPDATE SET expires_at=excluded.expires_at RETURNING id`,
		id, u.Source, u.ExternalID, u.Title, u.Summary, u.Instruction, u.Area, u.Severity, u.URL, u.Status, u.PublishedAt, u.ExpiresAt).Scan(&got)
	if err != nil || got != id {
		return "", err
	}
	return id, nil
}

// EndUpdates closes warnings that their issuer has cancelled or replaced.
func (s *Store) EndUpdates(ctx context.Context, source string, externalIDs []string) error {
	_, err := s.pool.Exec(ctx, `UPDATE official_updates SET expires_at=now()
		WHERE source=$1 AND external_id=ANY($2) AND (expires_at IS NULL OR expires_at > now())`, source, externalIDs)
	return err
}

func (s *Store) KnownUpdates(ctx context.Context, source string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT external_id FROM official_updates WHERE source=$1`, source)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	known := make(map[string]bool, len(ids))
	for _, id := range ids {
		known[id] = true
	}
	return known, err
}

// PostUpdate publishes a notice an admin wrote up, telling everyone if asked.
func (s *Store) PostUpdate(ctx context.Context, admin User, u Update, everyone bool) ([]string, error) {
	u.ID = NewID("upd")
	var told []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO official_updates (`+updateCols+`) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'published',now(),$10)`,
			u.ID, u.Source, u.ExternalID, u.Title, u.Summary, u.Instruction, u.Area, u.Severity, u.URL, u.ExpiresAt); err != nil {
			if isUnique(err) {
				return ErrDuplicate
			}
			return err
		}
		if err := audit(ctx, tx, admin.ID, "update.published", u.ID, ""); err != nil || !everyone {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM users WHERE email_verified AND id<>$1`, admin.ID)
		if err != nil {
			return err
		}
		if told, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		return notifyUpdate(ctx, tx, told, u)
	})
	return told, err
}

// SetUpdateStatus publishes or takes down a notice.
func (s *Store) SetUpdateStatus(ctx context.Context, admin User, id, status string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE official_updates SET status=$2 WHERE id=$1`, id, status)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, admin.ID, "update."+status, id, "")
	})
}

// NotifyFollowers tells people whose alert area centre lies inside the warning.
func (s *Store) NotifyFollowers(ctx context.Context, u Update, inside func(lat, lng float64) bool) ([]string, error) {
	var told []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT user_id, lat, lng FROM alert_areas WHERE severity_rank($1) >= severity_rank(min_severity)`, u.Severity)
		if err != nil {
			return err
		}
		type area struct {
			User     string
			Lat, Lng float64
		}
		areas, err := pgx.CollectRows(rows, pgx.RowToStructByPos[area])
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, a := range areas {
			if !seen[a.User] && inside(a.Lat, a.Lng) {
				seen[a.User] = true
				told = append(told, a.User)
			}
		}
		return notifyUpdate(ctx, tx, told, u)
	})
	return told, err
}

func notifyUpdate(ctx context.Context, tx pgx.Tx, users []string, u Update) error {
	for _, user := range users {
		if _, err := tx.Exec(ctx, `INSERT INTO notifications (id, user_id, kind, title, body, update_id) VALUES ($1,$2,'official',$3,$4,$5)`,
			NewID("ntf"), user, u.Title, u.Summary, u.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) RecordFeedCheck(ctx context.Context, source string, worked bool) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO feed_checks (source, checked_at, ok_at) VALUES ($1, now(), CASE WHEN $2 THEN now() END)
		ON CONFLICT (source) DO UPDATE SET checked_at=now(), ok_at=coalesce(excluded.ok_at, feed_checks.ok_at)`, source, worked)
	return err
}

// FeedChecks returns when each source was last read successfully.
func (s *Store) FeedChecks(ctx context.Context) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, `SELECT source, ok_at FROM feed_checks WHERE ok_at IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	out := map[string]time.Time{}
	var source string
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&source, &at}, func() error { out[source] = at; return nil })
	return out, err
}
