-- name: CreateUser :one
INSERT INTO users (
    email,
    password_hash,
    target_low,
    target_high
)
VALUES (
           $1,
           $2,
           $3,
           $4
       )
    RETURNING *;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1;

-- name: UpdateUserTargets :one
UPDATE users
SET
    target_low = $2,
    target_high = $3
WHERE id = $1
    RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;