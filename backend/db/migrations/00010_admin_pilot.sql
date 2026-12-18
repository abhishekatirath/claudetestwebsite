-- Days 46-75: invite-only private release, app settings (feature switches),
-- daily activity for retention, and the Interview Hall.
-- +goose Up

-- Day 60: invite codes for the private MVP (used when REGISTRATION_MODE=invite).
CREATE TABLE invite_codes (
  code        text PRIMARY KEY CHECK (code ~ '^[A-Z0-9-]{6,32}$'),
  note        text NOT NULL DEFAULT '',
  max_uses    int NOT NULL DEFAULT 1 CHECK (max_uses BETWEEN 1 AND 1000),
  uses        int NOT NULL DEFAULT 0 CHECK (uses >= 0 AND uses <= max_uses),
  expires_at  timestamptz,
  created_by  uuid REFERENCES users(id) ON DELETE SET NULL,
  disabled    boolean NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN invite_code text REFERENCES invite_codes(code) ON DELETE SET NULL;

-- Day 72: feature switches changed by admins (audited). The AI tutor is off by default.
CREATE TABLE app_settings (
  key         text PRIMARY KEY,
  value       jsonb NOT NULL,
  updated_by  uuid REFERENCES users(id) ON DELETE SET NULL,
  updated_at  timestamptz NOT NULL DEFAULT now()
);
INSERT INTO app_settings (key, value) VALUES
  ('tutor_enabled', 'false'),
  ('leaderboards_enabled', 'true');

-- Day 73: one row per student per active local day, for returning-user numbers.
CREATE TABLE user_activity_days (
  user_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day      date NOT NULL,
  PRIMARY KEY (user_id, day)
);
CREATE INDEX user_activity_days_day_idx ON user_activity_days (day);
INSERT INTO user_activity_days (user_id, day)
SELECT user_id, last_active_date FROM user_progress WHERE last_active_date IS NOT NULL
ON CONFLICT DO NOTHING;

-- Day 71: Interview Hall. Questions and model answers are content: written by
-- authors and published only after expert review.
CREATE TABLE interview_questions (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  topic_id         uuid REFERENCES topics(id) ON DELETE SET NULL,
  role             text NOT NULL DEFAULT 'general' CHECK (role IN ('general', 'psu', 'site_engineer', 'design_engineer', 'higher_studies')),
  difficulty       smallint NOT NULL DEFAULT 2 CHECK (difficulty BETWEEN 1 AND 5),
  question_md      text NOT NULL,
  model_answer_md  text NOT NULL,
  key_points       text[] NOT NULL DEFAULT '{}',
  author_id        uuid REFERENCES users(id),
  review_status    review_status NOT NULL DEFAULT 'draft',
  version          int NOT NULL DEFAULT 1,
  published_at     timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER interview_questions_updated_at BEFORE UPDATE ON interview_questions FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A student's practice: they answer aloud or in writing, compare with the
-- model answer and rate their own confidence (1-3). Notes stay private.
CREATE TABLE interview_attempts (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  question_id  uuid NOT NULL REFERENCES interview_questions(id) ON DELETE CASCADE,
  confidence   smallint NOT NULL CHECK (confidence BETWEEN 1 AND 3),
  notes        text NOT NULL DEFAULT '' CHECK (length(notes) <= 4000),
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX interview_attempts_user_idx ON interview_attempts (user_id, created_at DESC);

-- Day 72: what students asked the tutor prototype and what it returned, for
-- the safety review. Kept 90 days (see docs/13).
CREATE TABLE tutor_queries (
  id           bigserial PRIMARY KEY,
  user_id      uuid REFERENCES users(id) ON DELETE CASCADE,
  question     text NOT NULL CHECK (length(question) <= 500),
  result_ids   text[] NOT NULL DEFAULT '{}',
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tutor_queries_created_idx ON tutor_queries (created_at);

-- Day 54: indexes for admin lists and analytics.
CREATE INDEX question_reports_status_idx ON question_reports (status, created_at DESC);
CREATE INDEX lessons_review_status_idx ON lessons (review_status);

INSERT INTO xp_rules (code, description, base_xp, multipliers, daily_cap, cooldown_hours) VALUES
  ('interview_practice', 'Interview question practised', 5, '{}', 50, NULL);

-- +goose Down
ALTER TABLE xp_transactions DISABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_transactions WHERE rule_code = 'interview_practice';
ALTER TABLE xp_transactions ENABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_rules WHERE code = 'interview_practice';
DELETE FROM content_reviews WHERE entity_type = 'interview';
DROP INDEX lessons_review_status_idx;
DROP INDEX question_reports_status_idx;
DROP TABLE tutor_queries;
DROP TABLE interview_attempts;
DROP TABLE interview_questions;
DROP TABLE user_activity_days;
DROP TABLE app_settings;
ALTER TABLE users DROP COLUMN invite_code;
DROP TABLE invite_codes;
