-- name: GetNotifications :many
SELECT message
FROM notifications
WHERE username = $1
ORDER BY id DESC;
