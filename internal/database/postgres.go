package database

import (
	"context"
	"fmt"

	"github.com/bdex0ted/kant/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

const initialSchemaSQL = `
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    telegram_id BIGINT UNIQUE,
    email VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255),
    first_name VARCHAR(100) NOT NULL DEFAULT '',
    last_name VARCHAR(100) NOT NULL DEFAULT '',
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    target_low_mmol NUMERIC(4, 2) NOT NULL DEFAULT 3.9,
    target_high_mmol NUMERIC(4, 2) NOT NULL DEFAULT 10.0,
    carb_unit VARCHAR(10) NOT NULL DEFAULT 'XE' CHECK (carb_unit IN ('XE', 'grams')),
    grams_per_xe NUMERIC(4, 2) NOT NULL DEFAULT 10.0,
    language VARCHAR(10) NOT NULL DEFAULT 'en',
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS nightscout_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    url VARCHAR(512) NOT NULL,
    api_secret_encrypted BYTEA NOT NULL,
    is_valid BOOLEAN NOT NULL DEFAULT FALSE,
    last_synced_at TIMESTAMPTZ,
    last_error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS meal_analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    photo_url TEXT NOT NULL,
    dish_name VARCHAR(255) NOT NULL,
    total_weight_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    confidence_score NUMERIC(3, 2) NOT NULL,
    is_uncertain BOOLEAN NOT NULL DEFAULT FALSE,
    ai_raw_response JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS nutritions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    meal_analysis_id UUID NOT NULL UNIQUE REFERENCES meal_analyses(id) ON DELETE CASCADE,
    calories NUMERIC(8, 2) NOT NULL DEFAULT 0,
    protein_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    fat_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    carbs_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    fiber_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    sugar_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    bread_units_xe NUMERIC(6, 2) NOT NULL DEFAULT 0,
    glycemic_load NUMERIC(6, 2) NOT NULL DEFAULT 0,
    digestion_speed VARCHAR(20) NOT NULL CHECK (digestion_speed IN ('fast', 'medium', 'slow')),
    second_wave_probability NUMERIC(3, 2) NOT NULL DEFAULT 0,
    timeline_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS meal_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    meal_analysis_id UUID NOT NULL REFERENCES meal_analyses(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    weight_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    carbs_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    protein_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    fat_grams NUMERIC(8, 2) NOT NULL DEFAULT 0,
    calories NUMERIC(8, 2) NOT NULL DEFAULT 0,
    confidence NUMERIC(3, 2) NOT NULL DEFAULT 1.0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cached_results (
    key VARCHAR(255) PRIMARY KEY,
    value JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS background_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 3,
    last_error TEXT,
    run_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(100) NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    ip_address VARCHAR(45),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_telegram_id ON users(telegram_id);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_nightscout_user_id ON nightscout_accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_meal_analyses_user_id ON meal_analyses(user_id);
CREATE INDEX IF NOT EXISTS idx_meal_analyses_created_at ON meal_analyses(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_meal_items_meal_analysis_id ON meal_items(meal_analysis_id);
CREATE INDEX IF NOT EXISTS idx_cached_results_expires_at ON cached_results(expires_at);
CREATE INDEX IF NOT EXISTS idx_background_jobs_status_run_at ON background_jobs(status, run_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);
`

// Postgres wraps pgxpool connection management.
type Postgres struct {
	Pool   *pgxpool.Pool
	logger *zap.Logger
}

// NewPostgresPool initializes a PostgreSQL connection pool with configured settings, health check, and auto-migration.
func NewPostgresPool(ctx context.Context, cfg config.DatabaseConfig, logger *zap.Logger) (*Postgres, error) {
	dsn := cfg.DSN()
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PostgreSQL DSN: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize PostgreSQL connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL ping check failed: %w", err)
	}

	// Auto-migrate schema
	if _, err := pool.Exec(ctx, initialSchemaSQL); err != nil {
		logger.Warn("Database auto-migration warning", zap.Error(err))
	} else {
		logger.Info("Database schema verified and auto-migrated successfully")
	}

	logger.Info("PostgreSQL connection pool initialized successfully",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("db", cfg.Name),
		zap.Int32("max_conns", cfg.MaxConns),
	)

	return &Postgres{
		Pool:   pool,
		logger: logger,
	}, nil
}

// Close gracefully closes all active connections in the pool.
func (p *Postgres) Close() {
	if p.Pool != nil {
		p.logger.Info("Closing PostgreSQL connection pool")
		p.Pool.Close()
	}
}
