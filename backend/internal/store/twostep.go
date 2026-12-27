package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// StartTwoStep keeps a new secret aside until the user proves their app has it.
func (s *Store) StartTwoStep(ctx context.Context, id string, sealed []byte) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET totp_pending=$2 WHERE id=$1 AND totp_secret IS NULL`, id, sealed)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrTwoStepOn
	}
	return err
}

// EnableTwoStep turns the pending secret on and ends every other session.
func (s *Store) EnableTwoStep(ctx context.Context, id string, sealed []byte, step int64, codes [][]byte) (User, error) {
	var u User
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx, `UPDATE users SET totp_secret=totp_pending, totp_pending=NULL, totp_last_step=$3,
			token_version=token_version+1 WHERE id=$1 AND totp_pending=$2 AND totp_secret IS NULL RETURNING `+userCols, id, sealed, step))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1`, id); err != nil {
			return err
		}
		for _, c := range codes {
			if _, err := tx.Exec(ctx, `INSERT INTO recovery_codes (user_id, code_hash) VALUES ($1,$2)`, id, c); err != nil {
				return err
			}
		}
		return audit(ctx, tx, id, "twostep.on", id, "")
	})
	return u, err
}

// UseTwoStepCode reports whether a valid code is being used for the first time.
func (s *Store) UseTwoStepCode(ctx context.Context, id string, step int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET totp_last_step=$2 WHERE id=$1 AND totp_last_step<$2`, id, step)
	return tag.RowsAffected() == 1, err
}

func (s *Store) UseRecoveryCode(ctx context.Context, id string, hash []byte) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1 AND code_hash=$2`, id, hash)
	return tag.RowsAffected() == 1, err
}

func (s *Store) DisableTwoStep(ctx context.Context, actor, id string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET totp_secret=NULL, totp_pending=NULL WHERE id=$1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1`, id); err != nil {
			return err
		}
		return audit(ctx, tx, actor, "twostep.off", id, "")
	})
}

// TwoStepFailed counts a wrong code and locks codes for 15 minutes at the tenth.
// Callers must have checked the password or session first, so that a stranger
// can't lock anyone out this way.
func (s *Store) TwoStepFailed(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET
		totp_locked_until = CASE WHEN totp_failures + 1 >= 10 THEN now() + interval '15 minutes' ELSE totp_locked_until END,
		totp_failures     = CASE WHEN totp_failures + 1 >= 10 THEN 0 ELSE totp_failures + 1 END
		WHERE id=$1`, id)
	return err
}
