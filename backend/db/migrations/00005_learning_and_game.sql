-- Day 8: mastery, mistakes, revision, XP, levels, badges, missions, leaderboards, audit.
-- +goose Up
CREATE TABLE mastery_config (
  version      int PRIMARY KEY,
  settings     jsonb NOT NULL,
  is_active    boolean NOT NULL DEFAULT false,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX mastery_config_one_active ON mastery_config ((true)) WHERE is_active;

CREATE TABLE topic_mastery (
  user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_id           uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  attempts           int NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  correct            int NOT NULL DEFAULT 0 CHECK (correct >= 0 AND correct <= attempts),
  recent_results     boolean[] NOT NULL DEFAULT '{}',
  avg_time_ratio     numeric(6,3),
  mastery_score      numeric(4,3) NOT NULL DEFAULT 0 CHECK (mastery_score BETWEEN 0 AND 1),
  retention_score    numeric(4,3) CHECK (retention_score BETWEEN 0 AND 1),
  last_practised_at  timestamptz,
  mastered_at        timestamptz,
  updated_at         timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, topic_id)
);

CREATE TABLE mistake_records (
  id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id                uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  response_id            uuid NOT NULL UNIQUE REFERENCES responses(id) ON DELETE CASCADE,
  question_id            uuid NOT NULL REFERENCES questions(id),
  topic_id               uuid REFERENCES topics(id),
  category               text NOT NULL DEFAULT 'uncategorised'
                         CHECK (category IN ('conceptual', 'calculation', 'formula', 'misreading',
                                             'time_management', 'guessing', 'forgotten', 'uncategorised')),
  status                 text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'reviewing', 'defeated')),
  followups_required     smallint NOT NULL DEFAULT 2 CHECK (followups_required BETWEEN 1 AND 5),
  followups_correct      smallint NOT NULL DEFAULT 0 CHECK (followups_correct >= 0),
  explanation_viewed_at  timestamptz,
  defeated_at            timestamptz,
  created_at             timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mistake_records_user_status_idx ON mistake_records (user_id, status);

CREATE TABLE revision_schedules (
  user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_id       uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  interval_days  int NOT NULL DEFAULT 1 CHECK (interval_days > 0),
  due_on         date NOT NULL,
  last_result    numeric(4,3),
  PRIMARY KEY (user_id, topic_id)
);
CREATE INDEX revision_schedules_due_idx ON revision_schedules (due_on);

CREATE TABLE xp_rules (
  code            text PRIMARY KEY,
  description     text NOT NULL,
  base_xp         int NOT NULL CHECK (base_xp >= 0),
  multipliers     jsonb NOT NULL DEFAULT '{}',
  daily_cap       int CHECK (daily_cap > 0),
  cooldown_hours  int CHECK (cooldown_hours >= 0),
  is_active       boolean NOT NULL DEFAULT true
);

-- Append-only XP ledger. The unique key stops the same event paying XP twice.
CREATE TABLE xp_transactions (
  id           bigserial PRIMARY KEY,
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  rule_code    text NOT NULL REFERENCES xp_rules(code),
  amount       int NOT NULL,
  source_type  text NOT NULL,
  source_id    text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, rule_code, source_type, source_id)
);
CREATE INDEX xp_transactions_user_time_idx ON xp_transactions (user_id, created_at DESC);

-- +goose StatementBegin
CREATE FUNCTION xp_transactions_append_only() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION 'xp_transactions is append-only';
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER xp_transactions_no_update BEFORE UPDATE OR DELETE ON xp_transactions
  FOR EACH ROW EXECUTE FUNCTION xp_transactions_append_only();

CREATE TABLE levels (
  level        int PRIMARY KEY CHECK (level >= 1),
  xp_required  int NOT NULL UNIQUE CHECK (xp_required >= 0),
  title        text NOT NULL
);

CREATE TABLE user_progress (
  user_id           uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  total_xp          int NOT NULL DEFAULT 0 CHECK (total_xp >= 0),
  level             int NOT NULL DEFAULT 1 REFERENCES levels(level),
  current_streak    int NOT NULL DEFAULT 0,
  longest_streak    int NOT NULL DEFAULT 0,
  last_active_date  date,
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE badges (
  code         text PRIMARY KEY,
  name         text NOT NULL,
  description  text NOT NULL,
  criteria     jsonb NOT NULL,
  is_active    boolean NOT NULL DEFAULT true
);

CREATE TABLE user_badges (
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  badge_code  text NOT NULL REFERENCES badges(code),
  awarded_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, badge_code)
);

CREATE TABLE achievements (
  code         text PRIMARY KEY,
  name         text NOT NULL,
  description  text NOT NULL,
  steps        jsonb NOT NULL,
  is_active    boolean NOT NULL DEFAULT true
);

