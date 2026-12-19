-- Days 31-41: XP, levels, streaks, badges, missions, mastery and ratings.

-- name: GetXPRule :one
SELECT * FROM xp_rules WHERE code = $1 AND is_active;

-- name: SumXPSince :one
SELECT coalesce(sum(amount), 0)::int FROM xp_transactions
WHERE user_id = $1 AND rule_code = $2 AND created_at >= $3;

-- name: InsertXP :execrows
INSERT INTO xp_transactions (user_id, rule_code, amount, source_type, source_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, rule_code, source_type, source_id) DO NOTHING;

-- name: EnsureUserProgress :exec
INSERT INTO user_progress (user_id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: LockUserProgress :one
SELECT * FROM user_progress WHERE user_id = $1 FOR UPDATE;

-- name: AddXPToProgress :one
UPDATE user_progress SET
  total_xp = total_xp + sqlc.arg('amount')::int,
  level = (SELECT max(l.level) FROM levels l WHERE l.xp_required <= total_xp + sqlc.arg('amount')::int),
  updated_at = now()
WHERE user_id = sqlc.arg('user_id')
RETURNING *;

-- name: SetStreak :exec
UPDATE user_progress SET current_streak = $2, longest_streak = greatest(longest_streak, $2),
  last_active_date = $3, updated_at = now()
WHERE user_id = $1;

-- name: RecordActivityDay :exec
INSERT INTO user_activity_days (user_id, day) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListRecentXP :many
SELECT * FROM xp_transactions WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 20;

-- name: ListActiveBadges :many
SELECT * FROM badges WHERE is_active ORDER BY code;

-- name: AwardBadge :execrows
INSERT INTO user_badges (user_id, badge_code) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListUserBadges :many
SELECT b.code, b.name, b.description, ub.awarded_at
FROM user_badges ub JOIN badges b ON b.code = ub.badge_code
WHERE ub.user_id = $1 ORDER BY ub.awarded_at, b.code;

-- name: GetBadgeStats :one
SELECT
  (SELECT count(*) FROM responses r WHERE r.user_id = $1 AND r.is_correct IS NOT NULL)::int AS responses,
  (SELECT count(*) FROM responses r WHERE r.user_id = $1 AND r.is_correct)::int AS correct,
  (SELECT count(*) FROM lesson_progress lp WHERE lp.user_id = $1 AND lp.completed_at IS NOT NULL)::int AS lessons,
  (SELECT count(*) FROM test_attempts a WHERE a.user_id = $1 AND a.status <> 'in_progress')::int AS tests,
  (SELECT count(*) FROM topic_mastery tm WHERE tm.user_id = $1 AND tm.mastered_at IS NOT NULL)::int AS mastered,
  (SELECT count(*) FROM boss_defeats bd WHERE bd.user_id = $1)::int AS bosses,
  coalesce((SELECT up.current_streak FROM user_progress up WHERE up.user_id = $1), 0)::int AS streak,
  coalesce((SELECT up.level FROM user_progress up WHERE up.user_id = $1), 1)::int AS level;

-- name: ListMissionTemplates :many
SELECT * FROM mission_templates WHERE is_active ORDER BY code;

-- name: ListUserMissions :many
SELECT um.*, mt.title, mt.xp_reward, mt.params
FROM user_missions um JOIN mission_templates mt ON mt.code = um.template_code
WHERE um.user_id = $1 AND um.for_date = $2
ORDER BY mt.code;

-- name: InsertUserMission :exec
INSERT INTO user_missions (user_id, template_code, for_date, target) VALUES ($1, $2, $3, $4);

-- name: UpdateMissionProgress :one
UPDATE user_missions SET progress = $2,
  status = CASE WHEN sqlc.arg('done')::boolean THEN 'completed' ELSE status END,
  completed_at = CASE WHEN sqlc.arg('done')::boolean THEN now() ELSE completed_at END
WHERE id = $1 AND status = 'active'
RETURNING *;

-- name: GetActiveMasteryConfig :one
SELECT * FROM mastery_config WHERE is_active;

-- name: LockTopicMastery :one
SELECT * FROM topic_mastery WHERE user_id = $1 AND topic_id = $2 FOR UPDATE;

-- name: UpsertTopicMastery :one
INSERT INTO topic_mastery (user_id, topic_id, attempts, correct, recent_results, avg_time_ratio, mastery_score, last_practised_at, mastered_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now(), $8, now())
ON CONFLICT (user_id, topic_id) DO UPDATE SET
  attempts = EXCLUDED.attempts, correct = EXCLUDED.correct, recent_results = EXCLUDED.recent_results,
  avg_time_ratio = EXCLUDED.avg_time_ratio, mastery_score = EXCLUDED.mastery_score,
  last_practised_at = now(), mastered_at = EXCLUDED.mastered_at, updated_at = now()
RETURNING *;

-- name: InsertMistake :exec
INSERT INTO mistake_records (user_id, response_id, question_id, topic_id) VALUES ($1, $2, $3, $4)
ON CONFLICT (response_id) DO NOTHING;

-- name: UpsertRevision :exec
INSERT INTO revision_schedules (user_id, topic_id, interval_days, due_on, last_result)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, topic_id) DO UPDATE SET interval_days = EXCLUDED.interval_days,
  due_on = EXCLUDED.due_on, last_result = EXCLUDED.last_result;

