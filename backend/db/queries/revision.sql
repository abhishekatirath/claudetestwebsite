-- Days 42-44: Mistake Library, revision cards and recommendations.

-- name: ListMistakes :many
SELECT m.id, m.question_id, m.topic_id, m.category, m.status, m.followups_required, m.followups_correct,
       m.defeated_at, m.created_at, coalesce(t.name, '')::text AS topic_name, q.stem_md
FROM mistake_records m
JOIN questions q ON q.id = m.question_id
LEFT JOIN topics t ON t.id = m.topic_id
WHERE m.user_id = sqlc.arg('user_id')
  AND (sqlc.narg('status')::text IS NULL OR m.status = sqlc.narg('status'))
ORDER BY (m.status = 'defeated'), m.created_at DESC
LIMIT 100;

-- name: GetMistakeForUser :one
SELECT * FROM mistake_records WHERE id = $1 AND user_id = $2;

-- name: LockMistake :one
SELECT * FROM mistake_records WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: SetMistakeCategory :one
UPDATE mistake_records SET category = $3 WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: MarkMistakeExplanationViewed :exec
UPDATE mistake_records SET explanation_viewed_at = coalesce(explanation_viewed_at, now()),
  status = CASE WHEN status = 'open' THEN 'reviewing' ELSE status END
WHERE id = $1 AND user_id = $2;

-- name: UpdateMistakeProgress :one
UPDATE mistake_records SET followups_correct = $2, status = $3,
  defeated_at = CASE WHEN $3 = 'defeated' THEN now() ELSE defeated_at END
WHERE id = $1 RETURNING *;

-- name: MistakeCounts :one
SELECT count(*) FILTER (WHERE status <> 'defeated')::int AS open,
       count(*) FILTER (WHERE status = 'defeated')::int AS defeated
FROM mistake_records WHERE user_id = $1;

-- name: ListFollowupCandidates :many
-- Published questions in the mistake's topic, the missed one last.
SELECT q.id FROM questions q JOIN question_topics qt ON qt.question_id = q.id
WHERE qt.topic_id = sqlc.arg('topic_id') AND q.review_status = 'published'
ORDER BY (q.id = sqlc.arg('question_id')),
  (SELECT count(*) FROM responses r WHERE r.user_id = sqlc.arg('user_id') AND r.question_id = q.id), q.id
LIMIT 5;

-- ---- revision cards (staff) ----

-- name: CreateCard :one
INSERT INTO revision_cards (topic_id, kind, title, front_md, back_md, graph, author_id, source_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateCard :one
UPDATE revision_cards SET topic_id = $2, kind = $3, title = $4, front_md = $5, back_md = $6, graph = $7,
  review_status = 'draft', version = version + 1
WHERE id = $1 RETURNING *;

-- name: GetCard :one
SELECT * FROM revision_cards WHERE id = $1;

-- name: SetCardStatus :one
UPDATE revision_cards SET review_status = sqlc.arg(review_status)::review_status,
  published_at = CASE WHEN sqlc.arg(review_status)::review_status = 'published' THEN now() ELSE published_at END
WHERE id = sqlc.arg(id) RETURNING *;

-- name: ListCardsForStaff :many
SELECT * FROM revision_cards
WHERE (sqlc.narg('status')::review_status IS NULL OR review_status = sqlc.narg('status'))
  AND (sqlc.narg('topic_id')::uuid IS NULL OR topic_id = sqlc.narg('topic_id'))
ORDER BY updated_at DESC LIMIT 200;

-- ---- revision cards (students) ----

-- name: ListDueCards :many
-- Cards due today, then new cards from topics the student has practised.
SELECT c.*, coalesce(s.reps, 0)::int AS reps, t.name AS topic_name
FROM revision_cards c
JOIN topics t ON t.id = c.topic_id
LEFT JOIN user_card_states s ON s.card_id = c.id AND s.user_id = sqlc.arg('user_id')
WHERE c.review_status = 'published'
  AND (s.due_on <= sqlc.arg('today')
       OR (s.card_id IS NULL AND (sqlc.narg('topic_id')::uuid IS NOT NULL
           OR EXISTS (SELECT 1 FROM topic_mastery tm WHERE tm.user_id = sqlc.arg('user_id') AND tm.topic_id = c.topic_id)
           OR EXISTS (SELECT 1 FROM lesson_progress lp JOIN lessons l ON l.id = lp.lesson_id
                      WHERE lp.user_id = sqlc.arg('user_id') AND l.topic_id = c.topic_id))))
  AND (sqlc.narg('topic_id')::uuid IS NULL OR c.topic_id = sqlc.narg('topic_id'))
ORDER BY (s.card_id IS NULL), s.due_on, c.created_at
LIMIT sqlc.arg('lim');

-- name: GetPublishedCard :one
SELECT * FROM revision_cards WHERE id = $1 AND review_status = 'published';

-- name: GetCardState :one
SELECT * FROM user_card_states WHERE user_id = $1 AND card_id = $2 FOR UPDATE;

-- name: UpsertCardState :exec
INSERT INTO user_card_states (user_id, card_id, ease, interval_days, reps, lapses, due_on, last_reviewed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now())
ON CONFLICT (user_id, card_id) DO UPDATE SET ease = EXCLUDED.ease, interval_days = EXCLUDED.interval_days,
  reps = EXCLUDED.reps, lapses = EXCLUDED.lapses, due_on = EXCLUDED.due_on, last_reviewed_at = now();

-- name: CountDueCards :one
SELECT count(*)::int FROM user_card_states s JOIN revision_cards c ON c.id = s.card_id
WHERE s.user_id = $1 AND s.due_on <= $2 AND c.review_status = 'published';

-- ---- recommendations ----

-- name: ListTopicSignals :many
-- Everything needed to rank what a student should do next in a subject.
SELECT t.id AS topic_id, t.name AS topic_name, c.id AS chapter_id, c.name AS chapter_name, c.sort_order,
       coalesce(tm.attempts, 0)::int AS attempts, coalesce(tm.mastery_score, 0)::float8 AS mastery,
       rs.due_on AS revision_due,
       (SELECT count(*) FROM mistake_records m WHERE m.user_id = sqlc.arg('user_id') AND m.topic_id = t.id AND m.status <> 'defeated')::int AS open_mistakes,
       (SELECT count(*) FROM lessons l WHERE l.topic_id = t.id AND l.review_status = 'published'
          AND NOT EXISTS (SELECT 1 FROM lesson_progress lp WHERE lp.lesson_id = l.id AND lp.user_id = sqlc.arg('user_id') AND lp.completed_at IS NOT NULL))::int AS unread_lessons,
       (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id
          WHERE qt.topic_id = t.id AND q.review_status = 'published')::int AS questions
FROM topics t
JOIN chapters c ON c.id = t.chapter_id
LEFT JOIN topic_mastery tm ON tm.topic_id = t.id AND tm.user_id = sqlc.arg('user_id')
LEFT JOIN revision_schedules rs ON rs.topic_id = t.id AND rs.user_id = sqlc.arg('user_id')
WHERE c.subject_id = sqlc.arg('subject_id')
ORDER BY c.sort_order, t.sort_order;

-- name: GetResponseByID :one
SELECT * FROM responses WHERE id = $1;
