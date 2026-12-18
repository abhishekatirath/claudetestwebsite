-- Day 8: tests, attempts and responses.
-- +goose Up
CREATE TABLE scoring_rules (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id     uuid REFERENCES exams(id) ON DELETE CASCADE,
  name        text NOT NULL,
  -- Per question type: {"mcq_single": {"negative_fraction": 0.3333}, "mcq_multi": {"partial": false}, ...}
  rules       jsonb NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tests (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind             text NOT NULL CHECK (kind IN ('practice', 'topic', 'sectional', 'mock', 'weekly_challenge')),
  title            text NOT NULL,
  exam_id          uuid REFERENCES exams(id),
  subject_id       uuid REFERENCES subjects(id),
  topic_id         uuid REFERENCES topics(id),
  duration_sec     int CHECK (duration_sec > 0),
  scoring_rule_id  uuid REFERENCES scoring_rules(id),
  status           review_status NOT NULL DEFAULT 'draft',
  opens_at         timestamptz,
  closes_at        timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  CHECK (closes_at IS NULL OR opens_at IS NULL OR closes_at > opens_at)
);

CREATE TABLE test_sections (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  test_id     uuid NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
  title       text NOT NULL,
  sort_order  int NOT NULL DEFAULT 0
);

CREATE TABLE test_questions (
  test_id      uuid NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
  section_id   uuid REFERENCES test_sections(id) ON DELETE SET NULL,
  question_id  uuid NOT NULL REFERENCES questions(id),
  marks        numeric(5,2) NOT NULL CHECK (marks > 0),
  sort_order   int NOT NULL DEFAULT 0,
  PRIMARY KEY (test_id, question_id)
);

CREATE TABLE test_attempts (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  test_id       uuid NOT NULL REFERENCES tests(id),
  started_at    timestamptz NOT NULL DEFAULT now(),
  deadline_at   timestamptz,
  submitted_at  timestamptz,
  status        text NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'submitted', 'expired')),
  score         numeric(7,2),
  max_score     numeric(7,2),
  -- Palette state: answered / marked-for-review flags per question, saved by autosave.
  state         jsonb NOT NULL DEFAULT '{}'
);
-- Only one open attempt per student per test.
CREATE UNIQUE INDEX test_attempts_one_open ON test_attempts (user_id, test_id) WHERE status = 'in_progress';

CREATE TABLE responses (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  attempt_id        uuid REFERENCES test_attempts(id) ON DELETE CASCADE,
  user_id           uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  question_id       uuid NOT NULL REFERENCES questions(id),
  question_version  int NOT NULL,
  answer            jsonb NOT NULL,
  is_correct        boolean,
  marks_awarded     numeric(5,2),
  time_spent_ms     int CHECK (time_spent_ms >= 0),
  context           text NOT NULL CHECK (context IN ('practice', 'test', 'revision', 'mistake_followup', 'diagnostic', 'lesson_check')),
  answered_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX responses_user_time_idx ON responses (user_id, answered_at DESC);
CREATE INDEX responses_attempt_idx ON responses (attempt_id);
-- In a test, one stored response per question (autosave updates it).
CREATE UNIQUE INDEX responses_one_per_attempt_question ON responses (attempt_id, question_id) WHERE attempt_id IS NOT NULL;

-- +goose Down
DROP TABLE responses;
DROP TABLE test_attempts;
DROP TABLE test_questions;
DROP TABLE test_sections;
DROP TABLE tests;
DROP TABLE scoring_rules;
