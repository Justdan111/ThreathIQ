# ThreatIQ: from mock-up to working platform

Written 2026-12-27. Builds on `ui-development-phases.md` and `api-specification.md`.

## Intent

People in communities without good formal reporting need one place to report an
incident, see what is happening nearby, and know how far to trust it. Every
screen exists as a mock; nothing is stored or sent. The goal is a product where
each number and button is real.

**Not acceptable even if it works:** invented statistics, security claims the
system does not meet, or exposing who reported a crime.

## Approaches considered

| Option | Trade-off |
| --- | --- |
| **chi + pgx, hand-written SQL (chosen)** | Plain `net/http` handlers and an exact match to the existing spec; the OpenAPI file is not generated for us |
| Huma + sqlc | Generated OpenAPI and queries; imposes its own error envelope and adds code generation |
| Managed backend (Supabase etc.) | Fastest start; not the Go API that was asked for |

| Area | Choice |
| --- | --- |
| API | Go, chi v5, pgx v5, goose migrations, Postgres |
| Live updates | Server-Sent Events (updates only flow one way) |
| Web | Next.js 16.5, React 19, Tailwind 4, TanStack Query, Motion |
| Map | MapLibre GL with OpenFreeMap tiles (no key; public service has no SLA) |

## Changes to the original spec

1. **Two roles, `user` and `admin`.** Users see and report incidents and give
   feedback in Community. Admins also review reports. Nobody can register as an
   admin; one is made with `threatiq promote <email>`.
2. **Reports can be anonymous**, and are by default in the form. Admins still
   see the reporter.
3. **The browser session is an httpOnly cookie**; `Authorization: Bearer` still
   works for other clients. Password changes revoke existing sessions.
4. **Photos are re-encoded on upload**, removing embedded GPS and device data.
   JPEG and PNG only.
5. **`confidence` is a number (0-100)** from documented rules, not described as AI.
6. An email must be verified before someone can report, confirm or comment.

## Phases

- [x] **1. API core:** auth, incidents, dashboard, migrations, tests
- [x] **2. API community:** confirm/flag, comments, moderation, alert areas,
      notifications, analytics, evidence, live events
- [x] **3. Web foundation and MVP:** upgrades, design system, auth, dashboard,
      feed, detail, report, landing page
- [x] **4. Web expansion:** map, notifications, community feedback,
      analytics, admin review, settings
- [x] **5. Security:** two-step sign-in (required for admins in production), sealed
      reporter names, activity log, strict content policy, checks on every PR
- [x] **6. Official alerts:** weather and disaster warnings, agency news
- [ ] **7. Later, needs decisions or accounts:** production email, object storage,
      deployment, LLM-assisted triage, SMS/USSD/WhatsApp intake, push alerts

## Recommended next, in order

1. **Blur public locations.** Show other people an approximate spot, so a pin
   can't point to an anonymous reporter's home. Admins keep the exact one.
2. **A written retention rule.** Delete old photos, exact pins and reporter links
   after a set period; what isn't kept can't leak.
3. **Data protection review** under the Nigeria Data Protection Act with a local
   professional, before real reports are collected.
4. **Agreements with agencies.** Ask the police and state emergency agencies for a
   contact who can confirm alerts, or a feed.
5. **WhatsApp or SMS reporting and push alerts,** for people who won't open an app.
6. **Hausa, Yoruba, Igbo and Pidgin.** NiMet already publishes warnings in Hausa.
7. **Browser tests** for sign-in, reporting and review.

Left out on purpose: the Federal Fire Service feed (hacked and full of casino spam
in December 2026) and ReliefWeb (asks robots not to read its feeds; its API needs
an approved app name).

## Design rules (from the apple-design skill)

- Feedback on press, not release. Springs with no bounce unless a flick caused it.
- Translucency only on floating chrome (sidebar, header, sheets); content is solid.
- System font; tight tracking on large text; layout in `rem`.
- Severity is never shown by colour alone.
- Honour reduced motion, reduced transparency and increased contrast.
- Plain, specific labels. No glow, gradients or ambient pulsing.
