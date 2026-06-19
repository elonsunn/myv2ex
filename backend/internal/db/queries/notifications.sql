-- name: CreateNotification :one
INSERT INTO notifications (user_id, actor_id, type, topic_id, reply_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListNotifications :many
SELECT
    nf.id,
    nf.type,
    nf.is_read,
    nf.created_at,
    nf.topic_id,
    a.id         AS actor_id,
    a.username   AS actor_username,
    a.avatar_url AS actor_avatar_url,
    t.title      AS topic_title
FROM notifications nf
JOIN users a ON a.id = nf.actor_id
LEFT JOIN topics t ON t.id = nf.topic_id
WHERE nf.user_id = $1
ORDER BY nf.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false;

-- name: MarkNotificationRead :exec
UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2;

-- name: MarkAllNotificationsRead :exec
UPDATE notifications SET is_read = true WHERE user_id = $1;
