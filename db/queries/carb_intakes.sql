-- name: CreateCarbIntake :one
INSERT INTO carb_intakes (
    user_id,
    carbs_grams,
    description
)
VALUES (
           $1,
           $2,
           $3
       )
    RETURNING *;

-- name: GetCarbIntake :one
SELECT *
FROM carb_intakes
WHERE id = $1;

-- name: ListCarbIntakesByUser :many
SELECT *
FROM carb_intakes
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListRecentCarbIntakes :many
SELECT *
FROM carb_intakes
WHERE user_id = $1
ORDER BY created_at DESC
    LIMIT $2;

-- name: UpdateCarbIntake :one
UPDATE carb_intakes
SET
    carbs_grams = $2,
    description = $3
WHERE id = $1
    RETURNING *;

-- name: DeleteCarbIntake :exec
DELETE FROM carb_intakes
WHERE id = $1;