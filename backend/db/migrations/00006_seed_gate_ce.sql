-- Day 8: reference data for the first exam (GATE Civil Engineering).
-- Subjects, chapters and topics are added on Day 11. Nothing here is a
-- technical fact that needs expert review.
-- +goose Up
INSERT INTO education_levels (code, name, sort_order) VALUES
  ('diploma', 'Diploma', 1),
  ('btech', 'B.Tech / B.E.', 2),
  ('mtech', 'M.Tech / M.E.', 3),
  ('graduate', 'Graduate or working professional', 4);

INSERT INTO exams (code, slug, name, short_name, conducting_body, description, is_active, sort_order) VALUES
  ('GATE_CE', 'gate-ce', 'GATE Civil Engineering', 'GATE CE',
   'IISc and IITs (organising institute changes each year)',
   'Graduate Aptitude Test in Engineering, Civil Engineering paper.', true, 1),
  ('SSC_JE_CE', 'ssc-je-ce', 'SSC Junior Engineer (Civil)', 'SSC JE CE', 'Staff Selection Commission',
   'Coming later.', false, 2),
  ('ESE_CE', 'ese-ce', 'Engineering Services Examination (Civil)', 'ESE CE', 'UPSC',
   'Coming later.', false, 3);

-- Which learner groups the app offers this exam to (onboarding choices, not an
-- eligibility ruling). Diploma is left out because GATE needs a degree
-- programme; official eligibility rules are checked under D-07.
INSERT INTO exam_levels (exam_id, education_level_id)
SELECT e.id, l.id FROM exams e CROSS JOIN education_levels l
WHERE e.code = 'GATE_CE' AND l.code IN ('btech', 'mtech', 'graduate');

INSERT INTO tracks (exam_id, slug, name, description, target_year, sort_order)
SELECT id, 'gate-ce-2027', 'GATE CE 2027 full preparation', 'Complete preparation for the GATE 2027 Civil Engineering paper.', 2027, 1
FROM exams WHERE code = 'GATE_CE';
INSERT INTO tracks (exam_id, slug, name, description, target_year, sort_order)
SELECT id, 'gate-ce-2028', 'GATE CE 2028 early start', 'Start early for GATE 2028 alongside your degree.', 2028, 2
FROM exams WHERE code = 'GATE_CE';

INSERT INTO syllabi (exam_id, version_label, source_url, is_current, notes)
SELECT id, '2027', NULL, true,
       'Not yet verified against the official syllabus PDF from the organising institute (decision D-07).'
FROM exams WHERE code = 'GATE_CE';

INSERT INTO scoring_rules (exam_id, name, rules)
SELECT id, 'GATE default',
       '{"mcq_single": {"negative_fraction": 0.3333}, "mcq_multi": {"negative_fraction": 0, "partial": false}, "numeric": {"negative_fraction": 0}}'
FROM exams WHERE code = 'GATE_CE';

-- +goose Down
DELETE FROM scoring_rules WHERE name = 'GATE default';
DELETE FROM exams WHERE code IN ('GATE_CE', 'SSC_JE_CE', 'ESE_CE');
DELETE FROM education_levels WHERE code IN ('diploma', 'btech', 'mtech', 'graduate');
