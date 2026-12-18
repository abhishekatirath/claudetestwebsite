-- Days 16-18: the student's own profile and progress.

-- name: UpdateStudentProfile :one
UPDATE student_profiles SET
  exam_id            = CASE WHEN sqlc.arg('set_exam')::boolean THEN sqlc.narg('exam_id') ELSE exam_id END,
  education_level_id = CASE WHEN sqlc.arg('set_level')::boolean THEN sqlc.narg('education_level_id') ELSE education_level_id END,
  track_id           = CASE WHEN sqlc.arg('set_track')::boolean THEN sqlc.narg('track_id') ELSE track_id END,
  target_exam_date   = coalesce(sqlc.narg('target_exam_date'), target_exam_date),
  daily_minutes      = coalesce(sqlc.narg('daily_minutes'), daily_minutes),
  leaderboard_opt_in = coalesce(sqlc.narg('leaderboard_opt_in'), leaderboard_opt_in),
  onboarding_step    = sqlc.arg('onboarding_step'),
  updated_at         = now()
WHERE user_id = sqlc.arg('user_id')
RETURNING *;

-- name: ExamOffersLevel :one
SELECT EXISTS (SELECT 1 FROM exam_levels WHERE exam_id = $1 AND education_level_id = $2);

-- name: GetTrackByID :one
SELECT * FROM tracks WHERE id = $1;

-- name: GetEducationLevelByID :one
SELECT * FROM education_levels WHERE id = $1;

-- name: GetUserProgress :one
-- XP and level are read-only here; they only change through XP rules (Day 31).
SELECT coalesce(up.total_xp, 0)::int AS total_xp,
       (CASE WHEN up.last_active_date >= current_date - 1 THEN up.current_streak ELSE 0 END)::int AS current_streak,
       coalesce(up.longest_streak, 0)::int AS longest_streak,
       l.level, l.title, l.xp_required,
       coalesce((SELECT min(n.xp_required) FROM levels n WHERE n.level > l.level), l.xp_required)::int AS next_level_xp,
       (SELECT count(*) FROM topic_mastery tm WHERE tm.user_id = u.id AND tm.mastered_at IS NOT NULL)::int AS topics_mastered
FROM users u
LEFT JOIN user_progress up ON up.user_id = u.id
JOIN levels l ON l.level = coalesce(up.level, 1)
WHERE u.id = $1;
