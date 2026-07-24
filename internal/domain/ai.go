package domain

import (
	"context"
)

// AIMealItemResult represents structured JSON output for a single ingredient from Gemini Vision.
type AIMealItemResult struct {
	Name         string  `json:"name"`
	WeightGrams  float64 `json:"weight_grams"`
	CarbsGrams   float64 `json:"carbs_grams"`
	ProteinGrams float64 `json:"protein_grams"`
	FatGrams     float64 `json:"fat_grams"`
	Calories     float64 `json:"calories"`
	Confidence   float64 `json:"confidence"`
}

// AINutritionResult represents structured JSON output for complete nutrition metrics from Gemini Vision.
type AINutritionResult struct {
	Calories              float64 `json:"calories"`
	ProteinGrams          float64 `json:"protein_grams"`
	FatGrams              float64 `json:"fat_grams"`
	CarbsGrams            float64 `json:"carbs_grams"`
	FiberGrams            float64 `json:"fiber_grams"`
	SugarGrams            float64 `json:"sugar_grams"`
	BreadUnitsXE          float64 `json:"bread_units_xe"`
	GlycemicLoad          float64 `json:"glycemic_load"`
	DigestionSpeed        string  `json:"digestion_speed"`
	SecondWaveProbability float64 `json:"second_wave_probability"`
}

// AIMealRecognitionResult represents the complete structured payload returned by Gemini Vision.
type AIMealRecognitionResult struct {
	DishName         string            `json:"dish_name"`
	TotalWeightGrams float64           `json:"total_weight_grams"`
	ConfidenceScore  float64           `json:"confidence_score"`
	Nutrition        AINutritionResult `json:"nutrition"`
	Items            []AIMealItemResult `json:"items"`
}

// AIService defines the contract for AI meal photo recognition.
type AIService interface {
	AnalyzeMealImage(ctx context.Context, imageBytes []byte, mimeType string) (*AIMealRecognitionResult, []byte, error)
}