CREATE TABLE user_achievements (
  user_id           uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  achievement_code  text NOT NULL REFERENCES achievements(code),
  progress          jsonb NOT NULL DEFAULT '{}',
  completed_at      timestamptz,
  PRIMARY KEY (user_id, achievement_code)
);

CREATE TABLE mission_templates (
  code        text PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('weak_topic', 'mistake', 'revision', 'lesson', 'timed', 'streak')),
  title       text NOT NULL,
  params      jsonb NOT NULL DEFAULT '{}',
  xp_reward   int NOT NULL CHECK (xp_reward >= 0),
  is_active   boolean NOT NULL DEFAULT true
);

CREATE TABLE user_missions (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  template_code  text NOT NULL REFERENCES mission_templates(code),
  for_date       date NOT NULL,
  target         jsonb NOT NULL,
  progress       jsonb NOT NULL DEFAULT '{}',
  status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'expired')),
  completed_at   timestamptz
);
CREATE INDEX user_missions_user_date_idx ON user_missions (user_id, for_date);

CREATE TABLE leaderboard_periods (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind          text NOT NULL CHECK (kind IN ('accuracy', 'improvement', 'consistency', 'mastery', 'challenge')),
  exam_id       uuid REFERENCES exams(id),
  starts_on     date NOT NULL,
  ends_on       date NOT NULL CHECK (ends_on >= starts_on),
  min_attempts  int NOT NULL DEFAULT 20,
  UNIQUE (kind, exam_id, starts_on)
);

CREATE TABLE leaderboard_entries (
  period_id  uuid NOT NULL REFERENCES leaderboard_periods(id) ON DELETE CASCADE,
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  value      numeric NOT NULL,
  rank       int NOT NULL CHECK (rank >= 1),
  PRIMARY KEY (period_id, user_id)
);

CREATE TABLE audit_log (
  id         bigserial PRIMARY KEY,
  actor_id   uuid REFERENCES users(id) ON DELETE SET NULL,
  action     text NOT NULL,
  entity     text NOT NULL,
  entity_id  text,
  diff       jsonb,
  at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_entity_idx ON audit_log (entity, entity_id);

-- Starting configuration (all editable by admins later).
INSERT INTO levels (level, xp_required, title) VALUES
  (1, 0, 'Site Trainee'),
  (2, 100, 'Field Assistant'),
  (3, 250, 'Lab Technician'),
  (4, 450, 'Site Engineer'),
  (5, 700, 'Design Engineer'),
  (6, 1000, 'Senior Engineer'),
  (7, 1400, 'Project Engineer'),
  (8, 1900, 'Chief Engineer'),
  (9, 2500, 'Consultant'),
  (10, 3200, 'Geotech Master');

INSERT INTO xp_rules (code, description, base_xp, multipliers, daily_cap, cooldown_hours) VALUES
  ('correct_answer', 'Correct answer, scaled by difficulty', 5, '{"difficulty": {"1": 0.6, "2": 0.8, "3": 1.0, "4": 1.4, "5": 1.8}, "mastered_topic": 0.5}', 400, 72),
  ('lesson_complete', 'Lesson completed after reading time and check question', 20, '{}', NULL, NULL),
  ('mission_complete', 'Daily mission completed', 0, '{}', NULL, NULL),
  ('all_missions_bonus', 'All of today''s missions completed', 30, '{}', NULL, NULL),
  ('mistake_defeated', 'Mistake defeated by solving follow-up questions', 15, '{}', NULL, NULL),
  ('topic_mastered', 'Topic mastery threshold reached', 50, '{}', NULL, NULL),
  ('improvement', 'Accuracy on a topic improved by at least 15 points', 25, '{}', NULL, NULL);

INSERT INTO mastery_config (version, settings, is_active) VALUES
  (1, '{"weights": {"recent_accuracy": 0.60, "overall_accuracy": 0.25, "speed": 0.15},
        "recent_window": 10, "mastered_threshold": 0.80, "mastered_min_attempts": 15,
        "low_accuracy": 0.50, "low_accuracy_min_attempts": 10, "slow_time_ratio": 1.5,
        "advanced_unlock_mastery": 0.85, "advanced_unlock_retention": 0.75,
        "revision_intervals_days": [1, 3, 7, 15, 30]}', true);

-- +goose Down
DROP TABLE audit_log;
DROP TABLE leaderboard_entries;
DROP TABLE leaderboard_periods;
DROP TABLE user_missions;
DROP TABLE mission_templates;
DROP TABLE user_achievements;
DROP TABLE achievements;
DROP TABLE user_badges;
DROP TABLE badges;
DROP TABLE user_progress;
DROP TABLE levels;
DROP TRIGGER xp_transactions_no_update ON xp_transactions;
DROP FUNCTION xp_transactions_append_only();
DROP TABLE xp_transactions;
DROP TABLE xp_rules;
DROP TABLE revision_schedules;
DROP TABLE mistake_records;
DROP TABLE topic_mastery;
DROP TABLE mastery_config;
