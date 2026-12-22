-- name: GetUserByID :one
SELECT id, username, email, password_hash
FROM users
WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (username, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, username, email;

-- name: CreateNotification :exec
INSERT INTO notifications (username, message)
VALUES ($1, $2);
