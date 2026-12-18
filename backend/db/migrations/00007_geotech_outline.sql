-- Day 11: outline of the Geotechnical Engineering section of the GATE CE
-- syllabus: subject, chapters and topics (names only, no technical content).
-- Wording follows the published GATE CE syllabus headings. It must still be
-- checked against the official PDF for the target year (decision D-07) and
-- reviewed by the subject expert (D-08) before the syllabus is marked verified.
-- +goose Up
INSERT INTO subjects (slug, name, description) VALUES
  ('geotechnical-engineering', 'Geotechnical Engineering',
   'Soil mechanics and foundation engineering. Outline awaiting syllabus verification and expert review.');

INSERT INTO syllabus_subjects (syllabus_id, subject_id, sort_order)
SELECT sy.id, s.id, 3
FROM syllabi sy JOIN exams e ON e.id = sy.exam_id, subjects s
WHERE e.code = 'GATE_CE' AND sy.is_current AND s.slug = 'geotechnical-engineering';

INSERT INTO chapters (subject_id, slug, name, description, sort_order)
SELECT s.id, c.slug, c.name, c.part, c.ord
FROM subjects s, (VALUES
  ('soil-properties',          'Soil properties and classification', 'Soil mechanics', 1),
  ('permeability-and-seepage', 'Permeability and seepage',           'Soil mechanics', 2),
  ('effective-stress',         'Effective stress',                   'Soil mechanics', 3),
  ('compaction',               'Compaction',                         'Soil mechanics', 4),
  ('consolidation',            'Consolidation',                      'Soil mechanics', 5),
  ('shear-strength',           'Shear strength',                     'Soil mechanics', 6),
  ('subsurface-investigation', 'Sub-surface investigation',          'Foundation engineering', 7),
  ('earth-pressure',           'Earth pressure',                     'Foundation engineering', 8),
  ('slope-stability',          'Stability of slopes',                'Foundation engineering', 9),
  ('stress-distribution',      'Stress distribution in soils',       'Foundation engineering', 10),
  ('shallow-foundations',      'Shallow foundations',                'Foundation engineering', 11),
  ('deep-foundations',         'Deep foundations',                   'Foundation engineering', 12)
) AS c(slug, name, part, ord)
WHERE s.slug = 'geotechnical-engineering';

INSERT INTO topics (chapter_id, slug, name, sort_order)
SELECT ch.id, t.slug, t.name, t.ord
FROM chapters ch JOIN subjects s ON s.id = ch.subject_id, (VALUES
  ('soil-properties', 'three-phase-system', 'Three-phase system and phase relationships', 1),
  ('soil-properties', 'index-properties', 'Index properties', 2),
  ('soil-properties', 'soil-classification', 'Unified and Indian Standard soil classification', 3),
  ('permeability-and-seepage', 'one-dimensional-flow', 'Permeability and one-dimensional flow', 1),
  ('permeability-and-seepage', 'flow-nets', 'Two-dimensional seepage and flow nets', 2),
  ('permeability-and-seepage', 'uplift-piping-seepage-force', 'Uplift pressure, piping and seepage force', 3),
  ('permeability-and-seepage', 'capillarity', 'Capillarity', 4),
  ('effective-stress', 'effective-stress-principle', 'Principle of effective stress', 1),
  ('effective-stress', 'quicksand-condition', 'Quicksand condition', 2),
  ('compaction', 'compaction-of-soils', 'Compaction of soils', 1),
  ('consolidation', 'one-dimensional-consolidation', 'One-dimensional consolidation', 1),
  ('consolidation', 'time-rate-of-consolidation', 'Time rate of consolidation', 2),
  ('shear-strength', 'mohrs-circle', 'Mohr''s circle', 1),
  ('shear-strength', 'shear-strength-parameters', 'Effective and total shear strength parameters', 2),
  ('shear-strength', 'stress-strain-clays-sands', 'Stress-strain characteristics of clays and sands', 3),
  ('shear-strength', 'stress-paths', 'Stress paths', 4),
  ('subsurface-investigation', 'boreholes-and-sampling', 'Drilling boreholes and sampling', 1),
  ('subsurface-investigation', 'plate-load-test', 'Plate load test', 2),
  ('subsurface-investigation', 'spt-and-cpt', 'Standard and cone penetration tests', 3),
  ('earth-pressure', 'rankine-and-coulomb', 'Rankine and Coulomb earth pressure theories', 1),
  ('slope-stability', 'finite-and-infinite-slopes', 'Finite and infinite slopes', 1),
  ('slope-stability', 'bishops-method', 'Bishop''s method', 2),
  ('stress-distribution', 'boussinesq-theory', 'Boussinesq''s theory', 1),
  ('stress-distribution', 'pressure-bulbs', 'Pressure bulbs', 2),
  ('shallow-foundations', 'bearing-capacity-theories', 'Terzaghi''s and Meyerhof''s bearing capacity theories', 1),
  ('shallow-foundations', 'effect-of-water-table', 'Effect of water table on bearing capacity', 2),
  ('shallow-foundations', 'combined-and-raft-foundations', 'Combined footing and raft foundation', 3),
  ('shallow-foundations', 'contact-pressure', 'Contact pressure', 4),
  ('shallow-foundations', 'settlement-analysis', 'Settlement analysis in sands and clays', 5),
  ('deep-foundations', 'pile-formulae', 'Dynamic and static pile formulae', 1),
  ('deep-foundations', 'pile-axial-capacity', 'Axial load capacity of piles in sands and clays', 2),
  ('deep-foundations', 'pile-load-test', 'Pile load test', 3),
  ('deep-foundations', 'laterally-loaded-piles', 'Piles under lateral loading', 4),
  ('deep-foundations', 'pile-group-efficiency', 'Pile group efficiency', 5),
  ('deep-foundations', 'negative-skin-friction', 'Negative skin friction', 6)
) AS t(chapter_slug, slug, name, ord)
WHERE s.slug = 'geotechnical-engineering' AND ch.slug = t.chapter_slug;

-- +goose Down
DELETE FROM syllabus_subjects WHERE subject_id = (SELECT id FROM subjects WHERE slug = 'geotechnical-engineering');
DELETE FROM subjects WHERE slug = 'geotechnical-engineering';
