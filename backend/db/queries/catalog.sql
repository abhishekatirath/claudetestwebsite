-- name: ListExams :many
SELECT * FROM exams
WHERE (sqlc.arg('include_inactive')::boolean OR is_active)
ORDER BY sort_order, name;

-- name: GetExamBySlug :one
SELECT * FROM exams WHERE slug = $1;

-- name: GetExamByID :one
SELECT * FROM exams WHERE id = $1;

-- name: ListEducationLevels :many
SELECT * FROM education_levels ORDER BY sort_order, name;

-- name: ListExamLevels :many
SELECT l.* FROM education_levels l
JOIN exam_levels el ON el.education_level_id = l.id
WHERE el.exam_id = $1
ORDER BY l.sort_order, l.name;

-- name: ListTracks :many
SELECT * FROM tracks WHERE exam_id = $1 AND is_active ORDER BY sort_order, name;

-- name: GetCurrentSyllabus :one
SELECT * FROM syllabi WHERE exam_id = $1 AND is_current;

-- name: ListSyllabusSubjects :many
SELECT s.id, s.slug, s.name, s.description, ss.weight_hint, ss.sort_order
FROM syllabus_subjects ss JOIN subjects s ON s.id = ss.subject_id
WHERE ss.syllabus_id = $1
ORDER BY ss.sort_order, s.name;

-- name: CreateExam :one
INSERT INTO exams (code, slug, name, short_name, conducting_body, description, default_language, is_active, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateExam :one
UPDATE exams SET
  name            = coalesce(sqlc.narg('name'), name),
  short_name      = coalesce(sqlc.narg('short_name'), short_name),
  conducting_body = coalesce(sqlc.narg('conducting_body'), conducting_body),
  description     = coalesce(sqlc.narg('description'), description),
  is_active       = coalesce(sqlc.narg('is_active'), is_active),
  sort_order      = coalesce(sqlc.narg('sort_order'), sort_order)
WHERE id = sqlc.arg('id')
RETURNING *;
