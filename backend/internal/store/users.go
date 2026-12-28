package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Organization    string     `json:"organization"`
	Phone           string     `json:"phone"`
	Role            string     `json:"role"`
	EmailVerified   bool       `json:"emailVerified"`
	CreatedAt       time.Time  `json:"createdAt"`
	PasswordHash    string     `json:"-"`
	TokenVersion    int        `json:"-"`
	LockedUntil     *time.Time `json:"-"`
	TwoStep         bool       `json:"twoStep"`
	TOTPSecret      []byte     `json:"-"` // encrypted
	TOTPPending     []byte     `json:"-"`
	TOTPLockedUntil *time.Time `json:"-"`
	// AdminPaused is set on each request, not stored: in production an admin
	// has no admin powers until two-step sign-in is on.
	AdminPaused bool `json:"adminPaused"`
}

// Admin reports whether the user may review incidents and see reporters. An
// unverified address might belong to someone else, so it never counts.
func (u User) Admin() bool { return u.Role == "admin" && u.EmailVerified && !u.AdminPaused }

const userCols = `id, name, email, organization, phone, role, email_verified, created_at, password_hash, token_version, locked_until, totp_secret, totp_pending, totp_locked_until`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Organization, &u.Phone, &u.Role,
		&u.EmailVerified, &u.CreatedAt, &u.PasswordHash, &u.TokenVersion, &u.LockedUntil, &u.TOTPSecret, &u.TOTPPending, &u.TOTPLockedUntil)
	u.TwoStep = len(u.TOTPSecret) > 0
	return u, notFound(err)
}

func (s *Store) CreateUser(ctx context.Context, u User) (User, error) {
	out, err := scanUser(s.pool.QueryRow(ctx, `

		INSERT INTO users (id, name, email, password_hash, organization)
		VALUES ($1,$2,$3,$4,$5) RETURNING `+userCols,
		NewID("usr"), u.Name, u.Email, u.PasswordHash, u.Organization))
	if isUnique(err) {
		return out, ErrEmailExists
	}
	return out, err
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id=$1`, id))
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE lower(email)=lower($1)`, email))
}

func (s *Store) UpdateProfile(ctx context.Context, id, name, organization, phone string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET name=$2, organization=$3, phone=$4 WHERE id=$1 RETURNING `+userCols,
		id, name, organization, phone))
}

// LoginFailed counts a failure and locks the account for 15 minutes at the tenth.
func (s *Store) LoginFailed(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET
		locked_until  = CASE WHEN failed_logins + 1 >= 10 THEN now() + interval '15 minutes' ELSE locked_until END,
		failed_logins = CASE WHEN failed_logins + 1 >= 10 THEN 0 ELSE failed_logins + 1 END
		WHERE id=$1`, id)
	return err
}

func (s *Store) LoginSucceeded(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET failed_logins=0, locked_until=NULL, totp_failures=0, totp_locked_until=NULL
		WHERE id=$1 AND (failed_logins>0 OR locked_until IS NOT NULL OR totp_failures>0 OR totp_locked_until IS NOT NULL)`, id)
	return err
}

// SetPassword also revokes every session issued before the change. It leaves the
// count of wrong two-step codes alone: otherwise someone who controls the email
// could keep resetting the password to get more guesses.
func (s *Store) SetPassword(ctx context.Context, id, hash string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET password_hash=$2, token_version=token_version+1,
		failed_logins=0, locked_until=NULL WHERE id=$1 RETURNING `+userCols, id, hash))
}

func (s *Store) DeleteUser(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if err := keepAnAdmin(ctx, tx, id); err != nil {
			return err
		}
		if err := audit(ctx, tx, "", "user.delete", id, ""); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
		return err
	})
}

func keepAnAdmin(ctx context.Context, tx pgx.Tx, id string) error {
	rows, err := tx.Query(ctx, `SELECT id FROM users WHERE role='admin' ORDER BY id FOR UPDATE`)
	if err != nil {
		return err
	}
	admins, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err == nil && len(admins) == 1 && admins[0] == id {
		return ErrLastAdmin
	}
	return err
}

func (s *Store) SaveEmailToken(ctx context.Context, userID, purpose string, hash []byte, ttl time.Duration) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM email_tokens WHERE (user_id=$1 AND purpose=$2) OR expires_at < now()`, userID, purpose); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO email_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1,$2,$3,$4)`,
			hash, userID, purpose, time.Now().Add(ttl))
		return err
	})
}

// UseEmailToken consumes a token; it works once. Following either kind of link
// proves the person controls the address, so both mark the email verified.
func (s *Store) UseEmailToken(ctx context.Context, purpose string, hash []byte) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `
		WITH t AS (DELETE FROM email_tokens WHERE token_hash=$1 AND purpose=$2 AND expires_at > now() RETURNING user_id)
		UPDATE users SET email_verified=true WHERE id=(SELECT user_id FROM t) RETURNING `+userCols, hash, purpose))
}

// Promote makes a verified user an admin. Only the command line calls it.
func (s *Store) Promote(ctx context.Context, email string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `UPDATE users SET role='admin' WHERE lower(email)=lower($1) AND email_verified RETURNING id`, email).Scan(&id)
		if err != nil {
			return notFound(err)
		}
		return audit(ctx, tx, "", "role.promote", id, "admin")
	})
}
