# Engineering Quest — System Architecture (Day 1)

Status: **Draft for approval**

## 1. Big picture

A **modular monolith**: one Go backend program and one React web app, backed by
one PostgreSQL database. Modules are separated in code (folders with clear
interfaces) so any of them could later become its own service, but we deploy
one backend until scale justifies more.

```
 Browser (React + TypeScript + Vite + Tailwind)
        │  HTTPS, JSON REST  /api/v1/...
        ▼
 Go API server (single binary)
 ├─ http layer: router (chi), middleware (auth, roles, rate limit, logging, CORS/CSRF)
 ├─ modules: auth · catalog · content · practice · tests · mastery
 │           · mistakes · missions · gamification · leaderboard · admin · reports
 ├─ store: sqlc-generated queries over pgx
 └─ jobs: in-process scheduler (daily missions, leaderboards, revision due)
        │
        ▼
 PostgreSQL 16  (+ object storage for images later: S3-compatible)
```

In plain words: the browser only talks to our API. The API checks who you are,
applies rules (scoring, XP, mastery) and stores results. The database is the
single source of truth.

## 2. Technology choices

| Area | Choice | Why |
|---|---|---|
| Backend language | Go 1.23+ | Fast, simple to deploy (one binary), strong standard library |
| HTTP router | `go-chi/chi` | Light, idiomatic, works with standard `net/http` |
| Database access | **sqlc** + `pgx/v5` | We write real SQL; sqlc generates type-safe Go. Easier to reason about performance than an ORM. (Brief asked to pick one of sqlc or GORM.) |
| Migrations | `pressly/goose` | Plain SQL up/down files, runs from CLI or on start-up |
| Validation | `go-playground/validator` | Declarative request validation |
| Logging | `log/slog` (standard library), JSON in production | Structured logs without extra dependency |
| Auth | Passwords hashed with **argon2id**; short-lived JWT access token (15 min) + rotating refresh token stored hashed in DB, sent as httpOnly, Secure, SameSite cookie | Secure, revocable sessions |
| Rate limiting | Token bucket per IP/user (`golang.org/x/time/rate`), stricter on login and answer submission | Stops brute force and answer farming |
| Config | Environment variables (`.env` for local only, never committed) | 12-factor |
| Frontend | React 18 + TypeScript + Vite | Fast dev server, typed code |
| Styling | Tailwind CSS + small in-house component library | Consistent design system |
| Data fetching | TanStack Query | Caching, loading and error states |
| Routing | React Router | Standard |
| Forms | React Hook Form + Zod | Typed validation shared with API types |
| Maths | KaTeX | Fast, accessible maths rendering |
| API contract | OpenAPI 3 spec in repo; TS types generated from it | One source of truth for front and back |
| Tests | Go `testing` + testcontainers-go (real Postgres); Vitest + Testing Library; Playwright for end-to-end | Real-database tests catch real bugs |
| Local dev | Docker Compose (postgres, api, web, mailpit for emails) | One command to start |
| CI | GitHub Actions: lint, test, build images | Every push checked |
| Hosting (proposal) | Staging and production on a managed container host + managed PostgreSQL with daily backups (decision D-05) | Low ops for a small team |

## 3. Backend modules

| Module | Responsibility |
|---|---|
| `auth` | Register, login, refresh, logout, password reset, roles |
| `catalog` | Exams, education levels, tracks, syllabi, subjects, chapters, topics |
| `content` | Lessons, questions, options, explanations, sources, tags, review workflow, CSV import |
| `practice` | Serve practice questions, evaluate answers, record responses |
| `tests` | Test definitions, timed attempts, navigation state, scoring rules, results |
| `mastery` | Topic mastery calculation and recommendations (pure functions, heavily unit-tested) |
| `mistakes` | Mistake records, categories, follow-up questions, "defeat" logic |
| `missions` | Daily mission generation and completion |
| `gamification` | XP rules, XP ledger, levels, badges, achievements, streaks |
| `leaderboard` | Weekly ranking snapshots by category |
| `admin` | Admin dashboards and reported-error queue |

Each module has `handler.go` (HTTP), `service.go` (business rules),
`store.go` (database via sqlc) and tests. Modules talk to each other through
service interfaces, never by reaching into another module's tables directly.

## 4. Key rules enforced by the architecture

1. **Answers stay on the server.** Question endpoints for students return a
   `QuestionView` without `is_correct`, answer ranges or explanations. They
   are returned only by the answer-submission endpoint, or by the result
   endpoint after a test is submitted.
2. **XP and mastery are derived, never posted.** There is no endpoint that
   accepts XP, marks or mastery from the client. They are written by services
   as a side effect of a validated response, inside the same database
   transaction, and logged in an append-only `xp_transactions` ledger.
3. **Published vs draft.** Student queries always filter on
   `status = 'published'`. Content versions are kept so editing a published
   question does not change past attempts.
4. **Timing is server-side.** Test start and submit times come from the
   server clock; late submissions are auto-closed.
5. **Everything exam-specific is data.** Scoring rules, question formats,
   level thresholds, XP rules and mastery thresholds are stored in tables or
   config, not hardcoded.

## 5. API outline (v1)

```
POST /api/v1/auth/register | /login | /refresh | /logout
GET  /api/v1/me                       PATCH /api/v1/me/preferences
GET  /api/v1/exams                    GET /api/v1/exams/{id}/levels
GET  /api/v1/exams/{id}/syllabus      GET /api/v1/subjects/{id}/map
GET  /api/v1/topics/{id}              GET /api/v1/lessons/{id}
POST /api/v1/lessons/{id}/complete
GET  /api/v1/practice/next?topic=...  POST /api/v1/practice/answers
POST /api/v1/tests/{id}/attempts      GET/PATCH /api/v1/attempts/{id}
POST /api/v1/attempts/{id}/submit     GET /api/v1/attempts/{id}/result
GET  /api/v1/mistakes                 PATCH /api/v1/mistakes/{id} (category only)
GET  /api/v1/missions/today           GET /api/v1/progress
GET  /api/v1/achievements             GET /api/v1/leaderboards/{kind}
POST /api/v1/questions/{id}/reports
/api/v1/admin/...  (CRUD for catalog and content, CSV import, review, publish)
GET  /healthz  /readyz
```

## 6. Repository layout (created on Day 3)

```
engineering-quest/
├─ backend/
│  ├─ cmd/api/main.go
│  ├─ internal/{auth,catalog,content,practice,tests,mastery,mistakes,
│  │            missions,gamification,leaderboard,admin,platform}/
│  ├─ db/migrations/   db/queries/   sqlc.yaml
│  └─ go.mod
├─ frontend/
│  ├─ src/{app,components,features,lib,routes,styles}/
│  └─ package.json  vite.config.ts  tailwind.config.ts
├─ api/openapi.yaml
├─ content/templates/questions.csv
├─ docs/
├─ docker-compose.yml   .env.example   .github/workflows/
├─ README.md   PROJECT_PROGRESS.md
```

## 7. Environments

| Env | Purpose | Data |
|---|---|---|
| Local | Docker Compose on the developer's PC | Seed data |
| Staging | Day 58 onward, mirrors production | Seed + reviewed content |
| Production | Day 60 private MVP, Day 90 public | Real students, daily backups, restore drill |

## 8. Where AI could fit later (not in MVP)

Draft-question suggestions for authors (always reviewed), explanation
rephrasing, and study-plan summaries. Each would be an optional module behind
a feature flag; every learning flow works without it.
