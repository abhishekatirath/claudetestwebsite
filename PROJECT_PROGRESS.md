# PROJECT_PROGRESS — Engineering Quest

**Days complete: 90 of 90 · Days remaining: 0** · Current: build plan finished on Dec 19 2026. Items marked ⚠️ wait on a person or account (list below); the launch itself needs hosting, a domain, reviewed content and a lawyer.

Status key: ✅ done · ⏳ in progress · ⬜ not started · ⚠️ blocked

## Day log

### Days 88–90 — Demo missions, release checklist, launch plan ✅ / ⚠️

- Day 88: three new daily missions — Review 3 revision cards, Defeat a mistake, Practise an interview question (migration 00011). A mission is only offered on days it can be finished (enough due/new cards, an open mistake, a published interview question). Each unfinished mission links to where it is done. `devseed` now also adds [DEMO] revision cards (3 per topic) and 2 general Interview Hall questions, so every screen and mission can be demonstrated; `devseed remove` deletes them. 10-minute demo walkthrough in `docs/15-demo-and-missions.md`. Screenshot: `screenshots/day88-missions-phone.png`.
- Day 89: `go run ./cmd/preflight` (also `/app/preflight` in the API image) checks configuration and database before a release: production settings, real secret, https origins, migrations applied, no [DEMO] content, an admin exists, reviewer, syllabus verified, published content, study helper off. Exits 1 on any FAIL. Release checklist with the steps for people: `docs/16-release-checklist.md`.
- Day 90: `scripts/smoke-test.sh <site>` checks a live site from outside (health, readiness, pages, security headers, https redirect, bad sign-up refused with 4xx, API 404s); passed against the production nginx config locally. Launch plan with pilot and public stages, T-7 / T-1 / launch-day / first-week steps, rollback, announcement draft and success measures: `docs/17-launch-plan.md`.
- ⚠️ The public launch has not happened: it needs the items in the table below. Buying hosting and the domain is Abhishek's step.
- Tests: backend all packages pass (new: release preflight, missions, devseed extras; interview XP now includes the mission reward); frontend 76 tests, lint, type check, build; Playwright 4 tests (learning flow + daily missions, desktop and phone).

### Days 42–87 — Learning tools, staff area, pilot tools, emotions in the world, launch preparation ✅ / ⚠️

