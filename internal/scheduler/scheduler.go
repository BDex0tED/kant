package scheduler

import (
	"context"
	"time"

	"github.com/bdex0ted/kant/internal/jobs"
	"go.uber.org/zap"
)

type Scheduler struct {
	jobEngine *jobs.Engine
	logger    *zap.Logger
}

func NewScheduler(jobEngine *jobs.Engine, logger *zap.Logger) *Scheduler {
	return &Scheduler{
		jobEngine: jobEngine,
		logger:    logger,
	}
}

// StartRecurringTasks spawns periodic tickers that enqueue background jobs.
func (s *Scheduler) StartRecurringTasks(ctx context.Context) {
	s.logger.Info("Starting background scheduler for recurring tasks")

	// Schedule Cache Cleanup daily
	go s.runPeriodic(ctx, 24*time.Hour, "cache_cleanup", map[string]string{"action": "clean_expired"})

	// Schedule Nightscout Profile Sync every 6 hours
	go s.runPeriodic(ctx, 6*time.Hour, "nightscout_sync", map[string]string{"action": "sync_all_profiles"})
}

func (s *Scheduler) runPeriodic(ctx context.Context, interval time.Duration, jobType string, payload interface{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.logger.Info("Enqueueing recurring background job", zap.String("job_type", jobType))
			if err := s.jobEngine.Enqueue(ctx, jobType, payload, time.Now()); err != nil {
				s.logger.Error("Failed to enqueue recurring job", zap.String("job_type", jobType), zap.Error(err))
			}
		}
	}
}
