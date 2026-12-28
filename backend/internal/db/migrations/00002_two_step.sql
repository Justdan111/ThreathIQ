-- +goose Up
-- Secrets are encrypted by the API. Recovery codes are stored as hashes.
ALTER TABLE users
  ADD COLUMN totp_secret    bytea,
  ADD COLUMN totp_pending   bytea,
  ADD COLUMN totp_last_step bigint NOT NULL DEFAULT 0,
  -- Separate from failed_logins: these need the right password first.
  ADD COLUMN totp_failures  integer NOT NULL DEFAULT 0,
  ADD COLUMN totp_locked_until timestamptz;
CREATE TABLE recovery_codes (
  user_id    text NOT NULL REFERENCES users ON DELETE CASCADE,
  code_hash  bytea NOT NULL,
  PRIMARY KEY (user_id, code_hash)
);

-- +goose Down
DROP TABLE recovery_codes;
ALTER TABLE users DROP COLUMN totp_secret, DROP COLUMN totp_pending, DROP COLUMN totp_last_step,
  DROP COLUMN totp_failures, DROP COLUMN totp_locked_until;
