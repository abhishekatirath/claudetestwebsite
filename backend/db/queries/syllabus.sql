-- Day 11: subjects, chapters and topics.

-- name: GetSubjectBySlug :one
SELECT * FROM subjects WHERE slug = $1;

-- name: ListExamSubjects :many
-- Subjects in an exam's current syllabus.
SELECT s.id, s.slug, s.name, s.description, ss.weight_hint, ss.sort_order,
       (SELECT count(*) FROM chapters c WHERE c.subject_id = s.id)::int AS chapter_count,
       (SELECT count(*) FROM topics t JOIN chapters c ON c.id = t.chapter_id WHERE c.subject_id = s.id)::int AS topic_count
FROM syllabi sy
JOIN syllabus_subjects ss ON ss.syllabus_id = sy.id
JOIN subjects s ON s.id = ss.subject_id
WHERE sy.exam_id = $1 AND sy.is_current
ORDER BY ss.sort_order, s.name;

-- name: ListChaptersBySubject :many
SELECT * FROM chapters WHERE subject_id = $1 ORDER BY sort_order, name;

-- name: ListTopicsBySubject :many
SELECT t.* FROM topics t JOIN chapters c ON c.id = t.chapter_id
WHERE c.subject_id = $1
ORDER BY c.sort_order, t.sort_order, t.name;

-- name: GetTopicDetail :one
SELECT t.id, t.slug, t.name, t.learning_objectives, t.expected_time_sec, t.sort_order,
       c.id AS chapter_id, c.slug AS chapter_slug, c.name AS chapter_name, c.sort_order AS chapter_sort_order,
       s.id AS subject_id, s.slug AS subject_slug, s.name AS subject_name,
       (SELECT count(*) FROM questions q JOIN question_topics qt ON qt.question_id = q.id
         WHERE qt.topic_id = t.id AND q.review_status = 'published')::int AS published_questions
FROM topics t
JOIN chapters c ON c.id = t.chapter_id
JOIN subjects s ON s.id = c.subject_id
WHERE t.id = $1;

-- name: TopicsExist :one
SELECT count(*)::int FROM topics WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListTopicMasteryForSubject :many
SELECT tm.topic_id, tm.mastery_score, tm.attempts
FROM topic_mastery tm
JOIN topics t ON t.id = tm.topic_id
JOIN chapters c ON c.id = t.chapter_id
WHERE tm.user_id = $1 AND c.subject_id = $2;

-- name: GetTopicMastery :one
SELECT mastery_score, attempts FROM topic_mastery WHERE user_id = $1 AND topic_id = $2;
