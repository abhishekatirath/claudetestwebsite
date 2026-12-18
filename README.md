# Engineering Quest

*Learn. Practise. Level Up. Crack Your Exam.*

A gamified competitive-exam preparation platform. The first exam is
**GATE Civil Engineering** and the first subject is **Geotechnical
Engineering**, but the platform is built for many exams, levels, subjects and
question formats.

## Status

Day 41 of 90 complete (49 remaining): lessons, adaptive practice (MCQ, MSQ, numerical), GATE-style timed tests with results, XP, levels, badges, daily missions, streaks, topic mastery and an explorable 3D world where Oscar walks to places to learn and fight region bosses. Real engineering content still waits for expert review; `cmd/devseed` adds labelled demo placeholders for trying the screens. Next: adaptive practice and the Mistake Library (Day 42). See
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
| [docs/07-design-system.md](docs/07-design-system.md) | Colours, type, components, navigation (live at `/design`) |
| [docs/08-game-world-and-adaptive-learning.md](docs/08-game-world-and-adaptive-learning.md) | 3D game world, adaptive difficulty and AI plan (proposal) |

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

### Tools (verified on Day 4)

| Tool | Version used |
|---|---|
| Git | 2.54 |
| Go | 1.27 |
| Node / npm | 24 LTS / 11 |
| Docker Desktop (WSL 2) | 29.5 |
| goose (migrations) | 3.30 — `go install github.com/pressly/goose/v3/cmd/goose@latest` |
| sqlc (SQL → Go) | 1.31 — `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` |

Docker needs CPU virtualization (Intel VT-x / AMD SVM) enabled in BIOS and WSL installed.

### Steps

1. Copy `.env.example` to `.env` (never commit `.env`) and set `JWT_SECRET` to a long random value (the API will not start without one). If port 5432 is already used on your machine, set `POSTGRES_PORT` and the port in `DATABASE_URL` to a free one (the main dev PC uses 5434).
2. Open Docker Desktop, then start the database: `docker compose up -d db`.
3. Check it: `psql "postgres://eq_app:change-me-local-only@localhost:<port>/engineering_quest" -c "select version();"`.

4. Run the API: `cd backend` then `go run ./cmd/api` (it creates the tables on first start), and open http://localhost:8080/readyz and http://localhost:8080/api/v1/exams. See [backend/README.md](backend/README.md).

5. Run the web app: `cd frontend`, `npm install` (first time), `npm run dev`, open http://localhost:5173. See [frontend/README.md](frontend/README.md).

6. Optional, to try practice, tests and the world before real content exists: from `backend`, run `go run ./cmd/devseed`. It adds clearly labelled "[DEMO — not real content]" arithmetic questions and placeholder lessons to region 1. Remove them with `go run ./cmd/devseed remove`. It refuses to run when `APP_ENV=production`.

7. Optional, the end-to-end browser test (needs steps 4–6 running): `cd e2e`, `npm install`, `npx playwright install chromium` (first time), then `E2E_BASE_URL=http://localhost:5173 npx playwright test`.

See [CONTRIBUTING.md](CONTRIBUTING.md) for branch and commit rules.

## Content policy

All technical lessons and questions must be reviewed by a qualified Civil
Engineering expert (Abhilasha) before publication. Practice questions written by the team
are never presented as official previous-year GATE questions.
