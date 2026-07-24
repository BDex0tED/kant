package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

func (r *AnalyticsRepository) GetUserAnalytics(ctx context.Context, userID uuid.UUID, from, to time.Time) (*domain.AnalyticsSummary, error) {
	summary := &domain.AnalyticsSummary{
		UserID:          userID,
		PeriodFrom:      from,
		PeriodTo:        to,
		DailySummaries:  []domain.DailyCarbsSummary{},
		MealDistribution: []domain.MealDistribution{},
		TopFoods:        []domain.TopFoodItem{},
	}

	// 1. Total meals and total carbs
	totalsQuery := `
		SELECT COUNT(m.id), COALESCE(SUM(n.carbs_grams), 0), COALESCE(AVG(n.carbs_grams), 0), COALESCE(AVG(n.bread_units_xe), 0)
		FROM meal_analyses m
		JOIN nutritions n ON n.meal_analysis_id = m.id
		WHERE m.user_id = $1 AND m.created_at >= $2 AND m.created_at <= $3
	`
	err := r.pool.QueryRow(ctx, totalsQuery, userID, from, to).Scan(
		&summary.TotalMeals, &summary.TotalCarbsGrams, &summary.AverageDailyCarbs, &summary.AverageBreadUnitsXE,
	)
	if err != nil {
		return nil, fmt.Errorf("analytics_repository.GetUserAnalytics totals error: %w", err)
	}

	// 2. Daily carb summaries
	dailyQuery := `
		SELECT TO_CHAR(m.created_at, 'YYYY-MM-DD') as day, COALESCE(SUM(n.carbs_grams), 0), COALESCE(SUM(n.bread_units_xe), 0), COUNT(m.id)
		FROM meal_analyses m
		JOIN nutritions n ON n.meal_analysis_id = m.id
		WHERE m.user_id = $1 AND m.created_at >= $2 AND m.created_at <= $3
		GROUP BY day
		ORDER BY day ASC
	`
	rows, err := r.pool.Query(ctx, dailyQuery, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("analytics_repository.GetUserAnalytics daily error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ds domain.DailyCarbsSummary
		if err := rows.Scan(&ds.Date, &ds.TotalCarbs, &ds.TotalXE, &ds.MealCount); err != nil {
			return nil, fmt.Errorf("analytics_repository.GetUserAnalytics daily scan error: %w", err)
		}
		summary.DailySummaries = append(summary.DailySummaries, ds)
	}

	// 3. Top food items
	topFoodsQuery := `
		SELECT i.name, COUNT(i.id) as occurrences, COALESCE(AVG(i.carbs_grams), 0), COALESCE(SUM(i.weight_grams), 0)
		FROM meal_items i
		JOIN meal_analyses m ON m.id = i.meal_analysis_id
		WHERE m.user_id = $1 AND m.created_at >= $2 AND m.created_at <= $3
		GROUP BY i.name
		ORDER BY occurrences DESC
		LIMIT 10
	`
	tfRows, err := r.pool.Query(ctx, topFoodsQuery, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("analytics_repository.GetUserAnalytics top foods error: %w", err)
	}
	defer tfRows.Close()

	for tfRows.Next() {
		var tf domain.TopFoodItem
		if err := tfRows.Scan(&tf.Name, &tf.Occurrence, &tf.AvgCarbs, &tf.TotalWeight); err != nil {
			return nil, fmt.Errorf("analytics_repository.GetUserAnalytics top foods scan error: %w", err)
		}
		summary.TopFoods = append(summary.TopFoods, tf)
	}

	return summary, nil
}
