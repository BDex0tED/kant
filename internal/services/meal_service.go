package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bdex0ted/kant/internal/cache"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MealService struct {
	mealRepo domain.MealRepository
	userRepo domain.UserRepository
	aiClient domain.AIService
	cache    *cache.Client
	logger   *zap.Logger
}

func NewMealService(
	mealRepo domain.MealRepository,
	userRepo domain.UserRepository,
	aiClient domain.AIService,
	cacheClient *cache.Client,
	logger *zap.Logger,
) *MealService {
	return &MealService{
		mealRepo: mealRepo,
		userRepo: userRepo,
		aiClient: aiClient,
		cache:    cacheClient,
		logger:   logger,
	}
}

func (s *MealService) AnalyzeMealPhoto(ctx context.Context, userID uuid.UUID, imageBytes []byte, mimeType string) (*domain.MealAnalysis, error) {
	if len(imageBytes) == 0 {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "image payload is empty", nil)
	}

	// 1. Get user settings to retrieve GramsPerXE
	settings, err := s.userRepo.GetSettingsByUserID(ctx, userID)
	gramsPerXE := 10.0
	if err == nil && settings != nil && settings.GramsPerXE > 0 {
		gramsPerXE = settings.GramsPerXE
	}

	// 2. Execute AI Vision recognition
	aiResult, rawJSON, err := s.aiClient.AnalyzeMealImage(ctx, imageBytes, mimeType)
	if err != nil {
		return nil, fmt.Errorf("meal_service.AnalyzeMealPhoto: %w", err)
	}

	// 3. Build domain models
	isUncertain := aiResult.ConfidenceScore < 0.60

	// Calculate XE using user settings
	xe := aiResult.Nutrition.CarbsGrams / gramsPerXE

	analysis := &domain.MealAnalysis{
		ID:               uuid.New(),
		UserID:           userID,
		PhotoURL:         "uploaded_photo", // Set by delivery handler or cloud storage
		DishName:         aiResult.DishName,
		TotalWeightGrams: aiResult.TotalWeightGrams,
		ConfidenceScore:  aiResult.ConfidenceScore,
		IsUncertain:      isUncertain,
		AIRawResponse:    json.RawMessage(rawJSON),
		Nutrition: domain.NutritionInfo{
			ID:                    uuid.New(),
			Calories:              aiResult.Nutrition.Calories,
			ProteinGrams:          aiResult.Nutrition.ProteinGrams,
			FatGrams:              aiResult.Nutrition.FatGrams,
			CarbsGrams:            aiResult.Nutrition.CarbsGrams,
			FiberGrams:            aiResult.Nutrition.FiberGrams,
			SugarGrams:            aiResult.Nutrition.SugarGrams,
			BreadUnitsXE:          xe,
			GlycemicLoad:          aiResult.Nutrition.GlycemicLoad,
			DigestionSpeed:        aiResult.Nutrition.DigestionSpeed,
			SecondWaveProbability: aiResult.Nutrition.SecondWaveProbability,
			TimelineSummary:       json.RawMessage("{}"),
		},
		Items: make([]domain.MealItem, 0, len(aiResult.Items)),
	}

	for _, item := range aiResult.Items {
		analysis.Items = append(analysis.Items, domain.MealItem{
			ID:           uuid.New(),
			Name:         item.Name,
			WeightGrams:  item.WeightGrams,
			CarbsGrams:   item.CarbsGrams,
			ProteinGrams: item.ProteinGrams,
			FatGrams:     item.FatGrams,
			Calories:     item.Calories,
			Confidence:   item.Confidence,
		})
	}

	// 4. Save to PostgreSQL transactionally
	if err := s.mealRepo.SaveAnalysis(ctx, analysis); err != nil {
		return nil, fmt.Errorf("meal_service.AnalyzeMealPhoto save error: %w", err)
	}

	// 5. Update Redis cache with latest meal analysis
	cacheKey := fmt.Sprintf("meal:analysis:%s", analysis.ID.String())
	if cacheErr := s.cache.Set(ctx, cacheKey, analysis, 24*time.Hour); cacheErr != nil {
		s.logger.Warn("Failed to cache meal analysis in Redis", zap.Error(cacheErr))
	}

	s.logger.Info("Meal photo successfully analyzed and saved",
		zap.String("meal_id", analysis.ID.String()),
		zap.String("user_id", userID.String()),
		zap.Float64("carbs", analysis.Nutrition.CarbsGrams),
		zap.Float64("xe", xe),
		zap.Bool("is_uncertain", isUncertain),
	)

	return analysis, nil
}

func (s *MealService) GetMealByID(ctx context.Context, userID, mealID uuid.UUID) (*domain.MealAnalysis, error) {
	cacheKey := fmt.Sprintf("meal:analysis:%s", mealID.String())

	var analysis domain.MealAnalysis
	found, err := s.cache.Get(ctx, cacheKey, &analysis)
	if err == nil && found && analysis.UserID == userID {
		return &analysis, nil
	}

	res, err := s.mealRepo.GetByID(ctx, mealID)
	if err != nil {
		return nil, err
	}
	if res.UserID != userID {
		return nil, domain.NewDomainError(domain.ErrCodeForbidden, "access denied to this meal log", nil)
	}

	_ = s.cache.Set(ctx, cacheKey, res, 24*time.Hour)
	return res, nil
}

func (s *MealService) GetUserMealHistory(ctx context.Context, filter domain.FilterMealOptions) ([]domain.MealAnalysis, int64, error) {
	return s.mealRepo.ListByUser(ctx, filter)
}