-- name: GetRevision :one
SELECT * FROM revision_schedules WHERE user_id = $1 AND topic_id = $2;

-- name: LockStudentTopicRating :one
SELECT * FROM student_topic_ratings WHERE user_id = $1 AND topic_id = $2 FOR UPDATE;

-- name: UpsertStudentTopicRating :exec
INSERT INTO student_topic_ratings (user_id, topic_id, rating, answers, updated_at) VALUES ($1, $2, $3, $4, now())
ON CONFLICT (user_id, topic_id) DO UPDATE SET rating = EXCLUDED.rating, answers = EXCLUDED.answers, updated_at = now();

-- name: GetQuestionRating :one
SELECT coalesce(rating, 700 + (difficulty - 1) * 150)::float8 AS rating, rating_answers FROM questions WHERE id = $1;

-- name: SetQuestionRating :exec
UPDATE questions SET rating = $2, rating_answers = rating_answers + 1 WHERE id = $1;

-- name: GetProfileTimeZone :one
SELECT time_zone, exam_id FROM student_profiles WHERE user_id = $1;

-- name: ListTopicStats :many
-- Day 39: a student's performance per topic.
SELECT t.id AS topic_id, t.name, coalesce(tm.attempts, 0)::int AS attempts, coalesce(tm.correct, 0)::int AS correct,
       coalesce(tm.mastery_score, 0)::float8 AS mastery, coalesce(tm.avg_time_ratio, 0)::float8 AS avg_time_ratio,
       tm.last_practised_at, tm.mastered_at, coalesce(str.rating, 1000)::float8 AS rating, rs.due_on AS revision_due
FROM topics t
JOIN chapters c ON c.id = t.chapter_id
LEFT JOIN topic_mastery tm ON tm.topic_id = t.id AND tm.user_id = sqlc.arg('user_id')
LEFT JOIN student_topic_ratings str ON str.topic_id = t.id AND str.user_id = sqlc.arg('user_id')
LEFT JOIN revision_schedules rs ON rs.topic_id = t.id AND rs.user_id = sqlc.arg('user_id')
WHERE c.subject_id = sqlc.arg('subject_id')
ORDER BY c.sort_order, t.sort_order;

-- name: ListBadgeCatalogue :many
SELECT b.code, b.name, b.description, b.criteria, ub.awarded_at
FROM badges b LEFT JOIN user_badges ub ON ub.badge_code = b.code AND ub.user_id = $1
WHERE b.is_active ORDER BY ub.awarded_at NULLS LAST, b.code;

-- name: ListRevisionDue :many
SELECT rs.topic_id, t.name, rs.due_on, coalesce(tm.mastery_score, 0)::float8 AS mastery
FROM revision_schedules rs JOIN topics t ON t.id = rs.topic_id
LEFT JOIN topic_mastery tm ON tm.user_id = rs.user_id AND tm.topic_id = rs.topic_id
WHERE rs.user_id = $1 AND rs.due_on <= $2
ORDER BY rs.due_on, t.name LIMIT 20;

-- name: MissionAvailability :one
-- Day 88: what a student can do today, so missions they cannot finish are skipped.
SELECT
  -- Same rule as the revision screen (ListDueCards): due cards, plus new
  -- cards from topics the student has practised or read.
  (SELECT count(*) FROM revision_cards c
     LEFT JOIN user_card_states s ON s.card_id = c.id AND s.user_id = sqlc.arg('user_id')
     WHERE c.review_status = 'published'
       AND (s.due_on <= sqlc.arg('today')::date
            OR (s.card_id IS NULL AND (
                EXISTS (SELECT 1 FROM topic_mastery tm WHERE tm.user_id = sqlc.arg('user_id') AND tm.topic_id = c.topic_id)
             OR EXISTS (SELECT 1 FROM lesson_progress lp JOIN lessons l ON l.id = lp.lesson_id
                        WHERE lp.user_id = sqlc.arg('user_id') AND l.topic_id = c.topic_id)))))::int AS cards,
  (SELECT count(*) FROM mistake_records m WHERE m.user_id = sqlc.arg('user_id') AND m.status <> 'defeated')::int AS mistakes,
  (SELECT count(*) FROM interview_questions i WHERE i.review_status = 'published')::int AS interviews;