- Day 42: Mistake Library: every wrong answer is kept with your answer, the correct one and the explanation; you can label why (concept, calculation, formula, misread, rushed, guessed, forgot); a mistake is "defeated" after 2 correct follow-up questions on the same topic.
- Day 43: spaced revision cards (formula, graph with log-x support, concept, definition), graded Again/Hard/Good/Easy; next review is scheduled by the server. Cards go through the same expert review as questions.
- Day 44: "What to study next" on the dashboard: weak, due and not-started topics with reasons.
- Day 45: tests for mastery, adaptivity and XP rules (rules_test.go, revision tests).
- Days 46–51: staff area at `/admin` (needs author, reviewer or admin role; students see "Staff only"): subjects, chapters, topics; editors for questions, lessons, cards and interview questions with live preview; CSV import with a dry run (all-or-nothing); review queue with automatic checks, approve / request changes (a person cannot approve their own work), publish and unpublish with history.
- Day 53: automatic checks (missing answer or explanation, unbalanced maths, empty options) block approval.
- Days 54–57, 59: authorization matrix test, security notes, responsive check, performance notes: `docs/10-testing-and-security.md`.
- Day 58: Dockerfiles for API (distroless, non-root) and web (nginx with security headers), `deploy/docker-compose.prod.yml`; built and smoke-tested locally (migrations, health through nginx, page routes, headers). `docs/09-deployment-and-operations.md`.
- Day 60: `REGISTRATION_MODE=invite` with invite codes (uses, expiry, disable) in Admin › Users.
- Days 63–70, 73: Admin › Analytics (funnel, active and returning, missions, mistakes, XP balance, level spread), question quality flags, student question reports, editable XP rules and versioned mastery formula, weekly leaderboards (accuracy, consistency, mastery; display names only; opt-out in Profile; on/off switch).
- Day 71: Interview Hall: answer in your own words, rate confidence, then see the reviewed model answer and key points; XP once per question per day.
- Day 72: Study helper prototype: searches only published lessons and cards, no AI model, off by default, questions logged for 90 days (`admin purge-tutor-logs 90`). Safety review in `docs/13-study-helper-safety.md`.
- Days 76–80: content coverage report against targets (1 lesson, 15 questions, 3 cards per topic), official PYQ tagging (year and rights note required), syllabus versions (verify with source link, then make current), new subjects can copy an existing outline.
- Day 81 (and Abhishek's request for emotions, expressions and vibration): Oscar now has 12 emotions (happy, excited, curious, proud, determined, worried, sad, surprised, sleepy, angry, defeated, neutral) with faces that change (eyes, blinking, brows, mouth, blush, sweat, tears, sparkles, dizzy stars), body language (arm poses, head tilt, bounce, slump) and a speech bubble. He reacts to entering regions, reaching places, the boss gate, blocked paths, test results, level-ups, standing still (gets sleepy) and streaks. Each region has a mentor who waves; each boss gate has a guardian who taunts and looks defeated once beaten. Phones vibrate with different patterns for taps, bumps, success, mistakes, victory and level-up; vibration starts only after the first tap and can be turned off in Profile. Respects "reduce motion".
- Days 83–87: study-helper safety review, phase 2 plan (`docs/14`), infrastructure and backups (`scripts/backup-db.sh`, `restore-db.sh`), privacy policy and terms drafts at `/privacy` and `/terms` (marked draft for a lawyer), new public landing page with no promise of marks.
- Content guide for authors and Abhilasha: `docs/11-content-guide.md`, CSV template `content/templates/questions-template.csv`. Pilot plan and review template: `docs/12-pilot-plan.md`.
- Tests: backend all packages pass with the race detector (new: admin, review, import, interview, leaderboards, helper, access matrix, purge command); frontend 74 tests, lint, type check, build.

### Waiting on people or accounts (⚠️)

| Who | What |
|---|---|
| Abhishek | Choose a host, buy a domain, create the server and off-site backup bucket (docs/09); support email and owner details for the legal pages; a lawyer to review the privacy policy and terms; recruit 15–30 pilot students (docs/12); decide later whether to try a real AI model (docs/13); on the server run `/app/preflight` and `scripts/smoke-test.sh` (docs/16) and follow the launch plan (docs/17) |
| Abhilasha | Verify the Geotechnical syllabus outline (D-07); write or review all lessons, questions, cards and interview answers (docs/11); handle student reports during the pilot |
| Both | Run the pilot and fill the pilot review template, then pick the priority fixes |

### Days 21–41 — Learning engine, game layer and 3D world ✅

- Day 21: phone layout checked on every new screen at 390 px (no sideways scrolling); phone bottom bar is now Dashboard, World, Missions, Tests, Profile; the timed test runs full screen with its question palette in a bottom sheet on phones.
- Day 22: lesson viewer with Markdown, tables and formulas (KaTeX; raw HTML is never rendered). Opening a lesson starts it on the server; "Mark complete" unlocks after the lesson's minimum reading time and pays XP once.
- Days 23–26: practice one question at a time. Single-answer MCQ (radio), multiple-answer MCQ (checkboxes, exact set only, no partial marks) and numerical answers (number box, accepted range). Answers are checked only on the server; the correct answer and explanation are sent after answering. Every question is labelled "Practice question, not an official GATE question".
- Days 27–29: timed topic tests (up to 10 questions) built per student from published questions: countdown on the server's clock, GATE-style palette (not visited / not answered / answered / marked for review), Save & next, Mark for review, Clear, in-page submit confirmation, autosave, automatic submission when time runs out. Scoring uses the exam's rule: wrong single-answer MCQ loses 1/3 of its marks, MSQ and numerical have no negative marks. Result page with score, accuracy, time and a review of every question with explanations.
- Day 30: end-to-end browser test (`e2e/`, Playwright) on desktop and phone: sign up → setup → world → lesson → practice → timed test → result → badges, with no console errors, no overflow and nothing in localStorage. Runs in GitHub Actions (`e2e` workflow).
- Day 31: XP ledger (append-only), levels, daily cap and 72-hour repeat rule for correct answers; XP for lessons, tests (scaled by score), missions, mastery and bosses. `GET /me/xp`.
- Day 32: 11 badges checked by the server after every action; Achievements page. `GET /me/badges`.
- Days 33–35: 3D world (`/app/world`, React Three Fiber, loaded only when opened): Oscar (original character built from simple shapes), keyboard (WASD/arrows), click or tap to walk, follow camera; one region per chapter from the API, topic places on a ring, locked regions are solid; walk up to a place and press E (or tap) to open lessons, practice or a topic test.
- Day 36: daily missions (4 per day in the student's time zone) and streaks; HUD in the world; Daily Missions page. `GET /me/missions`.
- Day 37: region bosses: a 15-question timed challenge from the whole chapter; 60% defeats the boss (100 XP once, Gatekeeper badge). `POST /chapters/{id}/boss`, `GET /me/bosses`.
- Day 38: pixel ratio capped for phones, on-screen joystick, reduced-motion support (no camera swing or bobbing), list view of the whole world (automatic when WebGL is missing, and for screen readers).
- Day 39: every answer stored with time taken; wrong answers recorded as mistakes; revision dates set from mastery (1/3/7/15/30 days). `GET /me/stats`.
- Day 40: topic mastery with the D-10 weights (60% recent 10 answers, 25% overall, 15% speed) multiplied by a confidence factor (attempts ÷ 10, max 1) so a few lucky answers do not count as mastery; mastered at 80% after at least 15 answers. Mastery unlocks the next region.
- Day 41: Elo-style ratings without any AI service: each student has a rating per topic (starts at 1000), each question a rating (starts from its difficulty). Practice picks a missed question again after an hour, otherwise the question the student should get right about 70% of the time.
- Demo content: `go run ./cmd/devseed` adds clearly labelled "[DEMO — not real content]" arithmetic questions and placeholder lessons to region 1 so the screens can be tried; `go run ./cmd/devseed remove` deletes them. It refuses to run in production. No engineering content was written; real content waits for Abhilasha's review (D-08).
- Tests: backend 11 packages pass with a real database and the race detector (new: assessment flow, scoring, deadlines, bosses, missions, streaks, mastery unlocking, devseed); 52 frontend tests; lint, type check, build; e2e passes on desktop and phone.

### Days 15–20 — Student screens ✅

- Day 15: Log in and Create account pages with field checks and server error messages; the access token is kept in memory only and refreshed automatically from the httpOnly cookie (page reloads keep you signed in). Signed-out visitors are sent to log in and then back to the page they asked for (local paths only).
- Day 16: Dashboard with level, XP bar, streak, topics mastered, daily goal, days to exam and the exam's subjects. Values come from the server (`GET /me/progress`, read-only).
- Day 17: Exam selection (coming-soon exams shown but disabled). Day 18: education level (no Diploma for GATE, D-15), preparation track, daily study goal and optional exam date (`PATCH /me/profile`). Students who have not finished setup are sent to it.
- Day 19: Subject map: chapters as regions grouped by Soil mechanics / Foundation engineering, mastery per region and topic, locked regions explained. This 2D map stays as the fallback for the 3D world.
- Day 20: Topic page: breadcrumb, objectives, published lessons, mastery, practice button (opens when reviewed questions exist and the region is unlocked); honest empty states while content is with the reviewer.
- Profile page shows the study plan and has Log out.
- Fix found in browser testing: page loads refresh the session, so refresh now has its own looser rate limit (30 quick, then 1 every 2 s) instead of the login limit.
- Tests: 36 frontend tests (login/redirect/logout, registration checks, onboarding, dashboard, map, topic, token refresh); lint 0 warnings, type check, build. Full browser run at 1280 px and 390 px: register → onboarding → dashboard → map → topic → reload, no horizontal overflow, nothing in localStorage, no console errors.

### Days 11–14 — Syllabus, questions, lessons, database checks ✅

- Day 11: migration `00007_geotech_outline.sql` adds Geotechnical Engineering to the GATE CE 2027 syllabus with 12 chapters and 35 topics (names follow the published GATE syllabus headings; to be verified under D-07 and reviewed by Abhilasha, D-08). APIs: `GET /exams/{slug}/subjects`, `GET /subjects/{slug}` (map with mastery and unlock state when signed in), `GET /topics/{id}`. Unlock rule: first chapter open; each next one opens at its mastery threshold (60%, D-10) in the previous chapter.
- Day 12: question authoring for authors/admins (`/author/questions`): single-correct MCQ, multiple-correct MSQ, numerical range; per-type checks; topics; explanations kept as versions; submit for review needs an explanation; only the author or an admin edits, and only drafts. Students get `GET /questions/{id}` for published questions only, without the correct option, numeric answer or explanation (tested). Authors cannot mark a question as an official previous-year question.
- Day 13: lessons (`/author/lessons`, `GET /lessons/{id}` published only) with Markdown body, level, difficulty, reading time; review workflow as for questions. No technical content was written: content needs Abhilasha's review.
- Day 14: test that every migration can be rolled back and re-applied one step at a time; database rule tests (concurrent duplicate sign-ups, deleting a user removes their private data but keeps audit history, value checks, one open test attempt). New `go run ./cmd/admin grant-role <email> <role>` to make Abhilasha a reviewer and Abhishek an admin (audited).
- Tests: backend 9 packages pass with a real database.

### Product-owner decisions (18 Dec 2026, after Day 10)

- D-08: **Abhilasha** is the subject expert who reviews all technical content before publication.
- D-15: Diploma is not offered for GATE CE; it will be used for SSC JE-type exams later (matches the Day 8 seed).
- D-16: Vision: a 3D explorable game world (original, genre-inspired only) with adaptive difficulty, memory aids for concepts/formulas/graphs/theories, and interview preparation. Plan in `docs/08-game-world-and-adaptive-learning.md`.
- D-17: chose **build within the 90 days**. Tracker updated: 3D world Days 33–38, adaptive engine Days 39–45, Interview Hall and AI tutor prototype Days 71–72, other Civil subjects after Day 90. Day 11 waits for approval.

### Day 10 — Implement exam APIs ✅

- Public catalogue (no login, needed for onboarding): `GET /api/v1/education-levels`, `/exams` (`?include=coming-soon`), `/exams/{slug}` with levels, tracks and syllabus, plus `/levels`, `/tracks`, `/syllabus`. Inactive exams return 404.
- Admin only: `GET`/`POST /api/v1/admin/exams`, `PATCH /api/v1/admin/exams/{id}`. New exams start hidden; every change is written to `audit_log` with the admin's id; duplicates return 409, bad codes/slugs 422.
- The seeded GATE CE syllabus is returned with `verified: false` until it is checked against the official document (D-07).
- Tests: public catalogue, 404s, 401/403 for non-admins, create/update/duplicate/validation, audit rows.

### Day 9 — Implement authentication ✅

- `internal/auth`: argon2id passwords; 15-minute JWT access token in the response body; 30-day refresh token in an httpOnly, SameSite=Strict cookie limited to `/api/v1/auth`, stored only as a SHA-256 hash.
- Endpoints: `POST /auth/register`, `/auth/login`, `/auth/refresh` (rotates; re-using an old token revokes the whole login), `/auth/logout`, `GET /me`.
- Role middleware (`RequireAuth`, `RequireRole`); students get only the student role and cannot change roles. Register, login and refresh are rate limited per IP (429 + Retry-After). Unknown email and wrong password give the same answer.
- Config: `JWT_SECRET` required (32+ chars, placeholder refused), `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`, `COOKIE_SECURE` (cannot be false in production).
- Tests: password hashing, token tampering/expiry/alg=none/audience, middleware, and full API flows on a real database (register, login, me, validation, duplicate email, suspended account, rotation and reuse detection, logout, rate limit, 403 for students).

### Day 8 — Design database schema ✅

- Six goose migrations (built into the API): identity, catalogue, content, assessment, learning and game, and GATE CE reference data. Plan in `docs/03-database-erd.md`.
- Database rules: case-insensitive unique emails; XP ledger is append-only and cannot award the same thing twice; a question cannot be marked an official previous-year question without a year and rights confirmation; one open test attempt per student per test.
- Seed data: education levels, GATE CE (active) plus SSC JE and ESE (inactive "coming soon"), 2027 and 2028 tracks, an unverified 2027 syllabus record, GATE default scoring rule, roles, question types, XP rules and 10 levels. No technical content yet (subjects/topics come on Day 11).
- `cmd/migrate` (`up`, `down`, `status`, `version`); sqlc generates `internal/store`; CI checks generated code is current and now runs tests against a real PostgreSQL 16.
- Tests: migrations go up, fully down and up again; schema rules enforced.
- Next: Day 11, syllabus subjects, chapters and topics for Geotechnical Engineering.

### Day 7 — Establish design system and navigation ✅

- Design tokens in `frontend/src/styles/index.css` (brand blue, XP amber, success/danger/warning, ink/line/surface neutrals); Inter + Space Grotesk bundled locally.
- Components: Button, Card, Badge, ProgressBar, Alert, TextField, EmptyState, Skeleton, Spinner, XPBar, StatTile, PageHeader.
- Layouts: PublicLayout (top bar + footer), AppLayout (desktop sidebar, phone bottom tab bar, level/XP/streak top bar), AdminLayout (dark sidebar / phone tab row). Skip link and `#main` on every page.
- Routes for every planned screen (student, admin, auth) with "scheduled for Day N" placeholders; living style guide at `/design`.
- Docs: `docs/07-design-system.md`.
- Tests: 25 frontend tests pass (components, accessible progress/labels, nav active state, mobile bar ≤ 5 items, skip link, one h1 per page); lint with 0 warnings, type check, build. Screenshots checked at 1280px and 390px with no horizontal overflow.
- Next: Day 8, design database schema.

### Day 6 — Create React frontend and API connection ✅

- `frontend/`: React 19 + TypeScript (strict) + Vite + Tailwind CSS 4, React Router 7, TanStack Query 5. `@/` import alias.
- Typed API client (`src/lib/api/client.ts`): JSON, cookies included, `ApiError` with server error code, clear network-error message.
- Pages: placeholder home, **System status** page (API online? database connected? version/env, auto-refresh every 15 s, retry button), 404 page.
- Vite dev server proxies `/api` to the Go API on `API_PORT` from the root `.env` (no CORS needed in dev). `.env.example`: `VITE_API_BASE_URL=/api/v1`.
- Backend: added `GET /api/v1/ready` (readiness under the versioned API) + test; OpenAPI updated.
- `.github/workflows/frontend.yml`: lint (0 warnings), type check, tests, build.
- Tests: 9 frontend tests (API client, 503 handling, network error, status page states and retry, routing) and all backend tests pass. Live check: status page through the Vite proxy shows API Online and Database Connected.
- Next: Day 7, establish design system and navigation.

### Day 5 — Create Go backend and health-check endpoint ✅

- Go module `github.com/abhishekatirath/claudetestwebsite/backend` with chi router, pgx pool, slog logging, godotenv for local `.env`.
- `internal/platform/config`: validated settings from environment (APP_ENV, API_PORT, LOG_LEVEL, DATABASE_URL, CORS_ALLOWED_ORIGINS, SHUTDOWN_TIMEOUT).
- `internal/platform/httpserver`: middleware (request ID, real IP, request logging, panic recovery, security headers, 30 s timeout, CORS allow-list), JSON 404/405 errors, graceful shutdown.
- Endpoints: `GET /healthz` (liveness, no DB), `GET /readyz` (pings PostgreSQL, 503 when down, no error details leaked), `GET /api/v1/health`. Documented in `api/openapi.yaml`.
- `.github/workflows/backend.yml`: gofmt, vet, race tests and build on every backend change.
- Tests: 11 unit tests (config parsing/validation, health endpoints, DB-down readiness, 404/405, security headers, CORS allow/deny, panic recovery) all pass with `-race`. Live run against PostgreSQL 16: `/healthz` 200, `/readyz` 200, then 503 after stopping the database; Ctrl+C shuts down cleanly.
- Next: Day 6, create React frontend and API connection.

### Day 4 — Install and configure Go, Node, PostgreSQL and tools ✅

- Dev machine: HP Pavilion 15 (Intel i5-8250U), Windows 11 Home.
- Docker was failing ("Virtualization support not detected"); fixed by enabling VT-x in BIOS and installing WSL. Docker 29.5.3 runs `hello-world` successfully.
- Already present: Git 2.54.0, Go 1.27.5, Node v24.22.3 / npm 11.19.1, winget 1.30.
- Installed: goose v3.30.2, sqlc v1.31.1 (in `%USERPROFILE%\go\bin`, on PATH).
- Database: project PostgreSQL 16.16 runs from `docker compose up -d db` on **port 5434** (5432 is used by an existing native PostgreSQL 19, 5433 by another project's container). Local `.env` created from `.env.example` with port 5434 (not committed).
- Check: `psql "postgres://eq_app:change-me-local-only@localhost:5434/engineering_quest" -c "select version();"` → PostgreSQL 16.16.
- Known notes: native PostgreSQL 19 `psql` is not on PATH (use `C:\Program Files\PostgreSQL\19\bin\psql.exe`); Docker Desktop must be running before `docker compose up -d db`.
- Next: Day 5, create Go backend and health-check endpoint.

### Day 3 — Create GitHub repository and project structure ✅

- Created the monorepo layout: `backend/` (cmd, internal modules, db migrations/queries), `frontend/src/` feature folders, `api/openapi.yaml`, `content/`, `scripts/`, `.github/workflows/`.
- Added `.gitignore` (blocks `.env`, keys, dumps), `.gitattributes`, `.editorconfig`, `.env.example` (placeholders only), `docker-compose.yml` (PostgreSQL 16 + Mailpit), `CONTRIBUTING.md`.
- Initialised git on `main` and pushed to https://github.com/abhishekatirath/claudetestwebsite (repository is currently public; decision D-04 proposed private).
- Checks: `docker compose config` validates; `git check-ignore .env` confirms secrets are ignored.
- Known issue: Docker and the tools on the product owner's PC are not verified yet (Day 4).
- Next: Day 4, install and configure Go, Node, PostgreSQL and tools.

### Day 2 — Define user journeys and application modules ✅

- Started on the product owner's "day 2"; Day 1 default decisions D-01 to D-14 taken as accepted unless changed (D-08 reviewer still open).
- Wrote `docs/05-user-journeys.md`: 9 student journeys and 3 staff journeys mapped to the 20 screens and API calls.
- Wrote `docs/06-application-modules.md`: backend modules with table ownership, in-process domain events, background jobs, frontend feature folders, routes, permissions matrix, build order.
- Change: practice and tests merged into one `assessment` backend module (same answer-evaluation code).
- Tests: none (documents only).
- Next: Day 3, create GitHub repository and project structure (needs GitHub connected, D-04).

### Day 1 — Finalise MVP requirements and scope ✅

- Inspected project folder: only `oscar-geo-quest.html` (prototype game). No repository or code yet.
- Development tools on your PC (Go, Node, PostgreSQL, Docker, Git) not checked yet: needs a local command run, planned for Day 4.
- Checked GATE CE geotechnical syllabus coverage against published summaries; official PDF still to be confirmed (D-07).
- Wrote `docs/01-mvp-requirements.md`, `docs/02-system-architecture.md`, `docs/03-database-erd.md`, `docs/04-decisions-for-approval.md`, this tracker and `README.md`.
- Tests: none (documents only).
- Known issues: decisions D-01 to D-14 await approval; D-08 (expert reviewer) has no default.
- Next: Day 2, define user journeys and application modules.

## 90-day tracker

### Days 1–7: Planning and environment

| Day | Task | Status |
|---|---|---|
| 1 | Finalise MVP requirements and scope | ✅ |
| 2 | Define user journeys and application modules | ✅ |
| 3 | Create GitHub repository and project structure | ✅ |
| 4 | Install and configure Go, Node, PostgreSQL and tools | ✅ |
| 5 | Create Go backend and health-check endpoint | ✅ |
| 6 | Create React frontend and API connection | ✅ |
| 7 | Establish design system and navigation | ✅ |

### Days 8–14: Database and backend

| Day | Task | Status |
|---|---|---|
| 8 | Design database schema | ✅ |
| 9 | Implement authentication | ✅ |
| 10 | Implement exam APIs | ✅ |
| 11 | Implement subjects and topics APIs | ✅ |
| 12 | Implement question models and APIs | ✅ |
| 13 | Implement lesson and explanation models | ✅ |
| 14 | Test migrations and database operations | ✅ |

### Days 15–21: Student interface

| Day | Task | Status |
|---|---|---|
| 15 | Registration and login screens | ✅ |
| 16 | Student dashboard | ✅ |
| 17 | Exam selection | ✅ |
| 18 | Education-level selection | ✅ |
| 19 | Subject map | ✅ |
| 20 | Topic details | ✅ |
| 21 | Responsive mobile layout | ✅ |

### Days 22–30: Learning and test engine

| Day | Task | Status |
|---|---|---|
| 22 | Lesson viewer | ✅ |
| 23 | Practice interface | ✅ |
| 24 | Single-answer MCQ | ✅ |
| 25 | Multiple-answer MCQ | ✅ |
| 26 | Numerical-answer questions | ✅ |
| 27 | Timer and question navigation | ✅ |
| 28 | Answer evaluation and explanations | ✅ |
| 29 | Test result and scoring | ✅ |
| 30 | End-to-end learning flow test | ✅ |

### Days 31–38: Gamification and 3D world

| Day | Task | Status |
|---|---|---|
| 31 | XP system, XP transactions and levels | ✅ |
| 32 | Badges and achievements | ✅ |
| 33 | 3D world foundation: scene, Oscar, movement, camera, keyboard + touch | ✅ |
| 34 | World map from the API: Geotechnical region and topic places | ✅ |
| 35 | Walk to a place to open lesson, practice or test | ✅ |
| 36 | Daily missions and streaks in the world | ✅ |
| 37 | Zone bosses (topic tests) as world events | ✅ |
| 38 | 3D performance, phone controls, 2D fallback map, accessibility | ✅ |

### Days 39–45: Personalisation and adaptive difficulty

| Day | Task | Status |
|---|---|---|
| 39 | Store student performance | ✅ |
| 40 | Topic mastery calculation | ✅ |
| 41 | Adaptive difficulty ratings (student skill and question difficulty) | ✅ |
| 42 | Adaptive practice and Mistake Library | ✅ |
| 43 | Spaced revision with formula and graph cards | ✅ |
| 44 | Weak-topic recommendations and progress dashboard | ✅ |
| 45 | Test mastery, adaptivity and reward calculations | ✅ |

### Days 46–53: Admin and content

| Day | Task | Status |
|---|---|---|
| 46 | Admin authentication | ✅ |
| 47 | Subject and topic management | ✅ |
| 48 | Lesson editor | ✅ |
| 49 | Question editor | ✅ |
| 50 | CSV import | ✅ |
| 51 | Question review and approval | ✅ |
| 52 | Add initial Geotechnical content | ⚠️ tools ready; content must come from an expert author and Abhilasha |
| 53 | Validate content and question rendering | ✅ |

### Days 54–60: MVP release

| Day | Task | Status |
|---|---|---|
| 54 | Functional testing | ✅ |
| 55 | Security testing | ✅ |
| 56 | Responsive testing | ✅ |
| 57 | Performance improvements | ✅ |
| 58 | Staging deployment | ⚠️ deploy files built and tested; needs a server and domain |
| 59 | Critical bug fixes | ✅ |
| 60 | Private MVP release | ⚠️ invite-only mode ready; needs hosting |

### Days 61–75: Pilot

| Day | Task | Status |
|---|---|---|
| 61 | Recruit pilot students | ⚠️ needs Abhishek to recruit students |
| 62 | Test onboarding | ⚠️ needs pilot students |
| 63 | Review content quality | ⚠️ report and quality tools ready; needs content and Abhilasha |
| 64 | Measure mission completion | ✅ measurement built (no data yet) |
| 65 | Review mistake data | ✅ measurement built (no data yet) |
| 66 | Improve mastery calculations | ✅ formula editable with versions |
| 67 | Improve recommendations | ✅ |
| 68 | Add question reporting | ✅ |
| 69 | Improve game balance | ✅ balance report and editable XP rules |
| 70 | Test leaderboards | ✅ |
| 71 | Interview Hall (reviewed interview questions) | ✅ (questions need expert answers) |
| 72 | AI tutor prototype behind a switch (reviewed content only) | ✅ off by default |
| 73 | Measure returning users | ✅ measurement built (no data yet) |
| 74 | Fix priority issues | ⚠️ needs pilot findings |
| 75 | Conduct pilot review | ⚠️ template ready; needs the pilot |

### Days 76–90: Expansion and launch

| Day | Task | Status |
|---|---|---|
| 76 | Review Geotechnical content coverage | ✅ coverage report |
| 77 | Add more practice sets | ⚠️ needs expert-written questions (CSV import ready) |
| 78 | Add verified GATE PYQ tagging | ✅ tagging with year + rights rule |
| 79 | Add exam-year and syllabus versioning | ✅ |
| 80 | Build additional subject templates | ✅ subject copy from template |
| 81 | Polish the 3D world from pilot feedback | ✅ emotions, expressions, mentors, guardians, vibration (pilot feedback still to come) |
| 82 | Expand Interview Hall content (expert-reviewed) | ⚠️ needs expert-reviewed answers |
| 83 | AI tutor safety and accuracy review | ✅ docs/13 |
| 84 | Plan phase 2: other Civil subjects as new world regions | ✅ docs/14 |
| 85 | Review infrastructure and backups | ✅ docs/09 + backup scripts |
| 86 | Add privacy policy and terms | ⚠️ drafts ready; need a lawyer |
| 87 | Build public landing page | ✅ |
| 88 | Create demo tests and missions | ✅ demo cards + interview questions, 3 new missions, mission links |
| 89 | Complete release checklist | ✅ preflight command + docs/16 (people's items ⚠️) |
| 90 | Public MVP launch | ⚠️ launch plan, smoke test ready; waits on hosting, domain, content, lawyer |
