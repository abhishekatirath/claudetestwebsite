# Engineering Quest — Database Entity-Relationship Plan (Day 1)

Status: **Draft for approval**. Final SQL migrations are written on Day 8.

Conventions: PostgreSQL 16, `uuid` primary keys (`gen_random_uuid()`),
`created_at`/`updated_at` timestamps, `snake_case`, soft-delete via
`archived_at` where content must stay for history. Enumerations are lookup
tables when admins must edit them, PostgreSQL enums when fixed.

## 1. Diagram (main relationships)

```mermaid
erDiagram
  users ||--o{ user_roles : has
  roles ||--o{ user_roles : grants
  users ||--o| student_profiles : has
  exams ||--o{ exam_levels : offers
  education_levels ||--o{ exam_levels : used_by
  exams ||--o{ syllabi : versions
  syllabi ||--o{ syllabus_subjects : includes
  subjects ||--o{ syllabus_subjects : in
  subjects ||--o{ chapters : contains
  chapters ||--o{ topics : contains
  topics ||--o{ lessons : teaches
  topics ||--o{ question_topics : tagged
  questions ||--o{ question_topics : tagged
  question_types ||--o{ questions : formats
  questions ||--o{ question_options : has
  questions ||--o| question_numeric_answers : has
  questions ||--o{ question_explanations : explained_by
  sources ||--o{ questions : provides
  questions ||--o{ question_tags : has
  tags ||--o{ question_tags : labels
  passages ||--o{ questions : groups
  tests ||--o{ test_sections : has
  test_sections ||--o{ test_questions : has
  questions ||--o{ test_questions : used_in
  scoring_rules ||--o{ tests : scores
  users ||--o{ test_attempts : takes
  tests ||--o{ test_attempts : attempted
  test_attempts ||--o{ responses : contains
  questions ||--o{ responses : answered
  users ||--o{ topic_mastery : has
  topics ||--o{ topic_mastery : measured
  responses ||--o| mistake_records : may_create
  users ||--o{ revision_schedules : has
  users ||--o{ user_missions : assigned
  mission_templates ||--o{ user_missions : instantiates
  users ||--o{ xp_transactions : earns
  xp_rules ||--o{ xp_transactions : applied
  levels ||..o{ users : reached
  badges ||--o{ user_badges : awarded
  achievements ||--o{ user_achievements : unlocked
  leaderboard_periods ||--o{ leaderboard_entries : ranks
  content_reviews }o--|| users : by_reviewer
  question_reports }o--|| questions : about
```

## 2. Entities

### Identity and access
| Table | Key columns |
|---|---|
| `users` | id, email (unique, citext), password_hash, display_name, status, email_verified_at, last_login_at |
| `roles` | id, code (`student`, `author`, `reviewer`, `admin`) |
| `user_roles` | user_id, role_id |
| `refresh_tokens` | id, user_id, token_hash, expires_at, revoked_at |
| `student_profiles` | user_id, exam_id, education_level_id, track_id, target_exam_date, daily_minutes, language |

### Exam catalogue (generic, multi-exam)
| Table | Key columns |
|---|---|
| `exams` | id, code (`GATE_CE`), name, body (e.g. IIT organising institute), language_default, is_active |
| `education_levels` | id, code (`diploma`, `btech`, `mtech`), name |
| `exam_levels` | exam_id, education_level_id |
| `tracks` | id, exam_id, name (e.g. "GATE CE 2027 full prep") |
| `syllabi` | id, exam_id, version_label (e.g. "2027"), source_url, verified_at, verified_by |
| `subjects` | id, code, name, description (reusable across exams) |
| `syllabus_subjects` | syllabus_id, subject_id, weight_hint, sort_order |
| `chapters` | id, subject_id, name, sort_order, unlock_mastery_threshold |
| `topics` | id, chapter_id, name, learning_objectives, sort_order, expected_time_sec |

