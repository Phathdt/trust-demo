-- name: RegisterAccount :one
-- Creates the user and its credentials in one statement so a half-registered account cannot exist.
WITH new_user AS (
    INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email, created_at
), new_credentials AS (
    INSERT INTO credentials (user_id, password_hash) SELECT id, $3 FROM new_user
)
SELECT id, name, email, created_at FROM new_user;

-- name: GetAccountByEmail :one
SELECT u.id, u.name, u.email, u.created_at, c.password_hash
FROM users u JOIN credentials c ON c.user_id = u.id
WHERE u.email = $1;

-- name: GetAccount :one
SELECT u.id, u.name, u.email, u.created_at, c.password_hash
FROM users u JOIN credentials c ON c.user_id = u.id
WHERE u.id = $1;
