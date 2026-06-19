-- name: CreateReply :one
INSERT INTO replies (topic_id, author_id, content)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListRepliesByTopic :many
SELECT
    r.id,
    r.content,
    r.created_at,
    u.id         AS author_id,
    u.username   AS author_username,
    u.avatar_url AS author_avatar_url
FROM replies r
JOIN users u ON u.id = r.author_id
WHERE r.topic_id = $1
ORDER BY r.created_at ASC
LIMIT $2 OFFSET $3;

-- name: GetReplyByID :one
SELECT * FROM replies WHERE id = $1;
