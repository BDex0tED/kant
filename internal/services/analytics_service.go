package services

import (
	"context"
	"fmt"
	"time"

	"github.com/bdex0ted/kant/internal/cache"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AnalyticsService struct {
	analyticsRepo domain.AnalyticsRepository
	cache         *cache.Client
	logger        *zap.Logger
}

func NewAnalyticsService(
	analyticsRepo domain.AnalyticsRepository,
	cacheClient *cache.Client,
	logger *zap.Logger,
) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
		cache:         cacheClient,
		logger:        logger,
	}
}

func (s *AnalyticsService) GetAnalytics(ctx context.Context, userID uuid.UUID, days int) (*domain.AnalyticsSummary, error) {
	if days <= 0 {
		days = 7
	}

	cacheKey := fmt.Sprintf("analytics:user:%s:days:%d", userID.String(), days)

	var cachedSummary domain.AnalyticsSummary
	found, err := s.cache.Get(ctx, cacheKey, &cachedSummary)
	if err == nil && found {
		return &cachedSummary, nil
	}

	to := time.Now()
	from := to.AddDate(0, 0, -days)

	summary, err := s.analyticsRepo.GetUserAnalytics(ctx, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("analytics_service.GetAnalytics: %w", err)
	}

	_ = s.cache.Set(ctx, cacheKey, summary, 15*time.Minute)

	return summary, nil
}
