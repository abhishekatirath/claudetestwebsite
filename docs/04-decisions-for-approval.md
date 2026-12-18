# Decisions needing product-owner approval (Day 1)

I have chosen a sensible default for each. Reply "approve all" or name the ones to change.

| ID | Decision | Default I chose | Why it matters |
|---|---|---|---|
| D-01 | Database access library | **sqlc** (not GORM) | Fixed for the whole project |
| D-02 | Login method for MVP | Email + password, email verification, no social login | Social login adds setup later |
| D-03 | Session design | 15-min access token + refresh token in httpOnly cookie | Security vs convenience |
| D-04 | GitHub repository | New **private** repo `engineering-quest` in your account (Day 3). Needs GitHub connected to Claude | Where code lives |
| D-05 | Hosting for staging/production | Decide by Day 55. Proposal: managed container host + managed PostgreSQL with daily backups (e.g. Render, Railway, Fly.io or AWS Lightsail). Budget needed | Monthly cost |
| D-06 | Development machine | Your Windows PC with Docker Desktop, Go, Node 20 LTS, Git (checked on Day 4) | Day 4 install steps |
| D-07 | Syllabus source | Use the official GATE CE syllabus PDF for the target year (likely GATE 2027); summaries used on Day 1 | Content coverage |
| D-08 | Subject-matter reviewer | **Answered 18 Dec 2026: Abhilasha** reviews and approves all technical content (lessons, questions, explanations, syllabus mapping) before publication | Nothing publishes without the reviewer's approval |
| D-09 | GATE scoring defaults | MCQ −1/3 and −2/3 negative marks; MSQ and NAT no negative; no partial marks for MSQ | Stored as data, easy to change |
| D-10 | Mastery formula v1 | 60% recent accuracy (last 10), 25% overall accuracy, 15% speed (full marks up to the expected time, zero at twice it), multiplied by a confidence factor min(1, attempts ÷ 10) added on Day 40; "mastered" at ≥ 80% with ≥ 15 attempts | Unlocks and recommendations |
| D-11 | Leaderboard privacy | Show display name only, students can opt out | Student privacy |
| D-12 | Existing prototype game | Keep `oscar-geo-quest.html` as a separate demo; import its ~50 questions as drafts for expert review | Reuse vs discard |
| D-13 | UI languages | English only in MVP; schema supports Hindi later | Scope |
| D-14 | Pilot size | 20–50 students (Days 61–75) | Recruiting effort |

## Decisions added later

| ID | Decision | Answer | Date |
|---|---|---|---|
| D-15 | Education levels per exam | GATE CE is offered to B.Tech/B.E., M.Tech/M.E. and graduates, **not Diploma**. Diploma will be used for SSC JE-type exams when they are added. | 18 Dec 2026 |
| D-16 | Product vision: 3D world and adaptive AI | The game becomes a 3D explorable world (genre inspired by creature-collecting and open-world games, but entirely original names, characters and art): Oscar moves to places to learn and take tests; difficulty adapts to the student's level; it helps remember concepts, formulas, graphs and theories and prepares for interviews. See `docs/08-game-world-and-adaptive-learning.md`. | 18 Dec 2026 |
| D-17 | Where the 3D world and AI fit in the 90 days | Proposed: build a first 3D world in Days 33–38 and the adaptive engine in Days 39–45; AI tutor and Interview Hall prototypes in the pilot; other Civil subjects move after Day 90. **Chosen: build within the 90 days.** | 18 Dec 2026 |

