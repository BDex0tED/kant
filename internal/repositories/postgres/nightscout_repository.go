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

type NightscoutRepository struct {
	pool *pgxpool.Pool
}

func NewNightscoutRepository(pool *pgxpool.Pool) *NightscoutRepository {
	return &NightscoutRepository{pool: pool}
}

func (r *NightscoutRepository) SaveAccount(ctx context.Context, account *domain.NightscoutAccount) error {
	query := `
		INSERT INTO nightscout_accounts (id, user_id, url, api_secret_encrypted, is_valid, last_synced_at, last_error_message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET url = EXCLUDED.url,
		    api_secret_encrypted = EXCLUDED.api_secret_encrypted,
		    is_valid = EXCLUDED.is_valid,
		    last_synced_at = EXCLUDED.last_synced_at,
		    last_error_message = EXCLUDED.last_error_message,
		    updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	if account.ID == uuid.Nil {
		account.ID = uuid.New()
	}

	err := r.pool.QueryRow(
		ctx, query,
		account.ID, account.UserID, account.URL, account.APISecretEncrypted,
		account.IsValid, account.LastSyncedAt, account.LastErrorMessage,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)

	if err != nil {
		return fmt.Errorf("nightscout_repository.SaveAccount: %w", err)
	}

	return nil
}

func (r *NightscoutRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.NightscoutAccount, error) {
	query := `
		SELECT id, user_id, url, api_secret_encrypted, is_valid, last_synced_at, last_error_message, created_at, updated_at
		FROM nightscout_accounts
		WHERE user_id = $1
	`
	var acc domain.NightscoutAccount
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&acc.ID, &acc.UserID, &acc.URL, &acc.APISecretEncrypted,
		&acc.IsValid, &acc.LastSyncedAt, &acc.LastErrorMessage,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNightscoutNotFound
		}
		return nil, fmt.Errorf("nightscout_repository.GetByUserID: %w", err)
	}
	return &acc, nil
}

func (r *NightscoutRepository) UpdateSyncStatus(ctx context.Context, id uuid.UUID, isValid bool, lastError *string) error {
	query := `
		UPDATE nightscout_accounts
		SET is_valid = $1, last_error_message = $2, last_synced_at = NOW(), updated_at = NOW()
		WHERE id = $3
	`
	ct, err := r.pool.Exec(ctx, query, isValid, lastError, id)
	if err != nil {
		return fmt.Errorf("nightscout_repository.UpdateSyncStatus: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNightscoutNotFound
	}
	return nil
}

func (r *NightscoutRepository) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM nightscout_accounts WHERE user_id = $1`
	_, err := r.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("nightscout_repository.DeleteAccount: %w", err)
	}
	return nil
}
