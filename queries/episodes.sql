-- name: GetEpisode :one
SELECT * FROM episodes
WHERE id = $1
AND is_deleted = FALSE
LIMIT 1;

-- name: ListEpisode :many
SELECT * FROM episodes
WHERE is_deleted = FALSE
AND catalog_id = $1
ORDER BY id DESC;

-- name: CreateEpisode :one
INSERT INTO episodes (
    id, title, status, catalog_id, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
RETURNING *;

-- name: UpdateEpisode :one
UPDATE episodes
    SET title = $2,
    status = $3,
    manifest_object_key = $4,
    duration = $5,
    catalog_id = $6,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteEpisode :exec
UPDATE episodes
    SET is_deleted = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateEpisodeStatus :one
UPDATE episodes
    SET status = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;
