# ThreatIQ API

Base URL `/api/v1`. The web app proxies it, so browsers stay on one origin.

```json
{ "success": true, "data": {}, "message": "optional" }
{ "success": false, "error": "For people", "code": "FOR_CODE", "fields": { "title": "Only on VALIDATION_ERROR" } }
```

**Signing in.** `POST /auth/login` sets an httpOnly cookie and also returns a
token for `Authorization: Bearer <token>`. Sessions last 24 hours, or 30 days with
`remember`. Changing a password ends all other sessions.

**Conventions.** Times are ISO 8601 UTC. `severity`: low, medium, high, critical.
`category`: accident, suspicious, assault, theft, hazard, closure, natural, other.
`status`: pending, verified, rejected, resolved.

**Access.** *Verified* means a verified email. There are two roles, `user` and `admin`.

## Account

| Endpoint | Access | Notes |
| --- | --- | --- |
| `POST /auth/register` | Public | `name, email, password, confirmPassword, organization?`. Everyone starts as a `user`; admins are made with `threatiq promote <email>` |
| `POST /auth/login` | Public | `email, password, remember?`. Ten failures lock the account for 15 minutes |
| `POST /auth/logout` | Public | Clears the cookie |
| `POST /auth/forgot-password` | Public | `email`. Same reply whether or not the account exists |
| `POST /auth/reset-password` | Public | `token, newPassword`. Link lasts 30 minutes, works once |
| `POST /auth/verify-email` | Public | `token`. Link lasts 24 hours, works once |
| `GET /me`, `PATCH /me` | Signed in | `name, organization, phone` |
| `DELETE /me` | Signed in | `password`. Reports stay, without a name |
| `POST /me/password` | Signed in | `currentPassword, newPassword` |
| `POST /me/verification` | Signed in | Sends the verification email again |

Passwords: 12 to 72 characters with an uppercase letter, a number and a symbol.

## Incidents

| Endpoint | Access | Notes |
| --- | --- | --- |
| `GET /incidents` | Signed in | `page, limit (max 100), severity, category, status, search, sort (newest, oldest, severity), mine`. Rejected reports only appear with `status=rejected` or `mine=true` |
| `GET /incidents/map` | Signed in | `days` (1 to 365). Pinned incidents only |
| `GET /incidents/nearby` | Signed in | `category, lat, lng`. Likely duplicates: within about 2.5 km and 12 hours |
| `GET /incidents/{id}` | Signed in | Includes `evidence` |
| `POST /incidents` | Verified | `category, title, description, location, severity, lat?, lng?, anonymous`. JSON, or multipart with that JSON in `report` and up to 6 JPEG or PNG files in `evidence` (50 MB in total) |
| `PUT /incidents/{id}/vote` | Verified | `vote`: confirm, flag, or empty to withdraw. Not on your own report |
| `GET`, `POST /incidents/{id}/comments` | Signed in, verified | `body` |
| `DELETE /comments/{id}` | Author or admin | |
| `POST /incidents/{id}/review` | Admin | `status, note`. A note is required to reject. Not on your own report |
| `GET /evidence/{id}` | Signed in | JPEG |

Review moves: pending to verified or rejected; verified to resolved or rejected;
rejected to pending; resolved to verified.

`reportedBy` is `null` on an anonymous report to everyone but the reporter; admins
ask through `/incidents/{id}/reporter`. Rejected reports are visible only to
admins and the reporter.

`lat` and `lng` are exact only for the reporter and admins. Everyone else gets a
stand-in within about 1.5 km and `approximate: true`, and searches, alerts and the
map use the same stand-in.

After 90 days a report loses its photos, its exact position and the link to an
anonymous reporter, and `detailsRemoved` is `true`. It can then be rejected or
resolved, but not verified or voted on (`409 TOO_OLD`).

`confidence` (5 to 95) comes from fixed rules, not AI: detail, a pin, photos,
confirmations, flags and the reporter's record. See `backend/internal/score`.

## Two-step sign-in and activity

| Endpoint | Access | Notes |
| --- | --- | --- |
| `POST /me/two-step` | Signed in | `password`. Returns `{ key, link }` for an authenticator app |
| `POST /me/two-step/enable` | Signed in | `code`. Returns `recoveryCodes` once and ends other sessions |
| `POST /me/two-step/disable` | Signed in | `password, code` |
| `POST /incidents/{id}/reporter` | Admin | Names an anonymous reporter. Every call is written to the activity log |
| `GET /admin/audit` | Admin | The latest 100 actions |

When two-step sign-in is on, `POST /auth/login` also needs `code`; without it the
answer is 401 `TWO_STEP_REQUIRED`. In production an admin has no admin access until
it is on (`adminPaused` in `/me`).

## Official alerts

| Endpoint | Access | Notes |
| --- | --- | --- |
| `GET /updates` | Signed in | `{ updates, sources }`. Warnings in force come first; `sources[].checkedAt` is the last successful read |
| `GET /admin/updates` | Admin | Agency news waiting for a decision |
| `POST /admin/updates` | Admin | `source, title, summary, instruction?, area?, severity, url, hours, everyone`. `url` must be https on `.gov.ng` or `.mil.ng`; `everyone` needs high or critical severity |
| `POST /admin/updates/{id}` | Admin | `status`: published or dismissed |

NiMet warnings and orange or red GDACS events in Nigeria are published automatically;
NEMA, NSCDC and NAPTIP news waits for an admin. Sources are read every ten minutes.

## Insight and alerts

| Endpoint | Access | Notes |
| --- | --- | --- |
| `GET /dashboard/stats` | Signed in | Each figure is `{ value, change }`; `change` is a percentage on the previous 7 days, or `null` |
| `GET /analytics` | Signed in | `days` (7 to 90) |
| `GET /community/contributors` | Signed in | Anonymous reports are not counted |
| `GET /notifications`, `POST /notifications/read` | Signed in | `id`, or empty for all |
| `GET`, `POST /alert-areas`, `DELETE /alert-areas/{id}` | Signed in | `label, lat, lng, radiusKm (1 to 100), minSeverity`. Up to 10. Alerts go out when a report is verified |
| `GET /events` | Signed in | Server-Sent Events: `{ kind: incident, comment or notification, id? }`. Refetch on receipt |

## Errors

400 `BAD_REQUEST`, `INVALID_TOKEN`. 401 `UNAUTHORIZED`, `INVALID_CREDENTIALS`.
403 `FORBIDDEN`, `EMAIL_UNVERIFIED`, `ACCOUNT_LOCKED`, `OWN_REPORT`, `CROSS_ORIGIN`.
404 `NOT_FOUND`. 409 `EMAIL_EXISTS`, `INVALID_STATE`, `LAST_ADMIN`, `LIMIT_REACHED`.
413 `TOO_LARGE`. 422 `VALIDATION_ERROR`. 429 `RATE_LIMITED`.

Limits per minute: 60 per address on `/auth`, 300 per person elsewhere. Also 20
reports per person per hour, and 5 emails per address per hour.
