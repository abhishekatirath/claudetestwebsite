-- Days 12-13: questions, answers, explanations and lessons.

-- name: GetQuestionTypes :many
SELECT * FROM question_types ORDER BY code;

-- name: GetDefaultSource :one
SELECT * FROM sources WHERE kind = 'team' ORDER BY name LIMIT 1;

-- name: CreateQuestion :one
INSERT INTO questions (type_code, stem_md, marks_hint, difficulty, learning_level, learning_objective, units, source_id, author_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateQuestion :one
UPDATE questions SET
  stem_md = $2, marks_hint = $3, difficulty = $4, learning_level = $5,
  learning_objective = $6, units = $7, review_status = 'draft'
WHERE id = $1
RETURNING *;

-- name: GetQuestion :one
SELECT * FROM questions WHERE id = $1;

-- name: GetPublishedQuestion :one
SELECT * FROM questions WHERE id = $1 AND review_status = 'published';

-- name: SetQuestionStatus :one
UPDATE questions SET review_status = $2 WHERE id = $1 RETURNING *;

-- name: ListQuestionsForStaff :many
SELECT q.* FROM questions q
WHERE (sqlc.narg('status')::review_status IS NULL OR q.review_status = sqlc.narg('status'))
  AND (sqlc.narg('topic_id')::uuid IS NULL OR EXISTS (
        SELECT 1 FROM question_topics qt WHERE qt.question_id = q.id AND qt.topic_id = sqlc.narg('topic_id')))
  AND (sqlc.narg('author_id')::uuid IS NULL OR q.author_id = sqlc.narg('author_id'))
ORDER BY q.updated_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: DeleteQuestionOptions :exec
DELETE FROM question_options WHERE question_id = $1;

-- name: InsertQuestionOption :exec
INSERT INTO question_options (question_id, label, body_md, is_correct, sort_order)
VALUES ($1, $2, $3, $4, $5);

-- name: ListQuestionOptions :many
SELECT * FROM question_options WHERE question_id = $1 ORDER BY sort_order, label;

-- name: DeleteNumericAnswer :exec
DELETE FROM question_numeric_answers WHERE question_id = $1;

-- name: InsertNumericAnswer :exec
INSERT INTO question_numeric_answers (question_id, min_value, max_value, units, decimal_places)
VALUES ($1, $2, $3, $4, $5);

-- name: GetNumericAnswer :one
SELECT * FROM question_numeric_answers WHERE question_id = $1;

-- name: InsertExplanation :exec
INSERT INTO question_explanations (question_id, body_md, author_id, version)
VALUES ($1, $2, $3, coalesce((SELECT max(version) + 1 FROM question_explanations WHERE question_id = $1), 1));

-- name: GetLatestExplanation :one
SELECT * FROM question_explanations WHERE question_id = $1 ORDER BY version DESC LIMIT 1;

-- name: DeleteQuestionTopics :exec
DELETE FROM question_topics WHERE question_id = $1;

-- name: AddQuestionTopic :exec
INSERT INTO question_topics (question_id, topic_id, is_primary) VALUES ($1, $2, $3);

-- name: ListQuestionTopicIDs :many
SELECT topic_id FROM question_topics WHERE question_id = $1 ORDER BY is_primary DESC, topic_id;

-- name: CreateLesson :one
INSERT INTO lessons (topic_id, slug, title, body_md, learning_level, difficulty, learning_objective, est_minutes, min_read_seconds, author_id, source_id, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdateLesson :one
UPDATE lessons SET
  title = $2, body_md = $3, learning_level = $4, difficulty = $5, learning_objective = $6,
  est_minutes = $7, min_read_seconds = $8, sort_order = $9, review_status = 'draft'
WHERE id = $1
RETURNING *;

-- name: GetLesson :one
SELECT * FROM lessons WHERE id = $1;

-- name: GetPublishedLesson :one
SELECT * FROM lessons WHERE id = $1 AND review_status = 'published';

-- name: SetLessonStatus :one
UPDATE lessons SET review_status = $2 WHERE id = $1 RETURNING *;

-- name: ListLessonsForStaff :many
SELECT * FROM lessons
WHERE (sqlc.narg('topic_id')::uuid IS NULL OR topic_id = sqlc.narg('topic_id'))
  AND (sqlc.narg('status')::review_status IS NULL OR review_status = sqlc.narg('status'))
ORDER BY topic_id, sort_order, title
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: ListPublishedLessonsByTopic :many
SELECT id, slug, title, learning_level, difficulty, est_minutes, sort_order
FROM lessons WHERE topic_id = $1 AND review_status = 'published'
ORDER BY sort_order, title;

-- name: InsertAuditEntry :exec
INSERT INTO audit_log (actor_id, action, entity, entity_id, diff) VALUES ($1, $2, $3, $4, $5);
