-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (token, created_at, updated_at, expires_at, user_id)
VALUES (
        $1,
        NOW(),
        NOW(),
        NOW() + INTERVAL '60 days',
        $2
       );

-- name: GetUserFromRefreshToken :one
SELECT users.*
FROM users
JOIN refresh_tokens ON users.id = refresh_tokens.user_id
WHERE refresh_tokens.token = $1
  AND refresh_tokens.revoked_at IS NULL
  AND refresh_tokens.expires_at > NOW();

-- name: RevokeToken :exec
UPDATE refresh_tokens
SET
    revoked_at = NOW(),
    updated_at = NOW()
WHERE token = $1;