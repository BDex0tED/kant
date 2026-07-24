package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DailyCarbsSummary represents carb intake aggregated by day.
type DailyCarbsSummary struct {
	Date       string  `json:"date"`
	TotalCarbs float64 `json:"total_carbs_grams"`
	TotalXE    float64 `json:"total_xe"`
	MealCount  int     `json:"meal_count"`
}

// MealDistribution breakdown by time of day (Breakfast, Lunch, Dinner, Snack).
type MealDistribution struct {
	Period     string  `json:"period"` // "morning", "afternoon", "evening", "night"
	Count      int     `json:"count"`
	TotalCarbs float64 `json:"total_carbs_grams"`
}

// TopFoodItem represents frequent food items detected in meals.
type TopFoodItem struct {
	Name        string  `json:"name"`
	Occurrence  int     `json:"occurrence"`
	AvgCarbs    float64 `json:"avg_carbs_grams"`
	TotalWeight float64 `json:"total_weight_grams"`
}

// AnalyticsSummary represents the aggregated statistics for a user over a period.
type AnalyticsSummary struct {
	UserID               uuid.UUID           `json:"user_id"`
	PeriodFrom           time.Time           `json:"period_from"`
	PeriodTo             time.Time           `json:"period_to"`
	TotalMeals           int                 `json:"total_meals"`
	TotalCarbsGrams      float64             `json:"total_carbs_grams"`
	AverageDailyCarbs    float64             `json:"average_daily_carbs"`
	AverageBreadUnitsXE  float64             `json:"average_bread_units_xe"`
	DailySummaries       []DailyCarbsSummary `json:"daily_summaries"`
	MealDistribution     []MealDistribution  `json:"meal_distribution"`
	TopFoods             []TopFoodItem       `json:"top_foods"`
}

// AnalyticsRepository defines persistent aggregation queries.
type AnalyticsRepository interface {
	GetUserAnalytics(ctx context.Context, userID uuid.UUID, from, to time.Time) (*AnalyticsSummary, error)
}

// AnalyticsService defines business logic for analytics generation.
type AnalyticsService interface {
	GetAnalytics(ctx context.Context, userID uuid.UUID, days int) (*AnalyticsSummary, error)
}
