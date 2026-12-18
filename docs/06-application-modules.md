# Engineering Quest — Application Modules (Day 2)

Status: **Draft for approval**. Builds on the architecture in
`02-system-architecture.md`.

## 1. Backend modules (Go, `backend/internal/...`)

| Module | Owns tables | Provides | Depends on | Built on days |
|---|---|---|---|---|
| `platform` | — | config, logger, DB pool, HTTP server, middleware, errors, clock, IDs | — | 5 |
| `auth` | users, roles, user_roles, refresh_tokens, student_profiles | register, login, refresh, logout, current user, role checks | platform | 9 |
| `catalog` | exams, education_levels, exam_levels, tracks, syllabi, subjects, syllabus_subjects, chapters, topics | read catalogue, subject map structure | platform | 10–11 |
| `content` | lessons, questions, options, numeric answers, explanations, passages, sources, tags, media_assets, content_reviews, question_reports | student-safe question views, admin CRUD, review workflow, CSV import | catalog | 12–13, 47–53 |
| `assessment` | scoring_rules, tests, test_sections, test_questions, test_attempts, responses | evaluate answer, practice flow, timed attempts, scoring, results | content | 23–29 |
| `mastery` | topic_mastery, mastery_config, revision_schedules | update mastery after a response, recommendations, revision due list | assessment (events) | 39–45 |
| `mistakes` | mistake_records | create on wrong answer, categorise, follow-ups, defeat | assessment, content | 41 |
| `gamification` | xp_rules, xp_transactions, levels, user_progress, badges, user_badges, achievements, user_achievements | award XP (idempotent), levels, streaks, badges | assessment, mastery, mistakes (events) | 31–38 |
| `missions` | mission_templates, user_missions | daily generation, progress tracking | mastery, mistakes, gamification | 35 |
| `leaderboard` | leaderboard_periods, leaderboard_entries | weekly snapshots per category | assessment, mastery, gamification | 70 |
| `admin` | audit_log | dashboard stats, user/role management, report queue | all (read) | 46–53 |

> Change from Day 1: I merged "practice" and "tests" into one **`assessment`**
> module, because both evaluate the same answers with the same scoring code.
> A practice session is just an untimed attempt.

### How modules talk: domain events (in-process)

After a response is saved, `assessment` publishes an event inside the same
database transaction. Listeners run in order:

```
AnswerSubmitted ─┬─► mastery.Update         (topic mastery, revision schedule)
                 ├─► mistakes.RecordIfWrong
                 ├─► gamification.AwardXP   (idempotent, capped)
                 └─► missions.UpdateProgress
LessonCompleted ─┬─► gamification.AwardXP
                 └─► missions.UpdateProgress
MistakeDefeated ─┴─► gamification.AwardXP ─► missions.UpdateProgress
AttemptSubmitted ─► mastery, gamification (badges), missions
```

This is a simple Go interface (`events.Bus`), not a message broker. If one
listener fails, the whole transaction rolls back, so XP can never be given
for an answer that was not saved.

### Background jobs (in-process scheduler)

| Job | When | Module |
|---|---|---|
| Close expired test attempts | every minute | assessment |
| Mark revisions due | daily 00:30 IST | mastery |
| Weekly leaderboard snapshot | Monday 00:15 IST | leaderboard |
| Clean expired refresh tokens | daily | auth |

Daily missions are generated lazily on the student's first request of the day,
so no job is needed.

## 2. Frontend modules (React, `frontend/src/features/...`)

| Feature folder | Screens | Main API |
|---|---|---|
| `marketing` | S1 Landing | — |
| `auth` | S2 Register, S3 Login, forgot/reset password | /auth/* |
| `onboarding` | S4 Onboarding, S5 Exam, S6 Level | /exams, /me/preferences |
| `dashboard` | S7 Dashboard | /me, /missions/today, /progress |
| `learn` | S8 Subject map, S9 Topic, S10 Lesson | /subjects/{id}/map, /topics/{id}, /lessons/{id} |
| `practice` | S11 Practice | /practice/* |
| `tests` | S12 Timed test, S13 Result | /tests/*, /attempts/* |
| `mistakes` | S14 Mistake Library | /mistakes |
| `missions` | S15 Daily Missions | /missions/today |
| `achievements` | S16 Achievement Centre | /achievements |
| `leaderboards` | S17 Leaderboards | /leaderboards/{kind} |
| `profile` | S18 Profile | /me |
| `admin` | S19 Admin dashboard, S20 CMS | /admin/* |

Shared: `components/` (Button, Card, ProgressBar, XPBar, Badge, QuestionRenderer,
MathText, Timer, QuestionPalette, EmptyState, Modal), `lib/api` (typed client
generated from OpenAPI), `lib/auth` (session), `app/` (router, layout, route guards).

## 3. Routes

| Route | Screen | Access |
|---|---|---|
| `/` | Landing | public |
| `/register`, `/login`, `/forgot-password`, `/reset-password` | Auth | public (redirect if logged in) |
| `/onboarding/*` | Onboarding steps | student |
| `/app` | Dashboard | student |
| `/app/map/:subjectId` | Subject map | student |
| `/app/topics/:topicId` | Topic page | student |
| `/app/lessons/:lessonId` | Lesson viewer | student |
| `/app/practice/:topicId` | Practice | student |
| `/app/tests/:testId`, `/app/attempts/:attemptId` | Timed test | student |
| `/app/attempts/:attemptId/result` | Result | student (own) |
| `/app/mistakes` | Mistake Library | student |
| `/app/missions` | Daily Missions | student |
| `/app/achievements` | Achievement Centre | student |
| `/app/leaderboards` | Leaderboards | student |
| `/app/profile` | Profile | student |
| `/admin` | Admin dashboard | author, reviewer, admin |
| `/admin/content/*` | CMS | author, reviewer, admin (actions vary) |
| `/admin/catalog/*`, `/admin/users`, `/admin/settings` | Catalogue, users, rules | admin |

## 4. Permissions matrix

| Action | Student | Author | Reviewer | Admin |
|---|---|---|---|---|
| Read published content, practise, take tests | ✅ | ✅ | ✅ | ✅ |
| See own progress, mistakes, missions | ✅ | ✅ | ✅ | ✅ |
| Change own XP / marks / mastery | ❌ | ❌ | ❌ | ❌ (system only) |
| Report a question | ✅ | ✅ | ✅ | ✅ |
| Create / edit drafts | ❌ | ✅ (own) | ✅ | ✅ |
| Import CSV | ❌ | ✅ | ✅ | ✅ |
| Approve / request changes | ❌ | ❌ | ✅ (not own) | ✅ |
| Publish / unpublish | ❌ | ❌ | configurable | ✅ |
| Manage exams, levels, rules, users, roles | ❌ | ❌ | ❌ | ✅ |
| View admin dashboard | ❌ | limited | limited | ✅ |

Enforced on the server by middleware (`RequireRole`) and in services
(ownership checks). The frontend hides buttons too, but that is only cosmetic.

## 5. MVP build order (dependency view)

```
platform → auth → catalog → content → assessment → mastery → mistakes
                                                 ↘ gamification → missions → leaderboard
                                     admin/CMS (Days 46–53) uses content + catalog
```

This matches the 90-day schedule; no change to the day plan is needed.
