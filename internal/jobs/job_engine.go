package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type JobHandler func(ctx context.Context, payload json.RawMessage) error

// Engine manages execution and polling of background jobs stored in PostgreSQL.
type Engine struct {
	pool     *pgxpool.Pool
	handlers map[string]JobHandler
	logger   *zap.Logger
}

func NewJobEngine(pool *pgxpool.Pool, logger *zap.Logger) *Engine {
	return &Engine{
		pool:     pool,
		handlers: make(map[string]JobHandler),
		logger:   logger,
	}
}

// RegisterHandler registers a processor function for a specific job type.
func (e *Engine) RegisterHandler(jobType string, handler JobHandler) {
	e.handlers[jobType] = handler
}

// Enqueue adds a background job into PostgreSQL.
func (e *Engine) Enqueue(ctx context.Context, jobType string, payload interface{}, runAt time.Time) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal job payload: %w", err)
	}

	query := `
		INSERT INTO background_jobs (id, job_type, payload, status, attempts, max_attempts, run_at, created_at, updated_at)
		VALUES ($1, $2, $3, 'pending', 0, 3, $4, NOW(), NOW())
	`
	id := uuid.New()
	if runAt.IsZero() {
		runAt = time.Now()
	}

	_, err = e.pool.Exec(ctx, query, id, jobType, data, runAt)
	if err != nil {
		return fmt.Errorf("failed to enqueue background job: %w", err)
	}

	return nil
}

// ProcessNextJob polls and executes the next pending job atomically using FOR UPDATE SKIP LOCKED.
func (e *Engine) ProcessNextJob(ctx context.Context) (bool, error) {
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("job_engine.ProcessNextJob begin error: %w", err)
	}
	defer tx.Rollback(ctx)

	// Atomic lock via FOR UPDATE SKIP LOCKED
	selectQuery := `
		SELECT id, job_type, payload, attempts, max_attempts
		FROM background_jobs
		WHERE status = 'pending' AND run_at <= NOW()
		ORDER BY run_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`
	var (
		jobID       uuid.UUID
		jobType     string
		payload     json.RawMessage
		attempts    int
		maxAttempts int
	)

	err = tx.QueryRow(ctx, selectQuery).Scan(&jobID, &jobType, &payload, &attempts, &maxAttempts)
	if err != nil {
		return false, nil // No pending jobs found
	}

	// Mark as processing
	updateProcessing := `UPDATE background_jobs SET status = 'processing', attempts = attempts + 1, updated_at = NOW() WHERE id = $1`
	if _, err := tx.Exec(ctx, updateProcessing, jobID); err != nil {
		return false, fmt.Errorf("failed to mark job processing: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("failed to commit job processing state: %w", err)
	}

	handler, exists := e.handlers[jobType]
	if !exists {
		errMsg := fmt.Sprintf("unregistered job handler: %s", jobType)
		e.markFailed(ctx, jobID, errMsg, attempts+1, maxAttempts)
		return true, fmt.Errorf("%s", errMsg)
	}

	e.logger.Info("Executing background job", zap.String("job_id", jobID.String()), zap.String("type", jobType))

	// Execute Job Handler
	if err := handler(ctx, payload); err != nil {
		e.logger.Error("Job execution failed", zap.String("job_id", jobID.String()), zap.Error(err))
		e.markFailed(ctx, jobID, err.Error(), attempts+1, maxAttempts)
		return true, err
	}

	// Mark Completed
	markCompleted := `UPDATE background_jobs SET status = 'completed', updated_at = NOW() WHERE id = $1`
	_, _ = e.pool.Exec(ctx, markCompleted, jobID)
	e.logger.Info("Background job completed successfully", zap.String("job_id", jobID.String()))

	return true, nil
}

func (e *Engine) markFailed(ctx context.Context, jobID uuid.UUID, errMsg string, attempts, maxAttempts int) {
	var (
		nextStatus = "pending"
		nextRunAt  = time.Now().Add(time.Duration(attempts*attempts) * time.Minute) // Exponential backoff
	)

	if attempts >= maxAttempts {
		nextStatus = "failed"
	}

	query := `UPDATE background_jobs SET status = $1, last_error = $2, run_at = $3, updated_at = NOW() WHERE id = $4`
	_, _ = e.pool.Exec(ctx, query, nextStatus, errMsg, nextRunAt, jobID)
}

// StartWorkerLoop runs a polling worker loop until context is canceled.
func (e *Engine) StartWorkerLoop(ctx context.Context, pollInterval time.Duration) {
	e.logger.Info("Starting background worker polling loop", zap.Duration("interval", pollInterval))
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
			case <-ctx.Done():
				e.logger.Info("Stopping background job worker loop")
				return
			case <-ticker.C:
				for {
					processed, err := e.ProcessNextJob(ctx)
					if err != nil || !processed {
						break
					}
				}
		}
	}
}
