-- name: CreateInsulinDose :one
INSERT INTO insulin_doses (
    user_id,
    units,
    type,
    notes
)
VALUES (
           $1,
           $2,
           $3,
           $4
       )
    RETURNING *;

-- name: GetInsulinDose :one
SELECT *
FROM insulin_doses
WHERE id = $1;

-- name: ListInsulinDosesByUser :many
SELECT *
FROM insulin_doses
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListRecentInsulinDoses :many
SELECT *
FROM insulin_doses
WHERE user_id = $1
ORDER BY created_at DESC
    LIMIT $2;

-- name: UpdateInsulinDose :one
UPDATE insulin_doses
SET
    units = $2,
    type = $3,
    notes = $4
WHERE id = $1
    RETURNING *;

-- name: DeleteInsulinDose :exec
DELETE FROM insulin_doses
WHERE id = $1;