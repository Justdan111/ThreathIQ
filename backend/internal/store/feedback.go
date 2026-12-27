package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// lock reads an incident for update, applying the viewer's visibility.
func lock(ctx context.Context, tx pgx.Tx, viewer User, id string) (status string, reporter *string, redacted bool, err error) {
	err = tx.QueryRow(ctx, `SELECT status, reported_by, redacted_at IS NOT NULL FROM incidents i WHERE id=$2 AND $1::text IS NOT NULL AND `+visible(viewer)+` FOR UPDATE`,
		viewer.ID, id).Scan(&status, &reporter, &redacted)
	return status, reporter, redacted, notFound(err)
}

// Vote sets, changes or (with an empty vote) withdraws the viewer's vote.
func (s *Store) Vote(ctx context.Context, viewer User, id, vote string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		status, reporter, redacted, err := lock(ctx, tx, viewer, id)
		if err != nil {
			return err
		}
		if reporter != nil && *reporter == viewer.ID {
			return ErrOwnReport
		}
		if redacted {
			return ErrTooOld // we may no longer know whose report it is
		}
		if status != "pending" && status != "verified" {
			return ErrState
		}
		if vote == "" {
			_, err = tx.Exec(ctx, `DELETE FROM incident_votes WHERE incident_id=$1 AND user_id=$2`, id, viewer.ID)
		} else {
			_, err = tx.Exec(ctx, `INSERT INTO incident_votes (incident_id, user_id, vote) VALUES ($1,$2,$3)
				ON CONFLICT (incident_id, user_id) DO UPDATE SET vote=excluded.vote, created_at=now()`, id, viewer.ID, vote)
		}
		if err != nil {
			return err
		}
		return rescore(ctx, tx, id)
	})
}

type Comment struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	Mine      bool      `json:"mine"`
	Author    Person    `json:"author"`
}

func (s *Store) Comments(ctx context.Context, viewer User, id string) ([]Comment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.body, c.created_at, c.user_id=$1, u.id, u.name, u.role
		FROM comments c JOIN users u ON u.id=c.user_id JOIN incidents i ON i.id=c.incident_id
		WHERE c.incident_id=$2 AND `+visible(viewer)+` ORDER BY c.created_at LIMIT 500`, viewer.ID, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Comment, error) {
		var c Comment
		return c, r.Scan(&c.ID, &c.Body, &c.CreatedAt, &c.Mine, &c.Author.ID, &c.Author.Name, &c.Author.Role)
	})
}

func (s *Store) AddComment(ctx context.Context, viewer User, id, body string) ([]string, error) {
	var told []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		_, reporter, _, err := lock(ctx, tx, viewer, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO comments (id, incident_id, user_id, body) VALUES ($1,$2,$3,$4)`, NewID("cmt"), id, viewer.ID, body); err != nil {
			return err
		}
		if reporter == nil || *reporter == viewer.ID {
			return nil
		}
		told = []string{*reporter}
		return notify(ctx, tx, told, "comment", viewer.Name+" commented on your report", body, &id)
	})
	return told, err
}

func (s *Store) DeleteComment(ctx context.Context, viewer User, id string) (string, error) {
	var incident string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `DELETE FROM comments WHERE id=$1 AND (user_id=$2 OR $3) RETURNING incident_id`, id, viewer.ID, viewer.Admin()).Scan(&incident)
		if err != nil {
			return notFound(err)
		}
		return audit(ctx, tx, viewer.ID, "comment.delete", id, incident)
	})
	return incident, err
}

type Contributor struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Role          string `json:"role"`
	Organization  string `json:"organization"`
	Verified      int    `json:"verifiedReports"`
	Confirmations int    `json:"confirmations"`
}

// Contributors leaves out anonymous reports, which would otherwise hint at who
// filed them.
func (s *Store) Contributors(ctx context.Context) ([]Contributor, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, role, organization, verified, confirmations FROM (
			SELECT u.id, u.name, u.role, u.organization,
				(SELECT count(*) FROM incidents i WHERE i.reported_by=u.id AND NOT i.anonymous AND i.status IN ('verified','resolved')) AS verified,
				(SELECT count(*) FROM incident_votes v JOIN incidents i ON i.id=v.incident_id
				  WHERE v.user_id=u.id AND v.vote='confirm' AND i.status IN ('verified','resolved')) AS confirmations
			FROM users u) t
		WHERE verified + confirmations > 0
		ORDER BY verified * 3 + confirmations DESC, name LIMIT 20`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Contributor])
}
