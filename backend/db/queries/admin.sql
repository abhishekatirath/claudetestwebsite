-- Days 45-87: admin panel, review queue, pilot tools.

-- ---- game rules (Day 45) ----

-- name: ListXPRules :many
SELECT * FROM xp_rules ORDER BY code;

-- name: UpdateXPRule :one
UPDATE xp_rules SET base_xp = $2, daily_cap = $3, is_active = $4 WHERE code = $1 RETURNING *;

-- name: GetActiveMasteryConfigRow :one
SELECT * FROM mastery_config WHERE is_active;

-- name: DeactivateMasteryConfigs :exec
UPDATE mastery_config SET is_active = false WHERE is_active;

-- name: InsertMasteryConfig :one
INSERT INTO mastery_config (version, settings, is_active)
SELECT coalesce(max(version), 0) + 1, $1, true FROM mastery_config
RETURNING *;

-- ---- users and roles (Day 46) ----

-- name: AdminListUsers :many
SELECT u.id, u.email::text AS email, u.display_name, u.status, u.created_at, u.last_login_at,
       coalesce((SELECT array_agg(r.code ORDER BY r.code) FROM user_roles ur JOIN roles r ON r.id = ur.role_id
                 WHERE ur.user_id = u.id), '{}')::text[] AS roles
FROM users u
WHERE sqlc.arg('q')::text = '' OR u.email ILIKE '%' || sqlc.arg('q') || '%' OR u.display_name ILIKE '%' || sqlc.arg('q') || '%'
ORDER BY u.created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: AdminGetUserRoles :many
SELECT r.code FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = $1 ORDER BY r.code;

-- name: AdminUserExists :one
SELECT count(*)::int FROM users WHERE id = $1;

-- name: AdminDeleteUserRoles :exec
DELETE FROM user_roles WHERE user_id = $1 AND role_id IN (SELECT id FROM roles WHERE code <> 'student');

-- name: AdminGrantRole :exec
INSERT INTO user_roles (user_id, role_id, granted_by)
SELECT sqlc.arg('user_id'), id, sqlc.arg('granted_by') FROM roles WHERE code = sqlc.arg('role')
ON CONFLICT DO NOTHING;

-- name: AdminSetUserStatus :execrows
UPDATE users SET status = $2 WHERE id = $1 AND status <> 'deleted';

-- name: AdminCountAdmins :one
SELECT count(*)::int FROM user_roles ur JOIN roles r ON r.id = ur.role_id JOIN users u ON u.id = ur.user_id
WHERE r.code = 'admin' AND u.status = 'active';

-- ---- syllabus (Day 47, 79, 80) ----

-- name: AdminCreateChapter :one
INSERT INTO chapters (subject_id, slug, name, description, sort_order, unlock_mastery_threshold)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: AdminUpdateChapter :one
UPDATE chapters SET name = $2, description = $3, sort_order = $4, unlock_mastery_threshold = $5
WHERE id = $1 RETURNING *;

-- name: AdminCreateTopic :one
INSERT INTO topics (chapter_id, slug, name, learning_objectives, expected_time_sec, sort_order)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: AdminUpdateTopic :one
UPDATE topics SET name = $2, learning_objectives = $3, expected_time_sec = $4, sort_order = $5
WHERE id = $1 RETURNING *;

-- name: AdminGetSubject :one
SELECT * FROM subjects WHERE id = $1;

-- name: AdminCreateSubject :one
INSERT INTO subjects (slug, name, description) VALUES ($1, $2, $3) RETURNING *;

-- name: AdminCloneChapters :many
-- Copies the chapter structure of one subject into another (no content).
INSERT INTO chapters (subject_id, slug, name, description, sort_order, unlock_mastery_threshold)
SELECT sqlc.arg('to_subject')::uuid, c.slug, c.name, c.description, c.sort_order, c.unlock_mastery_threshold
FROM chapters c WHERE c.subject_id = sqlc.arg('from_subject')::uuid
RETURNING id, slug;

-- name: AdminCloneTopics :exec
INSERT INTO topics (chapter_id, slug, name, learning_objectives, expected_time_sec, sort_order)
SELECT sqlc.arg('to_chapter'), t.slug, t.name, t.learning_objectives, t.expected_time_sec, t.sort_order
FROM topics t JOIN chapters c ON c.id = t.chapter_id
WHERE c.subject_id = sqlc.arg('from_subject') AND c.slug = sqlc.arg('chapter_slug');

