-- name: AverageGlucoseLast30Days :one
SELECT AVG(value)
FROM glucose_readings
WHERE user_id = $1
  AND created_at >= NOW() - INTERVAL '30 days';

-- name: MaxGlucoseLast30Days :one
SELECT MAX(value)
FROM glucose_readings
WHERE user_id = $1
  AND created_at >= NOW() - INTERVAL '30 days';

-- name: MinGlucoseLast30Days :one
SELECT MIN(value)
FROM glucose_readings
WHERE user_id = $1
  AND created_at >= NOW() - INTERVAL '30 days';

-- name: TotalCarbsToday :one
SELECT COALESCE(SUM(carbs_grams), 0)
FROM carb_intakes
WHERE user_id = $1
  AND created_at::date = CURRENT_DATE;

-- name: TotalInsulinToday :one
SELECT COALESCE(SUM(units), 0)
FROM insulin_doses
WHERE user_id = $1
  AND created_at::date = CURRENT_DATE;