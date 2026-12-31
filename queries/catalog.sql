-- name: GetCatalog :one
SELECT * FROM catalog
WHERE id = $1
AND is_deleted = FALSE
LIMIT 1;

-- name: ListCatalog :many
SELECT * FROM catalog
WHERE is_deleted = FALSE
ORDER BY id DESC;

-- name: CreateCatalog :one
INSERT INTO catalog (
    title, "type", thumbnail_object_key, created_at, updated_at
)
VALUES (
    $1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
RETURNING *;

-- name: UpdateCatalog :one
UPDATE catalog
    SET title = $2,
    "type" = $3,
    thumbnail_object_key = $4,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteCatalog :exec
UPDATE catalog
    SET is_deleted = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;
