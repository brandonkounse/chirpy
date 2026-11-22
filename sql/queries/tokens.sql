-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (token, created_at, updated_at, expires_at, user_id)
VALUES (
        $1,
        NOW(),
        NOW(),
        NOW() + INTERVAL '60 days',
        $2
       );