package services

import (
	"context"
	"fmt"
	"time"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/bdex0ted/kant/internal/pkg/crypto"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NightscoutService struct {
	nsRepo    domain.NightscoutRepository
	nsClient  domain.NightscoutClient
	encryptor *crypto.AESEncryptor
	logger    *zap.Logger
}

func NewNightscoutService(
	nsRepo domain.NightscoutRepository,
	nsClient domain.NightscoutClient,
	encryptor *crypto.AESEncryptor,
	logger *zap.Logger,
) *NightscoutService {
	return &NightscoutService{
		nsRepo:    nsRepo,
		nsClient:  nsClient,
		encryptor: encryptor,
		logger:    logger,
	}
}

func (s *NightscoutService) Connect(ctx context.Context, userID uuid.UUID, rawURL, apiSecret string) error {
	if rawURL == "" {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "nightscout URL cannot be empty", nil)
	}

	// 1. Validate connection to remote Nightscout instance
	if err := s.nsClient.ValidateConnection(ctx, rawURL, apiSecret); err != nil {
		return fmt.Errorf("nightscout_service.Connect validation error: %w", err)
	}

	// 2. Encrypt API Secret
	encryptedSecret, err := s.encryptor.Encrypt([]byte(apiSecret))
	if err != nil {
		return fmt.Errorf("failed to encrypt Nightscout API secret: %w", err)
	}

	now := time.Now()
	acc := &domain.NightscoutAccount{
		ID:                 uuid.New(),
		UserID:             userID,
		URL:                rawURL,
		APISecretEncrypted: encryptedSecret,
		IsValid:            true,
		LastSyncedAt:       &now,
		LastErrorMessage:   nil,
	}

	if err := s.nsRepo.SaveAccount(ctx, acc); err != nil {
		return fmt.Errorf("nightscout_service.Connect save error: %w", err)
	}

	s.logger.Info("Successfully connected user Nightscout account", zap.String("user_id", userID.String()), zap.String("url", rawURL))
	return nil
}

func (s *NightscoutService) GetAccount(ctx context.Context, userID uuid.UUID) (*domain.NightscoutAccount, error) {
	return s.nsRepo.GetByUserID(ctx, userID)
}

func (s *NightscoutService) GetDecryptedSecret(ctx context.Context, userID uuid.UUID) (string, error) {
	acc, err := s.nsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return "", err
	}

	decrypted, err := s.encryptor.Decrypt(acc.APISecretEncrypted)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt Nightscout API secret: %w", err)
	}

	return string(decrypted), nil
}

func (s *NightscoutService) FetchLatestReadings(ctx context.Context, userID uuid.UUID, count int) ([]domain.NightscoutEntry, error) {
	acc, err := s.nsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	secret, err := s.GetDecryptedSecret(ctx, userID)
	if err != nil {
		return nil, err
	}

	entries, err := s.nsClient.FetchEntries(ctx, acc.URL, secret, count)
	if err != nil {
		errMsg := err.Error()
		_ = s.nsRepo.UpdateSyncStatus(ctx, acc.ID, false, &errMsg)
		return nil, err
	}

	_ = s.nsRepo.UpdateSyncStatus(ctx, acc.ID, true, nil)
	return entries, nil
}

func (s *NightscoutService) PostCarbTreatment(ctx context.Context, userID uuid.UUID, carbs float64, notes string) error {
	if carbs <= 0 {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "carbs must be greater than zero", nil)
	}

	acc, err := s.nsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	secret, err := s.GetDecryptedSecret(ctx, userID)
	if err != nil {
		return err
	}

	now := time.Now()
	treatment := &domain.NightscoutTreatment{
		EventType:   "Carb Intake",
		Carbs:       &carbs,
		Notes:       notes,
		EnteredBy:   "Kant AI Assistant",
		CreatedDate: now.Format(time.RFC3339),
		Mills:       now.UnixMilli(),
	}

	if err := s.nsClient.CreateTreatment(ctx, acc.URL, secret, treatment); err != nil {
		s.logger.Error("Failed to post treatment to Nightscout", zap.String("user_id", userID.String()), zap.Error(err))
		return err
	}

	s.logger.Info("Successfully posted carb treatment to Nightscout",
		zap.String("user_id", userID.String()),
		zap.Float64("carbs", carbs),
	)

	return nil
}

func (s *NightscoutService) SyncProfile(ctx context.Context, userID uuid.UUID) (*domain.NightscoutProfile, error) {
	acc, err := s.nsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	secret, err := s.GetDecryptedSecret(ctx, userID)
	if err != nil {
		return nil, err
	}

	profile, err := s.nsClient.FetchProfile(ctx, acc.URL, secret)
	if err != nil {
		return nil, err
	}

	return profile, nil
}
