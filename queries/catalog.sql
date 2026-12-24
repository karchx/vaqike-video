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
    id, title, "type", status, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
RETURNING *;

-- name: UpdateCatalog :one
UPDATE catalog
    SET title = $2,
    "type" = $3,
    status = $4,
    manifest_object_key = $5,
    thumbnail_object_key = $6,
    duration = $7,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteCatalog :exec
UPDATE catalog
    SET is_deleted = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateCatalogStatus :one
UPDATE catalog
    SET status = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;
