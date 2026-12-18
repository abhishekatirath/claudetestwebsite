# Engineering Quest — User Journeys (Day 2)

Status: **Draft for approval**. Each journey lists the steps, the screen used
(numbers match the 20 screens in the brief), the API calls, and what the
system does behind the scenes. "S#" = screen number.

| S# | Screen | S# | Screen |
|---|---|---|---|
| 1 | Landing page | 11 | Question practice |
| 2 | Registration | 12 | Timed test |
| 3 | Login | 13 | Test result |
| 4 | Student onboarding | 14 | Mistake Library |
| 5 | Exam selection | 15 | Daily Missions |
| 6 | Education-level selection | 16 | Achievement Centre |
| 7 | Student dashboard | 17 | Leaderboards |
| 8 | Subject map | 18 | Student profile |
| 9 | Chapter and topic page | 19 | Admin dashboard |
| 10 | Lesson viewer | 20 | Content management system |

---

## Student journeys

### J1. First visit to first practice question (target: under 3 minutes)

1. **S1 Landing**: reads value proposition, clicks *Start free*.
2. **S2 Registration**: name, email, password (min 10 chars), accepts terms. `POST /auth/register` → verification email sent; student can continue straight away with limited access until verified (decision: verification required before appearing on leaderboards).
3. **S4 Onboarding** (wizard, 4 steps, can go back):
   1. **S5** choose exam → `GET /exams` (only GATE CE active in MVP; others show "coming soon").
   2. **S6** choose education level → `GET /exams/{id}/levels` (Diploma, B.Tech, M.Tech, Graduate/working).
   3. Choose track and target exam date (e.g. "GATE CE 2027").
   4. Daily study time (15 / 30 / 60 / 90+ min) and a 5-question **diagnostic** (optional, skippable).
   `PATCH /me/preferences` saves choices. Diagnostic answers seed `topic_mastery`.
4. **S7 Dashboard** shows: today's missions, level and XP bar, streak, "continue where you left off", weakest topics.
5. Student clicks the first mission → goes to **S10** or **S11**.

*Edge cases*: email already registered → generic message, no account leak; abandons onboarding → resumes at the same step on next login.

### J2. Learn a topic (map → lesson → practice)

1. **S8 Subject map**: Geotechnical Engineering world; chapters are regions; topics are missions with state *locked / available / in progress / mastered*. `GET /subjects/{id}/map` returns state per topic for this student.
2. **S9 Topic page**: learning objectives, lessons, practice sets, topic test (boss), mastery ring, prerequisites.
3. **S10 Lesson viewer**: Markdown + KaTeX, diagrams, "Key formulas" box, 2–3 check questions at the end. `POST /lessons/{id}/complete` only accepted after minimum reading time and check answered → XP for lesson.
4. **S11 Practice**: one question at a time. `GET /practice/next?topic=` returns a question **without** the answer. Student answers → `POST /practice/answers` → server evaluates, returns correct/incorrect, correct answer, explanation, XP earned, mastery change.
5. Wrong answer → student is asked "Why do you think you got it wrong?" (7 categories + "not sure") → creates a **mistake record**.
6. Topic mastery crosses threshold → toast "Mission complete", next topic unlocks on the map.

### J3. Timed topic test / sectional test / mock ("boss battle")

1. From **S9** or **S7** the student opens a test card: duration, number of questions, marking scheme, attempts so far.
2. *Start* → `POST /tests/{id}/attempts` → server sets `started_at`, `deadline_at`.
3. **S12 Timed test**: question palette (not visited / answered / marked for review / answered + marked), timer from server deadline, MCQ/MSQ/NAT inputs, on-screen numeric keypad for NAT (like GATE), save-and-next. Each change `PATCH /attempts/{id}` (autosave; survives refresh).
4. Submit or timer ends → `POST /attempts/{id}/submit`. Late saves rejected.
5. **S13 Result**: score with negative marks, accuracy, time per question, topic-wise breakdown, comparison with own previous attempt, all solutions and explanations, XP and badges earned, "add to revision".

