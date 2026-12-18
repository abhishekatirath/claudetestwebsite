# PROJECT_PROGRESS — Engineering Quest

**Days complete: 3 of 90 · Days remaining: 87** · Current: Day 3 done, waiting for approval to start Day 4.

Status key: ✅ done · ⏳ in progress · ⬜ not started · ⚠️ blocked

## Day log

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
| 4 | Install and configure Go, Node, PostgreSQL and tools | ⬜ |
| 5 | Create Go backend and health-check endpoint | ⬜ |
| 6 | Create React frontend and API connection | ⬜ |
| 7 | Establish design system and navigation | ⬜ |

### Days 8–14: Database and backend

| Day | Task | Status |
|---|---|---|
| 8 | Design database schema | ⬜ |
| 9 | Implement authentication | ⬜ |
| 10 | Implement exam APIs | ⬜ |
| 11 | Implement subjects and topics APIs | ⬜ |
| 12 | Implement question models and APIs | ⬜ |
| 13 | Implement lesson and explanation models | ⬜ |
| 14 | Test migrations and database operations | ⬜ |

### Days 15–21: Student interface

| Day | Task | Status |
|---|---|---|
| 15 | Registration and login screens | ⬜ |
| 16 | Student dashboard | ⬜ |
| 17 | Exam selection | ⬜ |
| 18 | Education-level selection | ⬜ |
| 19 | Subject map | ⬜ |
| 20 | Topic details | ⬜ |
| 21 | Responsive mobile layout | ⬜ |

### Days 22–30: Learning and test engine

| Day | Task | Status |
|---|---|---|
| 22 | Lesson viewer | ⬜ |
| 23 | Practice interface | ⬜ |
| 24 | Single-answer MCQ | ⬜ |
| 25 | Multiple-answer MCQ | ⬜ |
| 26 | Numerical-answer questions | ⬜ |
| 27 | Timer and question navigation | ⬜ |
| 28 | Answer evaluation and explanations | ⬜ |
| 29 | Test result and scoring | ⬜ |
| 30 | End-to-end learning flow test | ⬜ |

### Days 31–38: Gamification

| Day | Task | Status |
|---|---|---|
| 31 | XP system | ⬜ |
| 32 | XP transactions | ⬜ |
| 33 | Levels | ⬜ |
| 34 | Badges and achievements | ⬜ |
| 35 | Daily missions | ⬜ |
| 36 | Subject progression map | ⬜ |
| 37 | Boss battles | ⬜ |
| 38 | Streaks and consistency goals | ⬜ |

### Days 39–45: Personalisation

| Day | Task | Status |
|---|---|---|
| 39 | Store student performance | ⬜ |
| 40 | Topic mastery calculation | ⬜ |
| 41 | Mistake Library | ⬜ |
| 42 | Revision scheduler | ⬜ |
| 43 | Weak-topic recommendations | ⬜ |
| 44 | Progress dashboard | ⬜ |
| 45 | Test mastery and reward calculations | ⬜ |

### Days 46–53: Admin and content

| Day | Task | Status |
|---|---|---|
| 46 | Admin authentication | ⬜ |
| 47 | Subject and topic management | ⬜ |
| 48 | Lesson editor | ⬜ |
| 49 | Question editor | ⬜ |
| 50 | CSV import | ⬜ |
| 51 | Question review and approval | ⬜ |
| 52 | Add initial Geotechnical content | ⬜ |
| 53 | Validate content and question rendering | ⬜ |

### Days 54–60: MVP release

| Day | Task | Status |
|---|---|---|
| 54 | Functional testing | ⬜ |
| 55 | Security testing | ⬜ |
| 56 | Responsive testing | ⬜ |
| 57 | Performance improvements | ⬜ |
| 58 | Staging deployment | ⬜ |
| 59 | Critical bug fixes | ⬜ |
| 60 | Private MVP release | ⬜ |

### Days 61–75: Pilot

| Day | Task | Status |
|---|---|---|
| 61 | Recruit pilot students | ⬜ |
| 62 | Test onboarding | ⬜ |
| 63 | Review content quality | ⬜ |
| 64 | Measure mission completion | ⬜ |
| 65 | Review mistake data | ⬜ |
| 66 | Improve mastery calculations | ⬜ |
| 67 | Improve recommendations | ⬜ |
| 68 | Add question reporting | ⬜ |
| 69 | Improve game balance | ⬜ |
| 70 | Test leaderboards | ⬜ |
| 71 | Add weekly challenges | ⬜ |
| 72 | Prototype squad challenges | ⬜ |
| 73 | Measure returning users | ⬜ |
| 74 | Fix priority issues | ⬜ |
| 75 | Conduct pilot review | ⬜ |

### Days 76–90: Expansion and launch

| Day | Task | Status |
|---|---|---|
| 76 | Review Geotechnical content coverage | ⬜ |
| 77 | Add more practice sets | ⬜ |
| 78 | Add verified GATE PYQ tagging | ⬜ |
| 79 | Add exam-year and syllabus versioning | ⬜ |
| 80 | Build additional subject templates | ⬜ |
| 81 | Define Structural Engineering content | ⬜ |
| 82 | Define Fluid Mechanics content | ⬜ |
| 83 | Define Environmental Engineering content | ⬜ |
| 84 | Define Transportation Engineering content | ⬜ |
| 85 | Review infrastructure and backups | ⬜ |
| 86 | Add privacy policy and terms | ⬜ |
| 87 | Build public landing page | ⬜ |
| 88 | Create demo tests and missions | ⬜ |
| 89 | Complete release checklist | ⬜ |
| 90 | Public MVP launch | ⬜ |
