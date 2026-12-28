-- +goose Up
CREATE TABLE official_updates (
  id            text PRIMARY KEY,
  source        text NOT NULL,
  external_id   text NOT NULL,
  title         text NOT NULL,
  summary       text NOT NULL,
  instruction   text NOT NULL DEFAULT '',
  area          text NOT NULL DEFAULT '',
  severity      text NOT NULL CHECK (severity IN ('low','medium','high','critical')),
  url           text NOT NULL,
  status        text NOT NULL CHECK (status IN ('review','published','dismissed')),
  published_at  timestamptz NOT NULL,
  expires_at    timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (source, external_id)
);
CREATE INDEX official_updates_list ON official_updates (status, published_at DESC);

CREATE TABLE feed_checks (
  source      text PRIMARY KEY,
  checked_at  timestamptz NOT NULL,
  ok_at       timestamptz
);

ALTER TABLE notifications
  ADD COLUMN update_id text REFERENCES official_updates ON DELETE CASCADE,
  DROP CONSTRAINT notifications_kind_check,
  ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('area','review','moderation','comment','official'));

-- +goose Down
DELETE FROM notifications WHERE kind='official';
ALTER TABLE notifications
  DROP COLUMN update_id,
  DROP CONSTRAINT notifications_kind_check,
  ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('area','review','moderation','comment'));
DROP TABLE feed_checks, official_updates;