### J4. Defeat a Mistake Monster

1. **S14 Mistake Library**: list of open mistakes grouped by topic and category, with count of "monsters" per topic.
2. Student opens one: original question, their answer, correct answer, explanation (must be opened; `explanation_viewed_at` set).
3. Student can recategorise the mistake.
4. *Fight* → 2 follow-up questions on the same topic and concept tag (`context=mistake_followup`).
5. Both correct → status `defeated`, XP awarded, monster shown as defeated. Any wrong → stays open, a new follow-up is scheduled.

### J5. Daily missions and streak

1. At first visit of the day (student's time zone) the server generates 3–5 missions if none exist for today: e.g. *Revise Consolidation (due)*, *Defeat 2 Shear Strength mistakes*, *10 timed questions in Permeability*, *Read lesson: Flow nets*.
2. **S15 Daily Missions** shows progress bars; progress updates automatically from responses and lesson completions (no "claim" button abuse).
3. Completing ≥ 1 meaningful activity keeps the streak; all missions → bonus XP (once per day).

### J6. Track progress and revise

1. **S7 / S18** progress: mastery per chapter, accuracy and speed trends, retention, study time, XP history (read-only).
2. Revision scheduler places mastered topics on 1 / 3 / 7 / 15 / 30-day intervals; due revisions appear as missions.
3. Recommendations panel lists the rule that triggered each suggestion ("Accuracy below 50% after 12 attempts: re-read lesson").

### J7. Achievements and leaderboards

1. **S16 Achievement Centre**: earned and locked badges with clear criteria and progress.
2. **S17 Leaderboards**: weekly tabs Accuracy, Improvement, Consistency, Mastery, Challenge; minimum attempts to qualify shown; student's own rank always visible; opt-out in profile.

### J8. Account

1. **S3 Login**: email + password, rate-limited; "forgot password" email link.
2. **S18 Profile**: display name, exam and level (can change, which re-scopes the map), study time, leaderboard visibility, change password, log out of all devices, download/delete my data (MVP: request by email).

### J9. Report a problem

From **S11**, **S12** (after submit) or **S13**: *Report question* → reason (wrong answer, typo, unclear, diagram issue, other) + details → `POST /questions/{id}/reports`. Student sees "Thanks, our reviewers will check it."

---

## Staff journeys

### J10. Author creates content (S20)

1. Author logs in → **S19** shows "My drafts", "Changes requested".
2. **S20** → Catalogue: pick exam → subject → chapter → topic (creates topic if allowed).
3. Create lesson: editor with live Markdown + KaTeX preview, image upload with licence fields, learning level, difficulty, objective, est. time.
4. Create question: type (MCQ/MSQ/NAT), stem, options or numeric range + units, explanation, difficulty, level, objective, topic(s), tags, source, exam year, copyright status. Live student preview.
5. Or **CSV import**: download template, upload, see row-by-row validation; valid rows become drafts.
6. *Submit for review* → status `in_review`.

### J11. Reviewer approves content

1. Reviewer queue in **S20**: filter by subject, type, author.
2. Opens item: student preview, answer check, explanation, source and rights fields.
3. Decision: *Approve* or *Request changes* with comments (stored in `content_reviews`). Reviewer cannot approve their own content.
4. Approved items can be published by admin (or reviewer, if granted) → visible to students.

### J12. Admin runs the platform

1. **S19 Admin dashboard**: content counts by status, open reports, active students (7-day), error rates.
2. Manage exams, education levels, tracks, syllabi, scoring rules, levels, XP rules, badge definitions, mastery config.
3. Reported-error queue: open report → fix (creates a new question version) or reject with note → reporter notified in-app.
4. Unpublish content immediately if a serious error is found; past attempts keep their frozen version.
5. Manage users and roles; every change goes to `audit_log`.
