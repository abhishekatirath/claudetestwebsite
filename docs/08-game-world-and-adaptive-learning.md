# Game world and adaptive learning plan (proposal, 18 Dec 2026)

Status: **approved 18 Dec 2026: Option A, build within the 90 days** (decision D-17). The 90-day tracker in `PROJECT_PROGRESS.md` is updated.

## 1. The product owner's vision

> "This game will be pokemon/GTA style 3d game in which a character has to
> move to place to learn and give tests which will be ai based as per the
> level of the student the difficulty will adjust and help student remember
> concepts, formulas, tests, graphs, theories and prepare them for interviews."

Translated into features:

| Vision | Feature |
|---|---|
| 3D character moves between places | A 3D explorable world. Each subject is a region; each topic is a place (lab, site, quarry, dam…). Walking to a place opens its lesson, practice or test. |
| Creature-collecting / open-world feel | Genre inspiration only: exploration, collecting badges, zone bosses, missions. **All names, characters, maps and art are original.** No Pokémon or GTA names, creatures, characters, vehicles, maps, music or art are used or imitated. |
| Tests adjust to the student's level | Adaptive difficulty engine: a skill rating per student per topic and a difficulty rating per question; the next question is picked near the student's level. Works **without** an AI API (rule-based, explainable). |
| Help remember concepts, formulas, graphs, theories | Spaced-repetition revision (already in the schema: `revision_schedules`), formula cards, graph-reading questions, Mistake Library. |
| Interview preparation | An "Interview Hall" mode with reviewed viva/interview questions and model answers (PSU and M.Tech interviews). Later an optional AI interviewer that only uses reviewed material. |
| "AI based" | Two layers: (1) adaptive engine (no AI API, built in the 90 days); (2) optional AI tutor / AI interviewer behind a switch, only after the core platform is stable, only using reviewed content, never inventing answers. |

The brief's rules still hold: the platform must work without AI; generated
content is never shown as official; technical content is reviewed by the
subject expert (Abhilasha, D-08) before students see it.

## 2. How the 3D world fits the architecture

Nothing already built changes. The 3D world is another **client** of the same
Go API:

```
          PostgreSQL
              │
        Go API (/api/v1)  ← auth, exams, topics, questions, attempts, XP, mastery
          │           │
  2D web app       3D world (same React app, route /world)
  (phones,         React Three Fiber + drei, lazy-loaded,
   low-end PCs,    only downloaded when the student opens it
   accessibility)
```

- **Tech:** React Three Fiber (React renderer for three.js) with `@react-three/drei`
  helpers and a light physics/character controller. It sits inside the
  existing Vite + React + TypeScript app, so login, API calls and the
  lesson/question components are reused. The question and lesson panels open
  as normal 2D overlays on top of the 3D scene.
- **Data-driven world:** regions and places come from the database (subjects
  and topics, plus a small `world_places` table with position and model), so
  a new exam or subject gets a new region without code changes.
- **Art:** simple low-poly original models (free CC0 asset packs, credited) and
  Oscar as the player character. No copied characters or maps.
- **Fallback:** the 2D map stays available. Many students use phones or
  low-end laptops; the 3D world must never be the only way to learn.
- **Performance targets:** first 3D load under ~5 MB, 30+ fps on an
  integrated-GPU laptop, touch controls on phones.

## 3. How adaptive difficulty works (no AI API needed)

- Every question gets a difficulty rating (starts from the author's
  easy/medium/hard tag). Every student gets a skill rating per topic.
- After each answer both ratings move a little (an Elo-style update, the same
  idea chess ratings use). Right answers to hard questions raise skill more.
- The next practice question is chosen so the student has roughly a 60–75%
  chance of getting it right, with some review of earlier mistakes mixed in.
- Mastery (D-10) and spaced repetition decide when a topic or formula comes
  back for revision.
- Everything is explainable to the student ("You are getting this one because
  you missed a similar consolidation question 3 days ago").

## 4. Options for the 90-day plan

### Option A (recommended): build the 3D world inside the 90 days

Keep Days 11–30 (content and learning engine; the world needs these APIs).
Then:

| Days | Was | Becomes |
|---|---|---|
| 31–32 | XP, XP transactions, levels, badges (4 days) | XP + levels (31), badges and achievements (32) |
| 33 | Badges | 3D foundation: scene, Oscar, walk/run, camera, keyboard + touch |
| 34 | Daily missions | World map from the API: Geotechnical region, topic places |
| 35 | Subject progression map | Walk to a place → lesson / practice / test panel opens |
| 36 | Boss battles | Missions and streaks shown in the world |
| 37 | Streaks | Zone bosses (topic tests) as world events |
| 38 | — | Performance, phone controls, 2D fallback, accessibility |
| 39–45 | Personalisation | Adaptive engine: ratings (41), adaptive practice (42), spaced revision with formula and graph cards (43), recommendations + progress (44), tests (45) |
| 46–60 | Admin, content, release | Unchanged |
| 71–72 | Weekly challenges, squad prototype | Interview Hall (reviewed interview questions) and AI tutor prototype behind a switch |
| 81–84 | Define Structural, Fluid, Environmental, Transportation content | Moved to phase 2; replaced by world polish, interview content, AI tutor safety review |

Cost: other Civil subjects slip to after Day 90; the 3D world is a first
version (one region, simple art), not a full open world.

### Option B: keep the 90 days as they are, 3D world and AI in phase 2 (Days 91–130)

The 2D platform launches on Day 90 as planned; the 3D world and AI tutor are
built afterwards on the same API. Safer, but the game feel the vision describes
arrives about six weeks later.

### Option C: 3D world first

Start the 3D world now (Days 11–20) before the content and test engine.
Not recommended: the world would have nothing real to show, and questions,
scoring and mastery would be rushed.
