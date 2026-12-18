-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: TouchLastLogin :exec
UPDATE users SET last_login_at = now() WHERE id = $1;

-- name: AddUserRole :exec
INSERT INTO user_roles (user_id, role_id, granted_by)
SELECT $1, r.id, sqlc.narg('granted_by') FROM roles r WHERE r.code = sqlc.arg('role_code')
ON CONFLICT DO NOTHING;

-- name: ListUserRoles :many
SELECT r.code FROM user_roles ur JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1 ORDER BY r.code;

-- name: CreateStudentProfile :exec
INSERT INTO student_profiles (user_id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: GetStudentProfile :one
SELECT * FROM student_profiles WHERE user_id = $1;

-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at, user_agent, ip)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens WHERE token_hash = $1;

-- name: RevokeRefreshToken :execrows
UPDATE refresh_tokens SET revoked_at = now(), replaced_by = sqlc.narg('replaced_by')
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeTokenFamily :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL;

-- name: RevokeAllUserTokens :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: InsertAuditLog :exec
INSERT INTO audit_log (actor_id, action, entity, entity_id, diff)
VALUES ($1, $2, $3, $4, $5);

-- name: UseInviteCode :execrows
-- Counts one use of an invite code if it is still valid.
UPDATE invite_codes SET uses = uses + 1
WHERE code = $1 AND NOT disabled AND uses < max_uses AND (expires_at IS NULL OR expires_at > now());

-- name: SetUserInviteCode :exec
UPDATE users SET invite_code = $2 WHERE id = $1;