-- name: AdminListSyllabi :many
SELECT s.*, (SELECT count(*) FROM syllabus_subjects ss WHERE ss.syllabus_id = s.id)::int AS subjects
FROM syllabi s WHERE exam_id = $1 ORDER BY created_at DESC;

-- name: AdminGetSyllabus :one
SELECT * FROM syllabi WHERE id = $1;

-- name: AdminCreateSyllabus :one
INSERT INTO syllabi (exam_id, version_label, source_url, notes) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: AdminCopySyllabusSubjects :exec
INSERT INTO syllabus_subjects (syllabus_id, subject_id, weight_hint, sort_order)
SELECT sqlc.arg('to_syllabus')::uuid, ss.subject_id, ss.weight_hint, ss.sort_order FROM syllabus_subjects ss WHERE ss.syllabus_id = sqlc.arg('from_syllabus')::uuid;

-- name: AdminVerifySyllabus :one
UPDATE syllabi SET verified_at = now(), verified_by = $2, source_url = coalesce(sqlc.narg('source_url'), source_url)
WHERE id = $1 RETURNING *;

-- name: AdminClearCurrentSyllabus :exec
UPDATE syllabi SET is_current = false WHERE exam_id = $1 AND is_current;

-- name: AdminSetCurrentSyllabus :one
UPDATE syllabi SET is_current = true WHERE id = $1 RETURNING *;

-- ---- review queue (Days 50-53) ----

-- name: ReviewQueue :many
SELECT 'question'::text AS entity_type, q.id, left(q.stem_md, 140)::text AS title, q.author_id, q.version, q.updated_at,
       coalesce((SELECT t.name FROM question_topics qt JOIN topics t ON t.id = qt.topic_id WHERE qt.question_id = q.id ORDER BY qt.is_primary DESC LIMIT 1), '')::text AS topic_name
FROM questions q WHERE q.review_status = sqlc.arg('status')::review_status
UNION ALL
SELECT 'lesson', l.id, l.title, l.author_id, l.version, l.updated_at, t.name
FROM lessons l JOIN topics t ON t.id = l.topic_id WHERE l.review_status = sqlc.arg('status')::review_status
UNION ALL
SELECT 'card', c.id, c.title, c.author_id, c.version, c.updated_at, t.name
FROM revision_cards c JOIN topics t ON t.id = c.topic_id WHERE c.review_status = sqlc.arg('status')::review_status
UNION ALL
SELECT 'interview', i.id, left(i.question_md, 140), i.author_id, i.version, i.updated_at, coalesce(t.name, '')
FROM interview_questions i LEFT JOIN topics t ON t.id = i.topic_id WHERE i.review_status = sqlc.arg('status')::review_status
ORDER BY 6;

-- name: InsertContentReview :one
INSERT INTO content_reviews (entity_type, entity_id, version, reviewer_id, decision, comments)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: ListContentReviews :many
SELECT cr.*, u.display_name AS reviewer_name FROM content_reviews cr JOIN users u ON u.id = cr.reviewer_id
WHERE cr.entity_type = $1 AND cr.entity_id = $2 ORDER BY cr.decided_at DESC;

-- name: LastApproval :one
SELECT * FROM content_reviews WHERE entity_type = $1 AND entity_id = $2 AND version = $3 AND decision = 'approved'
ORDER BY decided_at DESC LIMIT 1;

-- name: SetQuestionReview :one
UPDATE questions SET review_status = sqlc.arg('status')::review_status,
  published_at = CASE WHEN sqlc.arg('status')::review_status = 'published' THEN now() ELSE published_at END
WHERE id = sqlc.arg('id') RETURNING id, author_id, version, review_status;

-- name: SetLessonReview :one
UPDATE lessons SET review_status = sqlc.arg('status')::review_status,
  published_at = CASE WHEN sqlc.arg('status')::review_status = 'published' THEN now() ELSE published_at END
WHERE id = sqlc.arg('id') RETURNING id, author_id, version, review_status;

-- name: SetCardReview :one
UPDATE revision_cards SET review_status = sqlc.arg('status')::review_status,
  published_at = CASE WHEN sqlc.arg('status')::review_status = 'published' THEN now() ELSE published_at END
