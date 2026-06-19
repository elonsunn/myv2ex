-- name: CreateTopic :one
INSERT INTO topics (title, content, author_id, node_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetTopicByID :one
SELECT
    t.id,
    t.title,
    t.content,
    t.replies_count,
    t.last_replied_at,
    t.created_at,
    u.id          AS author_id,
    u.username    AS author_username,
    u.avatar_url  AS author_avatar_url,
    n.id          AS node_id,
    n.name        AS node_name,
    n.title       AS node_title
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.id = $1;

-- name: ListTopics :many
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
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
ORDER BY COALESCE(t.last_replied_at, t.created_at) DESC
LIMIT $1 OFFSET $2;

-- name: ListTopicsByNode :many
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
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.node_id = $1
ORDER BY COALESCE(t.last_replied_at, t.created_at) DESC
LIMIT $2 OFFSET $3;

-- name: ListTopicsByAuthor :many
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
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.author_id = $1
ORDER BY t.created_at DESC
LIMIT $2 OFFSET $3;

-- name: SearchTopics :many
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
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.search_vector @@ plainto_tsquery('simple', $1)
ORDER BY ts_rank(t.search_vector, plainto_tsquery('simple', $1)) DESC
LIMIT $2 OFFSET $3;

-- name: TouchTopicOnReply :exec
UPDATE topics
SET replies_count   = replies_count + 1,
    last_replied_at = now(),
    updated_at      = now()
WHERE id = $1;
