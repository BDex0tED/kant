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

type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository returns a new instance of PostgreSQL UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, telegram_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	err := r.pool.QueryRow(
		ctx, query,
		user.ID, user.TelegramID, user.Email, user.PasswordHash,
		user.FirstName, user.LastName, user.Role, user.IsActive,
	).Scan(&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("user_repository.CreateUser: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, telegram_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.TelegramID, &u.Email, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.IsActive,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("user_repository.GetByID: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	query := `
		SELECT id, telegram_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE telegram_id = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, telegramID).Scan(
		&u.ID, &u.TelegramID, &u.Email, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.IsActive,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("user_repository.GetByTelegramID: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, telegram_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.TelegramID, &u.Email, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.IsActive,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("user_repository.GetByEmail: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users
		SET first_name = $1, last_name = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
	`
	ct, err := r.pool.Exec(ctx, query, user.FirstName, user.LastName, user.IsActive, user.ID)
	if err != nil {
		return fmt.Errorf("user_repository.UpdateUser: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) GetSettingsByUserID(ctx context.Context, userID uuid.UUID) (*domain.UserSettings, error) {
	query := `
		SELECT id, user_id, target_low_mmol, target_high_mmol, carb_unit, grams_per_xe, language, timezone, created_at, updated_at
		FROM user_settings
		WHERE user_id = $1
	`
	var s domain.UserSettings
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&s.ID, &s.UserID, &s.TargetLowMmol, &s.TargetHighMmol,
		&s.CarbUnit, &s.GramsPerXE, &s.Language, &s.Timezone,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewDomainError(domain.ErrCodeNotFound, "user settings not found", err)
		}
		return nil, fmt.Errorf("user_repository.GetSettingsByUserID: %w", err)
	}
	return &s, nil
}

func (r *UserRepository) SaveSettings(ctx context.Context, settings *domain.UserSettings) error {
	query := `
		INSERT INTO user_settings (id, user_id, target_low_mmol, target_high_mmol, carb_unit, grams_per_xe, language, timezone, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET target_low_mmol = EXCLUDED.target_low_mmol,
		    target_high_mmol = EXCLUDED.target_high_mmol,
		    carb_unit = EXCLUDED.carb_unit,
		    grams_per_xe = EXCLUDED.grams_per_xe,
		    language = EXCLUDED.language,
		    timezone = EXCLUDED.timezone,
		    updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	if settings.ID == uuid.Nil {
		settings.ID = uuid.New()
	}

	err := r.pool.QueryRow(
		ctx, query,
		settings.ID, settings.UserID, settings.TargetLowMmol, settings.TargetHighMmol,
		settings.CarbUnit, settings.GramsPerXE, settings.Language, settings.Timezone,
	).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)

	if err != nil {
		return fmt.Errorf("user_repository.SaveSettings: %w", err)
	}

	return nil
}
