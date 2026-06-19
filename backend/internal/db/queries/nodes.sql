-- name: CreateNode :one
INSERT INTO nodes (name, title, description)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListNodes :many
SELECT * FROM nodes ORDER BY topics_count DESC, title ASC;

-- name: GetNodeByID :one
SELECT * FROM nodes WHERE id = $1;

-- name: GetNodeByName :one
SELECT * FROM nodes WHERE name = $1;

-- name: IncrementNodeTopicsCount :exec
UPDATE nodes SET topics_count = topics_count + 1 WHERE id = $1;
