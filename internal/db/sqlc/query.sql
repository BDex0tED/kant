-- name: GetUserByTelegramID :one
SELECT id, telegram_id, icr, isf, target_bg, max_insulin_dose, nightscout_url, nightscout_api_token, created_at
FROM users
WHERE telegram_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (
    telegram_id, 
    icr, 
    isf, 
    target_bg, 
    max_insulin_dose, 
    nightscout_url, 
    nightscout_api_token
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, telegram_id, icr, isf, target_bg, max_insulin_dose, nightscout_url, nightscout_api_token, created_at;

-- name: CreateMealLog :one
INSERT INTO meal_logs (
    user_id, 
    carbs, 
    current_bg, 
    carb_dose, 
    correction_dose, 
    total_dose, 
    approved
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, user_id, carbs, current_bg, carb_dose, correction_dose, total_dose, approved, created_at;

-- name: ApproveMealLog :exec
UPDATE meal_logs
SET approved = TRUE
WHERE id = $1;
