-- name: AddFavorite :exec
INSERT INTO favorites (user_id, topic_id)
VALUES ($1, $2)
ON CONFLICT (user_id, topic_id) DO NOTHING;

-- name: RemoveFavorite :exec
DELETE FROM favorites WHERE user_id = $1 AND topic_id = $2;

-- name: IsFavorited :one
SELECT EXISTS (
    SELECT 1 FROM favorites WHERE user_id = $1 AND topic_id = $2
) AS favorited;

-- name: ListFavoriteTopics :many
SELECT
    t.id,
    t.title,
    t.replies_count,
    t.last_replied_at,
    t.created_at,
    u.id          AS author_id,
    u.username    AS author_username,
    u.avatar_url  AS author_avatar_url,
    n.id          AS node_id,
    n.name        AS node_name,
    n.title       AS node_title
FROM favorites f
JOIN topics t ON t.id = f.topic_id
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE f.user_id = $1
ORDER BY f.created_at DESC
LIMIT $2 OFFSET $3;
