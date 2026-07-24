package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// MealAnalysis represents an AI analysis of a meal photo.
type MealAnalysis struct {
	ID               uuid.UUID       `json:"id"`
	UserID           uuid.UUID       `json:"user_id"`
	PhotoURL         string          `json:"photo_url"`
	DishName         string          `json:"dish_name"`
	TotalWeightGrams float64         `json:"total_weight_grams"`
	ConfidenceScore  float64         `json:"confidence_score"`
	IsUncertain      bool            `json:"is_uncertain"`
	AIRawResponse    json.RawMessage `json:"ai_raw_response"`
	CreatedAt        time.Time       `json:"created_at"`

	Nutrition NutritionInfo `json:"nutrition"`
	Items     []MealItem    `json:"items"`
}

// NutritionInfo contains calculated nutritional values and glycemic metrics.
type NutritionInfo struct {
	ID                    uuid.UUID       `json:"id"`
	MealAnalysisID        uuid.UUID       `json:"meal_analysis_id"`
	Calories              float64         `json:"calories"`
	ProteinGrams          float64         `json:"protein_grams"`
	FatGrams              float64         `json:"fat_grams"`
	CarbsGrams            float64         `json:"carbs_grams"`
	FiberGrams            float64         `json:"fiber_grams"`
	SugarGrams            float64         `json:"sugar_grams"`
	BreadUnitsXE          float64         `json:"bread_units_xe"`
	GlycemicLoad          float64         `json:"glycemic_load"`
	DigestionSpeed        string          `json:"digestion_speed"` // "fast", "medium", "slow"
	SecondWaveProbability float64         `json:"second_wave_probability"`
	TimelineSummary       json.RawMessage `json:"timeline_summary"`
	CreatedAt             time.Time       `json:"created_at"`
}

// MealItem represents an individual component identified within a dish.
type MealItem struct {
	ID             uuid.UUID `json:"id"`
	MealAnalysisID uuid.UUID `json:"meal_analysis_id"`
	Name           string    `json:"name"`
	WeightGrams    float64   `json:"weight_grams"`
	CarbsGrams     float64   `json:"carbs_grams"`
	ProteinGrams   float64   `json:"protein_grams"`
	FatGrams       float64   `json:"fat_grams"`
	Calories       float64   `json:"calories"`
	Confidence     float64   `json:"confidence"`
	CreatedAt      time.Time `json:"created_at"`
}

// FilterMealOptions holds query parameters for history search.
type FilterMealOptions struct {
	UserID    uuid.UUID
	Search    string
	From      *time.Time
	To        *time.Time
	Limit     int
	Offset    int
}

// MealRepository defines data persistence for meal analyses.
type MealRepository interface {
	SaveAnalysis(ctx context.Context, analysis *MealAnalysis) error
	GetByID(ctx context.Context, id uuid.UUID) (*MealAnalysis, error)
	ListByUser(ctx context.Context, filter FilterMealOptions) ([]MealAnalysis, int64, error)
	DeleteByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

// MealService defines business operations for analyzing and managing meals.
type MealService interface {
	AnalyzeMealPhoto(ctx context.Context, userID uuid.UUID, imageBytes []byte, mimeType string) (*MealAnalysis, error)
	GetMealByID(ctx context.Context, userID, mealID uuid.UUID) (*MealAnalysis, error)
	GetUserMealHistory(ctx context.Context, filter FilterMealOptions) ([]MealAnalysis, int64, error)
}
