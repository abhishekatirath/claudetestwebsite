-- Days 21-41: lesson progress, adaptive ratings, badges and mission templates.
-- +goose Up

-- Day 22: a lesson counts as complete only after its minimum reading time,
-- measured by the server from when the student opened it.
CREATE TABLE lesson_progress (
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  lesson_id     uuid NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
  started_at    timestamptz NOT NULL DEFAULT now(),
  completed_at  timestamptz,
  PRIMARY KEY (user_id, lesson_id)
);

-- Day 41: Elo-style ratings. A question's rating starts from its difficulty
-- (1..5 -> 700..1300) and moves as students answer it.
ALTER TABLE questions ADD COLUMN rating double precision;
ALTER TABLE questions ADD COLUMN rating_answers int NOT NULL DEFAULT 0;

CREATE TABLE student_topic_ratings (
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_id    uuid NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  rating      double precision NOT NULL DEFAULT 1000,
  answers     int NOT NULL DEFAULT 0 CHECK (answers >= 0),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, topic_id)
);

-- Day 29/37: which tests are bosses (chapter tests) and which chapter.
ALTER TABLE tests ADD COLUMN chapter_id uuid REFERENCES chapters(id);
ALTER TABLE tests DROP CONSTRAINT tests_kind_check;
ALTER TABLE tests ADD CONSTRAINT tests_kind_check
  CHECK (kind IN ('practice', 'topic', 'sectional', 'mock', 'weekly_challenge', 'boss'));
ALTER TABLE tests ADD COLUMN pass_fraction numeric(4,3) CHECK (pass_fraction BETWEEN 0 AND 1);
ALTER TABLE tests ADD COLUMN created_for uuid REFERENCES users(id) ON DELETE CASCADE;

CREATE TABLE boss_defeats (
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  chapter_id   uuid NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
  attempt_id   uuid NOT NULL REFERENCES test_attempts(id) ON DELETE CASCADE,
  defeated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, chapter_id)
);

INSERT INTO xp_rules (code, description, base_xp, multipliers, daily_cap, cooldown_hours) VALUES
  ('test_submitted', 'Topic test submitted (scaled by score)', 30, '{}', NULL, NULL),
  ('boss_defeated', 'Region boss defeated', 100, '{}', NULL, NULL);

-- Day 32: badges. Criteria are evaluated by the server only.
INSERT INTO badges (code, name, description, criteria) VALUES
  ('first_steps',   'First Steps',      'Answer your first practice question.',            '{"responses": 1}'),
  ('sharp_shooter', 'Sharp Shooter',    'Answer 10 questions correctly.',                  '{"correct": 10}'),
  ('century',       'Century',          'Answer 100 questions correctly.',                 '{"correct": 100}'),
  ('bookworm',      'Bookworm',         'Complete your first lesson.',                     '{"lessons": 1}'),
  ('scholar',       'Scholar',          'Complete 10 lessons.',                            '{"lessons": 10}'),
  ('test_taker',    'Test Taker',       'Submit your first test.',                         '{"tests": 1}'),
  ('on_fire',       'On Fire',          'Study 3 days in a row.',                          '{"streak": 3}'),
  ('unstoppable',   'Unstoppable',      'Study 7 days in a row.',                          '{"streak": 7}'),
  ('topic_master',  'Topic Master',     'Master your first topic.',                        '{"mastered": 1}'),
  ('gatekeeper',    'Gatekeeper',       'Defeat your first region boss.',                  '{"bosses": 1}'),
  ('level_5',       'Design Engineer',  'Reach level 5.',                                  '{"level": 5}');

-- Day 36: daily mission templates. Targets are counts for the day.
INSERT INTO mission_templates (code, kind, title, params, xp_reward) VALUES
  ('practice_5',    'timed',     'Answer 5 practice questions',           '{"event": "answer", "count": 5}', 20),
  ('correct_3',     'weak_topic', 'Get 3 answers right',                  '{"event": "correct", "count": 3}', 20),
  ('lesson_1',      'lesson',    'Complete a lesson',                     '{"event": "lesson", "count": 1}', 15),
  ('test_1',        'timed',     'Submit a topic test',                   '{"event": "test", "count": 1}', 25);

-- +goose Down
DELETE FROM user_missions;
DELETE FROM mission_templates WHERE code IN ('practice_5', 'correct_3', 'lesson_1', 'test_1');
DELETE FROM user_badges;
DELETE FROM badges;
-- Rolling back is a deliberate admin step, so the append-only rule is
-- paused just for this delete.
ALTER TABLE xp_transactions DISABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_transactions WHERE rule_code IN ('test_submitted', 'boss_defeated');
ALTER TABLE xp_transactions ENABLE TRIGGER xp_transactions_no_update;
DELETE FROM xp_rules WHERE code IN ('test_submitted', 'boss_defeated');
DROP TABLE boss_defeats;
DELETE FROM test_attempts WHERE test_id IN (SELECT id FROM tests WHERE kind = 'boss');
DELETE FROM tests WHERE kind = 'boss';
ALTER TABLE tests DROP COLUMN created_for;
ALTER TABLE tests DROP COLUMN pass_fraction;
ALTER TABLE tests DROP CONSTRAINT tests_kind_check;
ALTER TABLE tests ADD CONSTRAINT tests_kind_check
  CHECK (kind IN ('practice', 'topic', 'sectional', 'mock', 'weekly_challenge'));
ALTER TABLE tests DROP COLUMN chapter_id;
DROP TABLE student_topic_ratings;
ALTER TABLE questions DROP COLUMN rating_answers;
ALTER TABLE questions DROP COLUMN rating;
DROP TABLE lesson_progress;