WHERE id = sqlc.arg('id') RETURNING id, author_id, version, review_status;

-- name: SetInterviewReview :one
UPDATE interview_questions SET review_status = sqlc.arg('status')::review_status,
  published_at = CASE WHEN sqlc.arg('status')::review_status = 'published' THEN now() ELSE published_at END
WHERE id = sqlc.arg('id') RETURNING id, author_id, version, review_status;

-- name: InsertQuestionVersion :exec
INSERT INTO question_versions (question_id, version, snapshot) VALUES ($1, $2, $3)
ON CONFLICT (question_id, version) DO UPDATE SET snapshot = EXCLUDED.snapshot;

-- name: SetQuestionPYQ :one
UPDATE questions SET is_official_pyq = $2, exam_year = $3, copyright_status = $4 WHERE id = $1 RETURNING *;

-- ---- reports (Day 65) ----

-- name: CreateQuestionReport :one
INSERT INTO question_reports (question_id, user_id, reason, details) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: CountOpenReportsByUser :one
SELECT count(*)::int FROM question_reports WHERE question_id = $1 AND user_id = $2 AND status = 'open';

-- name: ListQuestionReports :many
SELECT r.*, left(q.stem_md, 140)::text AS stem_preview
FROM question_reports r JOIN questions q ON q.id = r.question_id
WHERE (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status'))
ORDER BY r.created_at DESC LIMIT 200;

-- name: ResolveQuestionReport :one
UPDATE question_reports SET status = $2, resolved_by = $3, resolved_at = now() WHERE id = $1 RETURNING *;

-- ---- settings and invites (Days 60, 72) ----

-- name: ListAppSettings :many
SELECT * FROM app_settings ORDER BY key;

-- name: GetAppSetting :one
SELECT value FROM app_settings WHERE key = $1;

-- name: SetAppSetting :execrows
UPDATE app_settings SET value = $2, updated_by = $3, updated_at = now() WHERE key = $1;

-- name: ListInviteCodes :many
SELECT * FROM invite_codes ORDER BY created_at DESC LIMIT 500;

-- name: CreateInviteCode :one
INSERT INTO invite_codes (code, note, max_uses, expires_at, created_by) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: SetInviteDisabled :one
UPDATE invite_codes SET disabled = $2 WHERE code = $1 RETURNING *;

-- ---- pilot analytics (Days 61-75) ----

-- name: PilotFunnel :one
SELECT
  (SELECT count(*) FROM users u WHERE EXISTS (SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id AND r.code = 'student'))::int AS registered,
  (SELECT count(*) FROM student_profiles WHERE onboarding_step = 'done')::int AS onboarded,
  (SELECT count(DISTINCT user_id) FROM lesson_progress)::int AS opened_lesson,
  (SELECT count(DISTINCT user_id) FROM responses)::int AS answered_question,
  (SELECT count(DISTINCT user_id) FROM test_attempts WHERE status = 'submitted')::int AS finished_test,
  (SELECT count(DISTINCT user_id) FROM user_activity_days)::int AS active_ever;

-- name: ActiveUsersSince :one
SELECT count(DISTINCT user_id)::int FROM user_activity_days WHERE day >= $1;

-- name: ReturningUsers :one
-- Students active on at least two different days in the window.
SELECT count(*)::int FROM (
  SELECT user_id FROM user_activity_days WHERE day >= $1 GROUP BY user_id HAVING count(*) >= 2
) t;

-- name: MissionStats :one
SELECT count(*)::int AS assigned, count(*) FILTER (WHERE status = 'completed')::int AS completed
FROM user_missions WHERE for_date >= $1;

-- name: MistakeStats :one
SELECT count(*)::int AS total, count(*) FILTER (WHERE status = 'defeated')::int AS defeated,
       count(*) FILTER (WHERE explanation_viewed_at IS NOT NULL)::int AS explained
FROM mistake_records WHERE created_at >= $1;

-- name: MistakeCategoryStats :many
SELECT category, count(*)::int AS n FROM mistake_records WHERE created_at >= $1 GROUP BY category ORDER BY n DESC;

-- name: QuestionQuality :many
-- Published questions with enough answers to judge: very easy or very hard
-- ones, and those students report, are worth a second look.
SELECT q.id, left(q.stem_md, 120)::text AS stem_preview, q.difficulty,
       count(r.id)::int AS answers,
       coalesce(avg(CASE WHEN r.is_correct THEN 1.0 ELSE 0.0 END), 0)::float8 AS accuracy,
       coalesce(avg(r.time_spent_ms), 0)::float8 AS avg_ms,
       (SELECT count(*) FROM question_reports qr WHERE qr.question_id = q.id AND qr.status = 'open')::int AS open_reports
FROM questions q LEFT JOIN responses r ON r.question_id = q.id
WHERE q.review_status = 'published'
GROUP BY q.id
ORDER BY open_reports DESC, answers DESC
LIMIT 100;

-- name: XPBalance :many
-- Game balance (Day 67): XP paid per rule over the window.
SELECT rule_code, count(*)::int AS events, coalesce(sum(amount), 0)::int AS xp, count(DISTINCT user_id)::int AS students
FROM xp_transactions WHERE created_at >= $1 GROUP BY rule_code ORDER BY xp DESC;

-- name: LevelSpread :many
SELECT level, count(*)::int AS students FROM user_progress GROUP BY level ORDER BY level;

-- ---- coverage (Day 76) ----

-- name: ContentCoverage :many
SELECT c.name AS chapter_name, c.sort_order AS chapter_order, t.id AS topic_id, t.name AS topic_name, t.sort_order,
  (SELECT count(*) FROM lessons l WHERE l.topic_id = t.id AND l.review_status = 'published')::int AS lessons,
  (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id WHERE qt.topic_id = t.id AND q.review_status = 'published')::int AS questions,
  (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id WHERE qt.topic_id = t.id AND q.review_status = 'published' AND q.difficulty <= 2)::int AS easy,
  (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id WHERE qt.topic_id = t.id AND q.review_status = 'published' AND q.difficulty = 3)::int AS medium,
  (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id WHERE qt.topic_id = t.id AND q.review_status = 'published' AND q.difficulty >= 4)::int AS hard,
  (SELECT count(*) FROM revision_cards rc WHERE rc.topic_id = t.id AND rc.review_status = 'published')::int AS cards,
  (SELECT count(*) FROM interview_questions iq WHERE iq.topic_id = t.id AND iq.review_status = 'published')::int AS interview,
  (SELECT count(*) FROM question_topics qt JOIN questions q ON q.id = qt.question_id WHERE qt.topic_id = t.id AND q.review_status IN ('draft', 'in_review', 'changes_requested', 'approved'))::int AS in_progress
FROM topics t JOIN chapters c ON c.id = t.chapter_id JOIN subjects s ON s.id = c.subject_id
WHERE s.slug = $1
ORDER BY c.sort_order, t.sort_order;

-- ---- leaderboards (Day 68) ----

-- name: LeaderboardAccuracy :many
SELECT u.id AS user_id, u.display_name, count(r.id)::int AS answers,
       avg(CASE WHEN r.is_correct THEN 1.0 ELSE 0.0 END)::float8 AS value
FROM responses r JOIN users u ON u.id = r.user_id JOIN student_profiles sp ON sp.user_id = u.id
WHERE r.answered_at >= sqlc.arg('since') AND sp.leaderboard_opt_in AND u.status = 'active' AND r.is_correct IS NOT NULL
GROUP BY u.id HAVING count(r.id) >= sqlc.arg('min_answers')::int
ORDER BY value DESC, answers DESC LIMIT 50;

-- name: LeaderboardConsistency :many
SELECT u.id AS user_id, u.display_name, count(*)::int AS answers, count(*)::float8 AS value
FROM user_activity_days d JOIN users u ON u.id = d.user_id JOIN student_profiles sp ON sp.user_id = u.id
WHERE d.day >= sqlc.arg('since')::date AND sp.leaderboard_opt_in AND u.status = 'active'
GROUP BY u.id ORDER BY value DESC, u.display_name LIMIT 50;

-- name: LeaderboardMastery :many
SELECT u.id AS user_id, u.display_name, count(*)::int AS answers, count(*)::float8 AS value
FROM topic_mastery tm JOIN users u ON u.id = tm.user_id JOIN student_profiles sp ON sp.user_id = u.id
WHERE tm.mastered_at >= sqlc.arg('since') AND sp.leaderboard_opt_in AND u.status = 'active'
GROUP BY u.id ORDER BY value DESC, u.display_name LIMIT 50;

-- ---- Interview Hall (Day 71) ----

-- name: CreateInterviewQuestion :one
INSERT INTO interview_questions (topic_id, role, difficulty, question_md, model_answer_md, key_points, author_id)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: UpdateInterviewQuestion :one
UPDATE interview_questions SET topic_id = $2, role = $3, difficulty = $4, question_md = $5, model_answer_md = $6,
  key_points = $7, version = version + CASE WHEN review_status = 'changes_requested' THEN 1 ELSE 0 END,
  review_status = 'draft'
WHERE id = $1 RETURNING *;

-- name: GetInterviewQuestion :one
SELECT * FROM interview_questions WHERE id = $1;

-- name: ListInterviewForStaff :many
SELECT * FROM interview_questions
WHERE (sqlc.narg('status')::review_status IS NULL OR review_status = sqlc.narg('status'))
ORDER BY updated_at DESC LIMIT 200;

-- name: ListPublishedInterview :many
SELECT i.id, i.topic_id, i.role, i.difficulty, i.question_md, coalesce(t.name, '')::text AS topic_name,
  coalesce((SELECT max(a.confidence) FROM interview_attempts a WHERE a.question_id = i.id AND a.user_id = sqlc.arg('user_id')), 0)::int AS best_confidence,
  (SELECT count(*) FROM interview_attempts a WHERE a.question_id = i.id AND a.user_id = sqlc.arg('user_id'))::int AS tries
FROM interview_questions i LEFT JOIN topics t ON t.id = i.topic_id
WHERE i.review_status = 'published'
  AND (sqlc.narg('role')::text IS NULL OR i.role = sqlc.narg('role'))
  AND (sqlc.narg('topic_id')::uuid IS NULL OR i.topic_id = sqlc.narg('topic_id'))
ORDER BY i.difficulty, i.created_at;

-- name: GetPublishedInterview :one
SELECT * FROM interview_questions WHERE id = $1 AND review_status = 'published';

-- name: CreateInterviewAttempt :one
INSERT INTO interview_attempts (user_id, question_id, confidence, notes) VALUES ($1, $2, $3, $4) RETURNING *;

-- ---- tutor prototype (Day 72) ----

-- name: TutorSearch :many
-- Retrieval only: published lessons and revision cards that match the words.
SELECT 'lesson'::text AS kind, l.id, l.title, t.name AS topic_name, t.id AS topic_id,
       ts_headline('english', l.body_md, plainto_tsquery('english', sqlc.arg('q')), 'MaxWords=40, MinWords=15')::text AS excerpt,
       ts_rank(to_tsvector('english', l.title || ' ' || l.body_md), plainto_tsquery('english', sqlc.arg('q')))::float8 AS rank
FROM lessons l JOIN topics t ON t.id = l.topic_id
WHERE l.review_status = 'published' AND to_tsvector('english', l.title || ' ' || l.body_md) @@ plainto_tsquery('english', sqlc.arg('q'))
UNION ALL
SELECT 'card', c.id, c.title, t.name, t.id,
       ts_headline('english', c.front_md || ' ' || c.back_md, plainto_tsquery('english', sqlc.arg('q')), 'MaxWords=40, MinWords=15'),
       ts_rank(to_tsvector('english', c.title || ' ' || c.front_md || ' ' || c.back_md), plainto_tsquery('english', sqlc.arg('q')))::float8
FROM revision_cards c JOIN topics t ON t.id = c.topic_id
WHERE c.review_status = 'published' AND to_tsvector('english', c.title || ' ' || c.front_md || ' ' || c.back_md) @@ plainto_tsquery('english', sqlc.arg('q'))
ORDER BY 7 DESC LIMIT 5;

-- name: LogTutorQuery :exec
INSERT INTO tutor_queries (user_id, question, result_ids) VALUES ($1, $2, $3);

-- name: PurgeTutorQueries :execrows
DELETE FROM tutor_queries WHERE created_at < $1;

-- name: TopicIDsBySlug :many
SELECT id FROM topics WHERE slug = $1;
