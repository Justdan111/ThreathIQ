// Package store holds every database query. Rules about who may see an incident,
// or who reported it, live here so no handler can forget them.
package store

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrEmailExists = errors.New("email already registered")
	ErrTooOld      = errors.New("report is past the retention period")
	ErrOwnReport   = errors.New("not allowed on your own report")
	ErrState       = errors.New("not allowed in the current state")
	ErrTwoStepOn   = errors.New("two-step sign-in is already on")
	ErrDuplicate   = errors.New("already posted")
	ErrLastAdmin   = errors.New("the last admin cannot be removed")
	ErrLimit       = errors.New("limit reached")
)

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool} }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// NewID returns a prefixed random id such as inc_k3v9....
func NewID(prefix string) string {
	return prefix + "_" + strings.ToLower(rand.Text()[:16])
}

func (s *Store) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, fn)
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func audit(ctx context.Context, tx pgx.Tx, actor, action, target, detail string) error {
	_, err := tx.Exec(ctx, `INSERT INTO audit_log (actor_id, action, target_id, detail) VALUES (nullif($1,''), $2, $3, $4)`,
		actor, action, target, detail)
	return err
}
