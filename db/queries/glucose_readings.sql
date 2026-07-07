-- name: CreateGlucoseReading :one
INSERT INTO glucose_readings (
    user_id,
    value,
    unit,
    context,
    notes
)
VALUES (
           $1,
           $2,
           $3,
           $4,
           $5
       )
    RETURNING *;

-- name: GetGlucoseReading :one
SELECT *
FROM glucose_readings
WHERE id = $1;

-- name: ListGlucoseReadingsByUser :many
SELECT *
FROM glucose_readings
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListRecentGlucoseReadings :many
SELECT *
FROM glucose_readings
WHERE user_id = $1
ORDER BY created_at DESC
    LIMIT $2;

-- name: UpdateGlucoseReading :one
UPDATE glucose_readings
SET
    value = $2,
    unit = $3,
    context = $4,
    notes = $5
WHERE id = $1
    RETURNING *;

-- name: DeleteGlucoseReading :exec
DELETE FROM glucose_readings
WHERE id = $1;