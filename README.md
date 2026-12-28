# ThreatIQ

ThreatIQ is a community-driven security intelligence platform that helps communities detect, understand, and respond to security threats in real time. It combines trusted human reporting, location intelligence, and rule-based credibility scoring to transform fragmented information into clear, actionable intelligence.

## Why ThreatIQ

Many communities—especially in regions where formal reporting systems are limited—receive security information through informal channels (messaging apps, social media, or word of mouth). That information is often late, fragmented, or unverifiable, which leads to slower responses and increased risk.

ThreatIQ creates a central, trusted channel for reporting and verifying incidents so people and responders can act faster and more confidently.

## What ThreatIQ Provides

- Real-time incident reporting and alerts (location-aware)
- Credibility scoring and duplicate detection
- Feedback from neighbours and review by admins
- Official weather, disaster and agency alerts
- Interactive maps, timelines, and analytics
- Role-based access and secure reporting

## How It Works

1. Report: Users submit incidents (suspicious activity, theft, violence, infrastructure damage, emergencies) with location, description, severity, and optional media.
2. Analyze: Fixed rules flag likely duplicates and score how well supported each report is.
3. Verify: Neighbours confirm or doubt reports, and admins review them.
4. Act: Users receive location-based alerts and can view incidents on interactive maps and dashboards.

## Key Features

- Live incident feed and alerts
- Interactive heatmaps and map intelligence
- Credibility scoring (AI-assisted triage is planned)
- Community verification workflow
- Secure, role-based access controls
- Analytics and historical trend reporting
- Dark-mode, security-first UI

## Who Should Use ThreatIQ

- Local residents and neighborhood groups
- Community leaders and NGOs
- Security teams and emergency responders
- City planners and analysts

## Technology

- Web: Next.js 16, React 19, Tailwind 4, TanStack Query, Motion
- API: Go, chi, pgx, Postgres (in `backend/`)
- Map: MapLibre with OpenFreeMap tiles
- Live updates: Server-Sent Events

## Getting started

You need Go 1.27, Node 22, pnpm and Docker.

```bash
cd backend
docker compose up -d --wait
go run ./cmd/threatiq seed    # optional demo data; prints the sign-ins
go run ./cmd/threatiq         # API on http://127.0.0.1:8081
```

In a second terminal:

```bash
cd threat-iq
pnpm install
pnpm dev                      # http://localhost:3000
```

Set `API_URL` when building the web app if the API is not at `http://127.0.0.1:8081`.

There are two roles. Users see and report incidents and give feedback in
Community; admins also review reports. Everyone registers as a user, and
`go run ./cmd/threatiq promote you@example.com` makes someone an admin.

| Folder | What it holds |
| --- | --- |
| `backend/` | Go API ([README](backend/README.md)) |
| `threat-iq/` | Next.js web app |
| `threat-iq/docs/` | [Plan](threat-iq/docs/platform-plan.md) and [API reference](threat-iq/docs/api-specification.md) |

## Vision

ThreatIQ aims to become a reliable digital safety layer for communities—helping people stay informed, enabling faster responses, and providing data-driven insights for safer neighborhoods.

