-- +goose Up
CREATE TABLE users (
  id              text PRIMARY KEY,
  name            text NOT NULL,
  email           text NOT NULL,
  password_hash   text NOT NULL,
  organization    text NOT NULL DEFAULT '',
  phone           text NOT NULL DEFAULT '',
  role            text NOT NULL DEFAULT 'user' CHECK (role IN ('user','admin')),
  email_verified  boolean NOT NULL DEFAULT false,
  token_version   integer NOT NULL DEFAULT 0,
  failed_logins   integer NOT NULL DEFAULT 0,
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- Only a hash of each emailed token is stored.
CREATE TABLE email_tokens (
  token_hash  bytea PRIMARY KEY,
  user_id     text NOT NULL REFERENCES users ON DELETE CASCADE,
  purpose     text NOT NULL CHECK (purpose IN ('verify','reset')),
  expires_at  timestamptz NOT NULL
);
CREATE INDEX email_tokens_user ON email_tokens (user_id);

CREATE TABLE incidents (
  id           text PRIMARY KEY,
  category     text NOT NULL CHECK (category IN ('accident','suspicious','assault','theft','hazard','closure','natural','other')),
  title        text NOT NULL,
  description  text NOT NULL,
  location     text NOT NULL,
  lat          double precision CHECK (lat BETWEEN -90 AND 90),
  lng          double precision CHECK (lng BETWEEN -180 AND 180),
  severity     text NOT NULL CHECK (severity IN ('low','medium','high','critical')),
  status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','verified','rejected','resolved')),
  confidence   integer NOT NULL DEFAULT 0,
  anonymous    boolean NOT NULL DEFAULT true,
  reported_by  text REFERENCES users ON DELETE SET NULL,
  reviewed_by  text REFERENCES users ON DELETE SET NULL,
  review_note  text NOT NULL DEFAULT '',
  reviewed_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CHECK ((lat IS NULL) = (lng IS NULL))
);
CREATE INDEX incidents_created ON incidents (created_at DESC);
CREATE INDEX incidents_status ON incidents (status, created_at DESC);
CREATE INDEX incidents_reporter ON incidents (reported_by);

CREATE TABLE incident_votes (
  incident_id  text NOT NULL REFERENCES incidents ON DELETE CASCADE,
  user_id      text NOT NULL REFERENCES users ON DELETE CASCADE,
  vote         text NOT NULL CHECK (vote IN ('confirm','flag')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (incident_id, user_id)
);
CREATE INDEX incident_votes_user ON incident_votes (user_id);

CREATE TABLE comments (
  id           text PRIMARY KEY,
  incident_id  text NOT NULL REFERENCES incidents ON DELETE CASCADE,
  user_id      text NOT NULL REFERENCES users ON DELETE CASCADE,
  body         text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX comments_incident ON comments (incident_id, created_at);

CREATE TABLE evidence (
  id           text PRIMARY KEY,
  incident_id  text NOT NULL REFERENCES incidents ON DELETE CASCADE,
  width        integer NOT NULL,
  height       integer NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX evidence_incident ON evidence (incident_id);

CREATE TABLE alert_areas (
  id            text PRIMARY KEY,
  user_id       text NOT NULL REFERENCES users ON DELETE CASCADE,
  label         text NOT NULL,
  lat           double precision NOT NULL CHECK (lat BETWEEN -90 AND 90),
  lng           double precision NOT NULL CHECK (lng BETWEEN -180 AND 180),
  radius_km     double precision NOT NULL CHECK (radius_km > 0 AND radius_km <= 100),
  min_severity  text NOT NULL DEFAULT 'medium' CHECK (min_severity IN ('low','medium','high','critical')),
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX alert_areas_user ON alert_areas (user_id);

CREATE TABLE notifications (
  id           text PRIMARY KEY,
  user_id      text NOT NULL REFERENCES users ON DELETE CASCADE,
  kind         text NOT NULL CHECK (kind IN ('area','review','moderation','comment')),
  title        text NOT NULL,
  body         text NOT NULL,
  incident_id  text REFERENCES incidents ON DELETE CASCADE,
  read_at      timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user ON notifications (user_id, created_at DESC);

CREATE TABLE audit_log (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  actor_id    text REFERENCES users ON DELETE SET NULL,
  action      text NOT NULL,
  target_id   text NOT NULL,
  detail      text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE FUNCTION severity_rank(s text) RETURNS integer LANGUAGE sql IMMUTABLE AS
$$ SELECT CASE s WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION distance_km(lat1 float8, lng1 float8, lat2 float8, lng2 float8) RETURNS float8 LANGUAGE sql IMMUTABLE AS
$$ SELECT 12742 * asin(least(1, sqrt(
     power(sin(radians(lat2 - lat1) / 2), 2) +
     cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2)))) $$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE audit_log, notifications, alert_areas, evidence, comments, incident_votes, incidents, email_tokens, users;
DROP FUNCTION severity_rank, distance_km;
