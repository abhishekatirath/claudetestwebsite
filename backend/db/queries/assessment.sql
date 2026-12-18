-- Days 22-29: lesson progress, practice, tests and scoring.

-- name: StartLesson :one
INSERT INTO lesson_progress (user_id, lesson_id) VALUES ($1, $2)
ON CONFLICT (user_id, lesson_id) DO UPDATE SET user_id = EXCLUDED.user_id
RETURNING *;

-- name: CompleteLesson :one
UPDATE lesson_progress SET completed_at = now()
WHERE user_id = $1 AND lesson_id = $2 AND completed_at IS NULL
RETURNING *;

-- name: GetLessonProgress :one
SELECT * FROM lesson_progress WHERE user_id = $1 AND lesson_id = $2;

-- name: ListCompletedLessonIDs :many
SELECT lp.lesson_id FROM lesson_progress lp JOIN lessons l ON l.id = lp.lesson_id
WHERE lp.user_id = $1 AND l.topic_id = $2 AND lp.completed_at IS NOT NULL;

-- name: GetPrimaryTopic :one
SELECT t.id AS topic_id, t.chapter_id FROM question_topics qt JOIN topics t ON t.id = qt.topic_id
WHERE qt.question_id = $1 ORDER BY qt.is_primary DESC, t.id LIMIT 1;

-- name: GetTopicChapter :one
SELECT chapter_id FROM topics WHERE id = $1;

-- name: GetChapterUnlockInfo :one
-- Same rule as the subject map: the first chapter is open; a later chapter
-- opens when the previous chapter's average topic mastery reaches its
-- threshold.
WITH ch AS (SELECT * FROM chapters WHERE chapters.id = sqlc.arg('chapter_id')),
prev AS (
  SELECT c.id FROM chapters c, ch
  WHERE c.subject_id = ch.subject_id AND (c.sort_order, c.name) < (ch.sort_order, ch.name)
  ORDER BY c.sort_order DESC, c.name DESC LIMIT 1
)
SELECT ch.unlock_mastery_threshold::float8 AS threshold,
       (SELECT count(*) FROM prev)::int AS has_prev,
       coalesce((SELECT avg(coalesce(tm.mastery_score, 0)) FROM topics t
                 LEFT JOIN topic_mastery tm ON tm.topic_id = t.id AND tm.user_id = sqlc.arg('user_id')
                 WHERE t.chapter_id = (SELECT id FROM prev)), 0)::float8 AS prev_mastery
FROM ch;

-- name: ListCorrectOptionIDs :many
SELECT id FROM question_options WHERE question_id = $1 AND is_correct ORDER BY sort_order;

-- name: ListOptionIDs :many
SELECT id FROM question_options WHERE question_id = $1 ORDER BY sort_order;

-- name: InsertResponse :one
INSERT INTO responses (attempt_id, user_id, question_id, question_version, answer, is_correct, marks_awarded, time_spent_ms, context)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: SaveAttemptResponse :one
INSERT INTO responses (attempt_id, user_id, question_id, question_version, answer, time_spent_ms, context)
VALUES ($1, $2, $3, $4, $5, $6, 'test')
ON CONFLICT (attempt_id, question_id) WHERE attempt_id IS NOT NULL
DO UPDATE SET answer = EXCLUDED.answer,
              time_spent_ms = coalesce(responses.time_spent_ms, 0) + coalesce(EXCLUDED.time_spent_ms, 0),
              answered_at = now()
RETURNING *;

-- name: DeleteAttemptResponse :exec
DELETE FROM responses WHERE attempt_id = $1 AND question_id = $2;

-- name: SetResponseResult :exec
UPDATE responses SET is_correct = $2, marks_awarded = $3 WHERE id = $1;

-- name: ListAttemptResponses :many
SELECT * FROM responses WHERE attempt_id = $1;

-- name: ListPracticeCandidates :many
-- Published questions for a topic with what this student did on them.
SELECT q.id, q.difficulty,
       coalesce(q.rating, 700 + (q.difficulty - 1) * 150)::float8 AS rating,
       coalesce((SELECT max(r.answered_at) FROM responses r WHERE r.user_id = sqlc.arg('user_id') AND r.question_id = q.id), '1970-01-01T00:00:00Z')::timestamptz AS last_answered_at,
       coalesce((SELECT r.is_correct FROM responses r WHERE r.user_id = sqlc.arg('user_id') AND r.question_id = q.id AND r.is_correct IS NOT NULL
         ORDER BY r.answered_at DESC LIMIT 1), false)::boolean AS last_correct,
       (SELECT count(*) FROM responses r WHERE r.user_id = sqlc.arg('user_id') AND r.question_id = q.id)::int AS times_answered
