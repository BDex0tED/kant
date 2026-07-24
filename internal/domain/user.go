package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// User represents a diabetic patient registered in the system.
type User struct {
	ID           uuid.UUID `json:"id"`
	TelegramID   *int64    `json:"telegram_id,omitempty"`
	Email        *string   `json:"email,omitempty"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UserSettings defines target glucose ranges and carb conversion preferences.
type UserSettings struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	TargetLowMmol  float64   `json:"target_low_mmol"`
	TargetHighMmol float64   `json:"target_high_mmol"`
	CarbUnit       string    `json:"carb_unit"` // "XE" or "grams"
	GramsPerXE     float64   `json:"grams_per_xe"`
	Language       string    `json:"language"`
	Timezone       string    `json:"timezone"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// UserRepository defines persistent storage operations for users and user settings.
type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByTelegramID(ctx context.Context, telegramID int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error

	GetSettingsByUserID(ctx context.Context, userID uuid.UUID) (*UserSettings, error)
	SaveSettings(ctx context.Context, settings *UserSettings) error
}

// UserService defines business logic for managing users.
type UserService interface {
	RegisterTelegramUser(ctx context.Context, telegramID int64, firstName, lastName string) (*User, error)
	RegisterEmailUser(ctx context.Context, email, password, firstName, lastName string) (*User, error)
	AuthenticateEmail(ctx context.Context, email, password string) (*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetUserByTelegramID(ctx context.Context, telegramID int64) (*User, error)
	GetSettings(ctx context.Context, userID uuid.UUID) (*UserSettings, error)
	UpdateSettings(ctx context.Context, settings *UserSettings) error
}
