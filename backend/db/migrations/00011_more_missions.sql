-- Day 88: more daily missions. They only appear on days when the student can
-- actually finish them (see progress.ensureMissions), so a student with no
-- open mistakes never gets "Fix a mistake".
-- +goose Up
ALTER TABLE mission_templates DROP CONSTRAINT mission_templates_kind_check;
ALTER TABLE mission_templates ADD CONSTRAINT mission_templates_kind_check
  CHECK (kind IN ('weak_topic', 'mistake', 'revision', 'lesson', 'timed', 'streak', 'interview'));

INSERT INTO mission_templates (code, kind, title, params, xp_reward) VALUES
  ('review_3',    'revision',  'Review 3 revision cards',        '{"event": "card", "count": 3}', 15),
  ('fix_mistake', 'mistake',   'Defeat a mistake',               '{"event": "mistake", "count": 1}', 20),
  ('interview_1', 'interview', 'Practise an interview question', '{"event": "interview", "count": 1}', 10);

-- +goose Down
DELETE FROM user_missions WHERE template_code IN ('review_3', 'fix_mistake', 'interview_1');
DELETE FROM mission_templates WHERE code IN ('review_3', 'fix_mistake', 'interview_1');
ALTER TABLE mission_templates DROP CONSTRAINT mission_templates_kind_check;
ALTER TABLE mission_templates ADD CONSTRAINT mission_templates_kind_check
  CHECK (kind IN ('weak_topic', 'mistake', 'revision', 'lesson', 'timed', 'streak'));
