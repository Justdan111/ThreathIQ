-- +goose Up
-- blur moves a coordinate to a made-up spot in the same 0.01 degree square (about
-- 1 km). It depends only on the square and the report's public id, so it gives
-- away nothing else, and blurring a blurred value changes nothing. The far edge (90
-- or 180) counts as part of the last square, or the result would be off the map.
-- +goose StatementBegin
CREATE FUNCTION blur(v float8, id text, axis text) RETURNS float8 LANGUAGE sql IMMUTABLE AS
$$ SELECT (least(floor(v / 0.01), CASE axis WHEN 'lat' THEN 8999 ELSE 17999 END) + 0.1 + 0.8 * (('x' || substr(md5(id || axis), 1, 8))::bit(32)::bigint / 4294967296.0)::float8) * 0.01 $$;
-- +goose StatementEnd

ALTER TABLE incidents
  ADD COLUMN public_lat  double precision GENERATED ALWAYS AS (blur(lat, id, 'lat')) STORED,
  ADD COLUMN public_lng  double precision GENERATED ALWAYS AS (blur(lng, id, 'lng')) STORED,
  ADD COLUMN redacted_at timestamptz;
CREATE INDEX incidents_to_redact ON incidents (created_at) WHERE redacted_at IS NULL;

-- +goose Down
ALTER TABLE incidents DROP COLUMN public_lat, DROP COLUMN public_lng, DROP COLUMN redacted_at;
DROP FUNCTION blur;
