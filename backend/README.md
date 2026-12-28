# ThreatIQ API

Go, chi, pgx and Postgres. Endpoints: `../threat-iq/docs/api-specification.md`.

## Run it

```bash
docker compose up -d --wait        # Postgres on 127.0.0.1:5433
go run ./cmd/threatiq seed         # optional: demo accounts and incidents
go run ./cmd/threatiq              # applies migrations, listens on :8081
```

`seed` prints the demo sign-ins. Without SMTP settings, verification and reset
links are printed in the log. Settings are listed in `.env.example`.

In production, admins must turn on two-step sign-in (Settings) before their admin
tools work. If someone loses their phone and recovery codes, or `JWT_SECRET`
changes, run `go run ./cmd/threatiq reset-2fa you@example.com`.

To make the first real admin, register, open the link in
the verification email, then run
`go run ./cmd/threatiq promote you@example.com`.

## Test it

```bash
docker compose exec db createdb -U threatiq threatiq_test
TEST_DATABASE_URL='postgres://threatiq:threatiq@127.0.0.1:5433/threatiq_test?sslmode=disable' go test -race ./...
```

API tests are skipped when `TEST_DATABASE_URL` is unset. The database is emptied
on every run, so its name must end in `_test`.

## Layout

| Path | What it holds |
| --- | --- |
| `cmd/threatiq` | Server start-up, `seed`, `promote` |
| `internal/api` | Routes, input checks, sessions, uploads |
| `internal/store` | All SQL, including who may see what |
| `internal/feeds` | Official alerts: weather, disasters, agency news |
| `internal/retention` | Deletes photos, exact positions and reporter links after 90 days |
| `internal/score` | Confidence rules |
| `internal/live` | Live event fan-out |
| `internal/db` | Connection and migrations |

## Limits to know about

- Live events and rate limits are held in memory: run **one instance** until they
  move to Postgres or Redis.
- Photos are stored on local disk, so the upload directory needs a persistent volume.
- Database backups still hold deleted details, so don't keep them longer than you need.
- Uploads ignore EXIF rotation. The web app straightens photos before sending.
