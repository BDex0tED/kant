package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MealRepository struct {
	pool *pgxpool.Pool
}

func NewMealRepository(pool *pgxpool.Pool) *MealRepository {
	return &MealRepository{pool: pool}
}

func (r *MealRepository) SaveAnalysis(ctx context.Context, analysis *domain.MealAnalysis) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("meal_repository.SaveAnalysis: begin tx error: %w", err)
	}
	defer tx.Rollback(ctx)

	if analysis.ID == uuid.Nil {
		analysis.ID = uuid.New()
	}

	mealQuery := `
		INSERT INTO meal_analyses (id, user_id, photo_url, dish_name, total_weight_grams, confidence_score, is_uncertain, ai_raw_response, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING created_at
	`
	err = tx.QueryRow(
		ctx, mealQuery,
		analysis.ID, analysis.UserID, analysis.PhotoURL, analysis.DishName,
		analysis.TotalWeightGrams, analysis.ConfidenceScore, analysis.IsUncertain, analysis.AIRawResponse,
	).Scan(&analysis.CreatedAt)

	if err != nil {
		return fmt.Errorf("meal_repository.SaveAnalysis: insert meal error: %w", err)
	}

	// Insert Nutrition
	analysis.Nutrition.MealAnalysisID = analysis.ID
	if analysis.Nutrition.ID == uuid.Nil {
		analysis.Nutrition.ID = uuid.New()
	}
	nutrQuery := `
		INSERT INTO nutritions (id, meal_analysis_id, calories, protein_grams, fat_grams, carbs_grams, fiber_grams, sugar_grams, bread_units_xe, glycemic_load, digestion_speed, second_wave_probability, timeline_summary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW())
		RETURNING created_at
	`
	err = tx.QueryRow(
		ctx, nutrQuery,
		analysis.Nutrition.ID, analysis.Nutrition.MealAnalysisID,
		analysis.Nutrition.Calories, analysis.Nutrition.ProteinGrams, analysis.Nutrition.FatGrams,
		analysis.Nutrition.CarbsGrams, analysis.Nutrition.FiberGrams, analysis.Nutrition.SugarGrams,
		analysis.Nutrition.BreadUnitsXE, analysis.Nutrition.GlycemicLoad, analysis.Nutrition.DigestionSpeed,
		analysis.Nutrition.SecondWaveProbability, analysis.Nutrition.TimelineSummary,
	).Scan(&analysis.Nutrition.CreatedAt)

	if err != nil {
		return fmt.Errorf("meal_repository.SaveAnalysis: insert nutrition error: %w", err)
	}

	// Insert Meal Items
	itemQuery := `
		INSERT INTO meal_items (id, meal_analysis_id, name, weight_grams, carbs_grams, protein_grams, fat_grams, calories, confidence, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
	`
	for i := range analysis.Items {
		item := &analysis.Items[i]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.MealAnalysisID = analysis.ID

		_, err := tx.Exec(
			ctx, itemQuery,
			item.ID, item.MealAnalysisID, item.Name, item.WeightGrams,
			item.CarbsGrams, item.ProteinGrams, item.FatGrams, item.Calories, item.Confidence,
		)
		if err != nil {
			return fmt.Errorf("meal_repository.SaveAnalysis: insert item error: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("meal_repository.SaveAnalysis: commit error: %w", err)
	}

	return nil
}

func (r *MealRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MealAnalysis, error) {
	query := `
		SELECT m.id, m.user_id, m.photo_url, m.dish_name, m.total_weight_grams, m.confidence_score, m.is_uncertain, m.ai_raw_response, m.created_at,
		       n.id, n.meal_analysis_id, n.calories, n.protein_grams, n.fat_grams, n.carbs_grams, n.fiber_grams, n.sugar_grams, n.bread_units_xe, n.glycemic_load, n.digestion_speed, n.second_wave_probability, n.timeline_summary, n.created_at
		FROM meal_analyses m
		JOIN nutritions n ON n.meal_analysis_id = m.id
		WHERE m.id = $1
	`
	var m domain.MealAnalysis
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.UserID, &m.PhotoURL, &m.DishName, &m.TotalWeightGrams, &m.ConfidenceScore, &m.IsUncertain, &m.AIRawResponse, &m.CreatedAt,
		&m.Nutrition.ID, &m.Nutrition.MealAnalysisID, &m.Nutrition.Calories, &m.Nutrition.ProteinGrams, &m.Nutrition.FatGrams,
		&m.Nutrition.CarbsGrams, &m.Nutrition.FiberGrams, &m.Nutrition.SugarGrams, &m.Nutrition.BreadUnitsXE,
		&m.Nutrition.GlycemicLoad, &m.Nutrition.DigestionSpeed, &m.Nutrition.SecondWaveProbability, &m.Nutrition.TimelineSummary, &m.Nutrition.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewDomainError(domain.ErrCodeNotFound, "meal analysis not found", err)
		}
		return nil, fmt.Errorf("meal_repository.GetByID: %w", err)
	}

	// Fetch items
	itemsQuery := `
		SELECT id, meal_analysis_id, name, weight_grams, carbs_grams, protein_grams, fat_grams, calories, confidence, created_at
		FROM meal_items
		WHERE meal_analysis_id = $1
	`
	rows, err := r.pool.Query(ctx, itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("meal_repository.GetByID: fetch items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.MealItem
		if err := rows.Scan(
			&item.ID, &item.MealAnalysisID, &item.Name, &item.WeightGrams,
			&item.CarbsGrams, &item.ProteinGrams, &item.FatGrams, &item.Calories, &item.Confidence, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("meal_repository.GetByID: scan item error: %w", err)
		}
		m.Items = append(m.Items, item)
	}

	return &m, nil
}

