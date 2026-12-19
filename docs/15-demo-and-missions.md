# 15 · Demo content and daily missions (Day 88)

Status: **built and tested.** Demo content is arithmetic and general placeholders
marked `[DEMO]`. It is **not** engineering content and must never reach students.
Real Geotechnical content comes only from authors, reviewed by Abhilasha (docs/11).

## Demo content (`go run ./cmd/devseed`)

From the `backend` folder, on a development database only (it refuses `APP_ENV=production`):

| Command | What it does |
|---|---|
| `go run ./cmd/devseed` | Adds (or refreshes) demo content in Region 1's three topics |
| `go run ./cmd/devseed remove` | Deletes all demo content and any student answers to it |

It adds, per topic: 1 lesson, 8 questions (single choice, multiple choice, numeric),
3 revision cards (formula, concept, definition). It also adds 2 general Interview Hall
questions. That is enough to try every screen: lessons, practice, Mistake Library,
topic tests, the Region 1 boss, revision cards, Interview Hall and all daily missions.

## Daily missions

Each student gets a fresh set every day (in their own time zone). New in Day 88:
a mission is only offered when it can be finished that day.

| Mission | XP | Offered when | Link on the Missions page |
|---|---|---|---|
| Answer 5 practice questions | 20 | always | Pick a topic |
| Get 3 answers right | 20 | always | Pick a topic |
| Complete a lesson | 15 | always | Pick a topic |
| Submit a topic test | 25 | always | Choose a test |
| Review 3 revision cards (new) | 15 | 3+ cards are due, or new in topics the student has started | Open revision cards |
| Defeat a mistake (new) | 20 | the student has an open mistake | Open Mistake Library |
| Practise an interview question (new) | 10 | Interview Hall has a published question | Open Interview Hall |

Finishing every mission of the day pays the "all missions" bonus. Mission XP rewards can be
changed in the database table `mission_templates`; set `is_active = false` to switch one off.

## 10-minute demo walkthrough (for showing the app to someone)

1. Start the database, API and web app (README › Run locally), then `go run ./cmd/devseed`.
2. Register a new student, choose GATE Civil Engineering › B.Tech.
3. **Dashboard** → "What to study next" and today's missions.
4. **World** → walk Oscar to Region 1; watch his mood change; open *Three-phase system*.
5. **Lesson** → read, Mark complete → XP, Bookworm badge, mission progress.
6. **Practice** → answer a few, get one wrong on purpose → it appears in the **Mistake Library**.
7. **Timed topic test** → submit → result with explanations.
8. **Missions** → links take you to revision cards, Mistake Library and Interview Hall.
9. **Interview Hall** → practise a question, rate confidence, see the model answer.
10. Staff view: grant yourself `admin` (`go run ./cmd/admin grant-role you@example.com admin`) and open `/admin`.

Afterwards: `go run ./cmd/devseed remove`.

## Tests

- Backend: `internal/revision/missions_test.go` (missions appear only when possible; cards,
  interview and mistake actions complete them; a mistake defeated as the first action of a day
  still counts), `internal/devseed` (cards and interview questions labelled, not doubled, removed).
- Frontend: `src/features/game/missions.test.tsx` (links, finished missions have none).
- Browser: `e2e/tests/daily-missions.spec.ts` on desktop and phone.
