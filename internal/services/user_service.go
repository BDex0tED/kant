package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo domain.UserRepository
	logger   *zap.Logger
}

func NewUserService(userRepo domain.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (s *UserService) RegisterTelegramUser(ctx context.Context, telegramID int64, firstName, lastName string) (*domain.User, error) {
	if telegramID <= 0 {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid telegram_id", nil)
	}

	// Check if existing user
	existing, err := s.userRepo.GetByTelegramID(ctx, telegramID)
	if err == nil && existing != nil {
		return existing, nil
	}

	newUser := &domain.User{
		ID:         uuid.New(),
		TelegramID: &telegramID,
		FirstName:  firstName,
		LastName:   lastName,
		Role:       "user",
		IsActive:   true,
	}

	if err := s.userRepo.CreateUser(ctx, newUser); err != nil {
		return nil, fmt.Errorf("user_service.RegisterTelegramUser: %w", err)
	}

	// Create default user settings
	defaultSettings := &domain.UserSettings{
		ID:             uuid.New(),
		UserID:         newUser.ID,
		TargetLowMmol:  3.9,
		TargetHighMmol: 10.0,
		CarbUnit:       "XE",
		GramsPerXE:     10.0,
		Language:       "en",
		Timezone:       "UTC",
	}

	if err := s.userRepo.SaveSettings(ctx, defaultSettings); err != nil {
		s.logger.Warn("Failed to create default settings for telegram user", zap.String("user_id", newUser.ID.String()), zap.Error(err))
	}

	return newUser, nil
}

func (s *UserService) RegisterEmailUser(ctx context.Context, email, password, firstName, lastName string) (*domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid email address", nil)
	}
	if len(password) < 8 {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "password must be at least 8 characters long", nil)
	}

	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	newUser := &domain.User{
		ID:           uuid.New(),
		Email:        &email,
		PasswordHash: string(hash),
		FirstName:    firstName,
		LastName:     lastName,
		Role:         "user",
		IsActive:     true,
	}

	if err := s.userRepo.CreateUser(ctx, newUser); err != nil {
		return nil, fmt.Errorf("user_service.RegisterEmailUser: %w", err)
	}

	// Create default settings
	defaultSettings := &domain.UserSettings{
		ID:             uuid.New(),
		UserID:         newUser.ID,
		TargetLowMmol:  3.9,
		TargetHighMmol: 10.0,
		CarbUnit:       "XE",
		GramsPerXE:     10.0,
		Language:       "en",
		Timezone:       "UTC",
	}
	_ = s.userRepo.SaveSettings(ctx, defaultSettings)

	return newUser, nil
}

func (s *UserService) AuthenticateEmail(ctx context.Context, email, password string) (*domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	if !u.IsActive {
		return nil, domain.NewDomainError(domain.ErrCodeForbidden, "user account is deactivated", nil)
	}

	return u, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *UserService) GetUserByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	return s.userRepo.GetByTelegramID(ctx, telegramID)
}

func (s *UserService) GetSettings(ctx context.Context, userID uuid.UUID) (*domain.UserSettings, error) {
	settings, err := s.userRepo.GetSettingsByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) || domain.IsDomainCode(err, domain.ErrCodeNotFound) {
			// Return default settings if none saved yet
			return &domain.UserSettings{
				ID:             uuid.New(),
				UserID:         userID,
				TargetLowMmol:  3.9,
				TargetHighMmol: 10.0,
				CarbUnit:       "XE",
				GramsPerXE:     10.0,
				Language:       "en",
				Timezone:       "UTC",
			}, nil
		}
		return nil, err
	}
	return settings, nil
}

func (s *UserService) UpdateSettings(ctx context.Context, settings *domain.UserSettings) error {
	if settings.UserID == uuid.Nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "missing user_id in settings", nil)
	}
	if settings.GramsPerXE <= 0 {
		settings.GramsPerXE = 10.0
	}
	if settings.CarbUnit != "XE" && settings.CarbUnit != "grams" {
		settings.CarbUnit = "XE"
	}
	return s.userRepo.SaveSettings(ctx, settings)
}