### Content
| Table | Key columns |
|---|---|
| `lessons` | id, topic_id, title, body_md, learning_level, difficulty, est_minutes, author_id, source_id, review_status, version, published_at |
| `question_types` | code: `mcq_single`, `mcq_multi`, `numeric`, `assertion_reason`, `match`, `passage` |
| `difficulty` | enum: `1` very easy … `5` very hard |
| `questions` | id, type_code, stem_md, marks_hint, difficulty, learning_level, learning_objective, units, language, passage_id, source_id, exam_year, is_official_pyq, copyright_status, author_id, review_status, version, published_at |
| `question_options` | id, question_id, label, body_md, is_correct, sort_order, match_group (for match questions) |
| `question_numeric_answers` | question_id, min_value, max_value, units, decimal_places |
| `question_explanations` | id, question_id, body_md, author_id, version |
| `passages` | id, body_md (for passage/data-based groups) |
| `sources` | id, kind (`team`, `book`, `official_pyq`, `contributor`), name, citation, permission_status, licence_notes |
| `tags`, `question_tags`, `question_topics` | many-to-many tagging (exam, year, concept) |
| `media_assets` | id, url, alt_text, licence, owner, used_by_type, used_by_id |
| `content_reviews` | id, entity_type, entity_id, version, reviewer_id, decision, comments, decided_at |
| `question_reports` | id, question_id, user_id, reason, details, status, resolved_by |

`review_status` values: `draft`, `in_review`, `changes_requested`,
`approved`, `published`, `unpublished`. `is_official_pyq` may only be true when
`source.kind = 'official_pyq'` and `copyright_status` is cleared (check
constraint).

### Tests and attempts
| Table | Key columns |
|---|---|
| `scoring_rules` | id, exam_id, name, per-type JSON (marks, negative marks, partial credit) |
| `tests` | id, kind (`practice`, `topic`, `sectional`, `mock`, `weekly_challenge`), title, exam_id, duration_sec, scoring_rule_id, status, opens_at, closes_at |
| `test_sections`, `test_questions` | ordering, marks per question |
| `test_attempts` | id, user_id, test_id, started_at, submitted_at, deadline_at, status, score, max_score |
| `responses` | id, attempt_id (nullable for free practice), user_id, question_id, question_version, answer_json, is_correct, marks_awarded, time_spent_ms, answered_at, context (`practice`/`test`/`revision`/`mistake_followup`) |

### Learning model
| Table | Key columns |
|---|---|
| `topic_mastery` | user_id, topic_id, attempts, correct, recent_correct_10, avg_time_ratio, mastery_score, retention_score, last_practised_at, mastered_at |
| `mastery_config` | versioned thresholds and weights (configurable, testable) |
| `mistake_records` | id, user_id, response_id, question_id, topic_id, category (`conceptual`, `calculation`, `formula`, `misreading`, `time_management`, `guessing`, `forgotten`, `uncategorised`), status (`open`, `reviewing`, `defeated`), followups_required, followups_correct, explanation_viewed_at |
| `revision_schedules` | user_id, topic_id, interval_days, due_on, last_result |

### Gamification
| Table | Key columns |
|---|---|
| `xp_rules` | code, base_xp, multipliers JSON, daily_cap, cooldown_hours, is_active |
| `xp_transactions` | id, user_id, rule_code, amount, source_type, source_id (unique per rule+source to prevent double award), created_at — **append-only** |
| `levels` | level, xp_required, title |
| `user_progress` | user_id, total_xp, level, current_streak, longest_streak, last_active_date (derived from ledger) |
| `badges`, `user_badges` | badge definitions with criteria JSON; awards |
| `achievements`, `user_achievements` | same pattern, multi-step |
| `mission_templates` | code, kind (`weak_topic`, `mistake`, `revision`, `lesson`, `timed`), params, xp_reward |
| `user_missions` | id, user_id, template_id, for_date, target JSON, progress, status |
| `leaderboard_periods` | id, kind (`accuracy`, `improvement`, `consistency`, `mastery`, `challenge`), starts_on, ends_on, min_attempts |
| `leaderboard_entries` | period_id, user_id, value, rank |
| `audit_log` | actor_id, action, entity, entity_id, diff, at |

## 3. Integrity and anti-cheating rules in the schema

- Unique `(user_id, rule_code, source_type, source_id)` on `xp_transactions` so the same event cannot pay XP twice.
- `responses.question_version` freezes what the student saw.
- `test_attempts` one open attempt per user per test (partial unique index).
- No student-writable columns for XP, marks or mastery; the DB role used by the API is separate from migration and admin-report roles.
- Indexes: `responses(user_id, answered_at)`, `topic_mastery(user_id)`, `questions(review_status)`, `question_topics(topic_id)`, `user_missions(user_id, for_date)`.