FROM questions q JOIN question_topics qt ON qt.question_id = q.id
WHERE qt.topic_id = sqlc.arg('topic_id') AND q.review_status = 'published'
ORDER BY q.id;

-- name: ListChapterPublishedQuestions :many
SELECT DISTINCT q.id, q.difficulty, coalesce(q.marks_hint, 1)::float8 AS marks
FROM questions q JOIN question_topics qt ON qt.question_id = q.id JOIN topics t ON t.id = qt.topic_id
WHERE t.chapter_id = $1 AND q.review_status = 'published';

-- name: ListTopicPublishedQuestions :many
SELECT q.id, q.difficulty, coalesce(q.marks_hint, 1)::float8 AS marks
FROM questions q JOIN question_topics qt ON qt.question_id = q.id
WHERE qt.topic_id = $1 AND q.review_status = 'published';

-- name: CreateTest :one
INSERT INTO tests (kind, title, exam_id, subject_id, topic_id, chapter_id, duration_sec, scoring_rule_id, status, pass_fraction, created_for)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'published', $9, $10)
RETURNING *;

-- name: AddTestQuestion :exec
INSERT INTO test_questions (test_id, question_id, marks, sort_order) VALUES ($1, $2, $3, $4);

-- name: CreateAttempt :one
INSERT INTO test_attempts (user_id, test_id, deadline_at) VALUES ($1, $2, $3) RETURNING *;

-- name: FindOpenAttempt :one
SELECT a.* FROM test_attempts a JOIN tests t ON t.id = a.test_id
WHERE a.user_id = sqlc.arg('user_id') AND a.status = 'in_progress' AND t.kind = sqlc.arg('kind')
  AND (t.topic_id = sqlc.narg('topic_id') OR t.chapter_id = sqlc.narg('chapter_id'))
ORDER BY a.started_at DESC LIMIT 1;

-- name: GetAttemptWithTest :one
SELECT a.id, a.user_id, a.test_id, a.started_at, a.deadline_at, a.submitted_at, a.status, a.score, a.max_score, a.state,
       t.kind, t.title, t.topic_id, t.chapter_id, t.duration_sec, t.scoring_rule_id, t.pass_fraction
FROM test_attempts a JOIN tests t ON t.id = a.test_id
WHERE a.id = $1;

-- name: ListTestQuestions :many
SELECT tq.question_id, tq.marks::float8 AS marks, tq.sort_order, q.type_code
FROM test_questions tq JOIN questions q ON q.id = tq.question_id
WHERE tq.test_id = $1 ORDER BY tq.sort_order;

-- name: UpdateAttemptState :exec
UPDATE test_attempts SET state = $2 WHERE id = $1 AND status = 'in_progress';

-- name: FinishAttempt :one
UPDATE test_attempts SET status = $2, submitted_at = now(), score = $3, max_score = $4
WHERE id = $1 AND status = 'in_progress'
RETURNING *;

-- name: GetScoringRule :one
SELECT * FROM scoring_rules WHERE id = $1;

-- name: GetScoringRuleForExam :one
SELECT * FROM scoring_rules WHERE exam_id = $1 ORDER BY created_at LIMIT 1;

-- name: GetSubjectForChapter :one
SELECT subject_id FROM chapters WHERE id = $1;

-- name: GetChapter :one
SELECT * FROM chapters WHERE id = $1;

-- name: RecordBossDefeat :execrows
INSERT INTO boss_defeats (user_id, chapter_id, attempt_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: ListBossDefeats :many
SELECT chapter_id, defeated_at FROM boss_defeats WHERE user_id = $1;

-- name: GetTopicInfo :one
SELECT id, chapter_id, name, expected_time_sec FROM topics WHERE id = $1;

-- name: GetQuestionKeyInfo :one
SELECT q.type_code, q.version, q.difficulty, coalesce(q.marks_hint, 1)::float8 AS marks
FROM questions q WHERE q.id = $1 AND q.review_status = 'published';