func (r *MealRepository) ListByUser(ctx context.Context, filter domain.FilterMealOptions) ([]domain.MealAnalysis, int64, error) {
	countQuery := `SELECT COUNT(*) FROM meal_analyses WHERE user_id = $1`
	var total int64
	err := r.pool.QueryRow(ctx, countQuery, filter.UserID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("meal_repository.ListByUser: count error: %w", err)
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	listQuery := `
		SELECT m.id, m.user_id, m.photo_url, m.dish_name, m.total_weight_grams, m.confidence_score, m.is_uncertain, m.ai_raw_response, m.created_at,
		       n.id, n.meal_analysis_id, n.calories, n.protein_grams, n.fat_grams, n.carbs_grams, n.fiber_grams, n.sugar_grams, n.bread_units_xe, n.glycemic_load, n.digestion_speed, n.second_wave_probability, n.timeline_summary, n.created_at
		FROM meal_analyses m
		JOIN nutritions n ON n.meal_analysis_id = m.id
		WHERE m.user_id = $1
		ORDER BY m.created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, listQuery, filter.UserID, limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("meal_repository.ListByUser: query error: %w", err)
	}
	defer rows.Close()

	var result []domain.MealAnalysis
	for rows.Next() {
		var m domain.MealAnalysis
		if err := rows.Scan(
			&m.ID, &m.UserID, &m.PhotoURL, &m.DishName, &m.TotalWeightGrams, &m.ConfidenceScore, &m.IsUncertain, &m.AIRawResponse, &m.CreatedAt,
			&m.Nutrition.ID, &m.Nutrition.MealAnalysisID, &m.Nutrition.Calories, &m.Nutrition.ProteinGrams, &m.Nutrition.FatGrams,
			&m.Nutrition.CarbsGrams, &m.Nutrition.FiberGrams, &m.Nutrition.SugarGrams, &m.Nutrition.BreadUnitsXE,
			&m.Nutrition.GlycemicLoad, &m.Nutrition.DigestionSpeed, &m.Nutrition.SecondWaveProbability, &m.Nutrition.TimelineSummary, &m.Nutrition.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("meal_repository.ListByUser: scan error: %w", err)
		}
		result = append(result, m)
	}

	return result, total, nil
}

func (r *MealRepository) DeleteByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	query := `DELETE FROM meal_analyses WHERE id = $1 AND user_id = $2`
	ct, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("meal_repository.DeleteByID: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.NewDomainError(domain.ErrCodeNotFound, "meal analysis not found", nil)
	}
	return nil
}
