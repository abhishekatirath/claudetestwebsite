# Engineering Quest

*Learn. Practise. Level Up. Crack Your Exam.*

A gamified competitive-exam preparation platform. The first exam is
**GATE Civil Engineering** and the first subject is **Geotechnical
Engineering**, but the platform is built for many exams, levels, subjects and
question formats.

## Status

Day 3 of 90 complete: plans and project skeleton, no application code yet. See
[PROJECT_PROGRESS.md](PROJECT_PROGRESS.md).

## Documents

| Document | What it covers |
|---|---|
| [docs/01-mvp-requirements.md](docs/01-mvp-requirements.md) | MVP scope, roles, features, content plan, game and adaptive rules |
| [docs/02-system-architecture.md](docs/02-system-architecture.md) | Modular monolith, tech stack, modules, API outline, repo layout |
| [docs/03-database-erd.md](docs/03-database-erd.md) | Entity-relationship plan for PostgreSQL |
| [docs/04-decisions-for-approval.md](docs/04-decisions-for-approval.md) | Decisions waiting for product-owner approval |
| [docs/05-user-journeys.md](docs/05-user-journeys.md) | Student and staff journeys mapped to screens and APIs |
| [docs/06-application-modules.md](docs/06-application-modules.md) | Backend and frontend modules, routes, permissions |

## Planned stack

Go (chi, sqlc, pgx, goose, slog) · PostgreSQL 16 · React + TypeScript + Vite +
Tailwind · Docker Compose · GitHub Actions.

## Project layout

```
backend/        Go API (cmd/api, internal/<module>, db/migrations, db/queries)
frontend/       React + TypeScript + Vite app (src/features, src/components)
api/            OpenAPI contract shared by backend and frontend
content/        CSV templates and seed content (drafts until reviewed)
scripts/        Setup, backup and seed helpers
docs/           Requirements, architecture, database plan, journeys, modules
```

## Running locally

1. Copy `.env.example` to `.env` (never commit `.env`).
2. Start the database: `docker compose up -d db`.

The API and web app arrive on Days 5–6. Tool installation is Day 4.

See [CONTRIBUTING.md](CONTRIBUTING.md) for branch and commit rules.

## Content policy

All technical lessons and questions must be reviewed by a qualified Civil
Engineering expert before publication. Practice questions written by the team
are never presented as official previous-year GATE questions.
