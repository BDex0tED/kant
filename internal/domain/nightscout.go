package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// NightscoutAccount contains encrypted connection credentials for a user's Nightscout instance.
type NightscoutAccount struct {
	ID                  uuid.UUID  `json:"id"`
	UserID              uuid.UUID  `json:"user_id"`
	URL                 string     `json:"url"`
	APISecretEncrypted  []byte     `json:"-"`
	IsValid             bool       `json:"is_valid"`
	LastSyncedAt        *time.Time `json:"last_synced_at,omitempty"`
	LastErrorMessage    *string    `json:"last_error_message,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// NightscoutEntry represents a Continuous Glucose Monitor (CGM) reading.
type NightscoutEntry struct {
	ID        string    `json:"_id"`
	SGV       int       `json:"sgv"`
	MBG       int       `json:"mbg,omitempty"`
	Direction string    `json:"direction,omitempty"`
	Trend     int       `json:"trend,omitempty"`
	Date      int64     `json:"date"`
	DateString string   `json:"dateString"`
	Type      string    `json:"type"`
	Device    string    `json:"device,omitempty"`
}

// NightscoutTreatment represents a logged treatment (carbs, bolus, temp basal, etc.).
type NightscoutTreatment struct {
	ID           string    `json:"_id,omitempty"`
	EventType    string    `json:"eventType"`
	Carbs        *float64  `json:"carbs,omitempty"`
	Insulin      *float64  `json:"insulin,omitempty"`
	Notes        string    `json:"notes,omitempty"`
	EnteredBy    string    `json:"enteredBy,omitempty"`
	CreatedDate  string    `json:"created_at,omitempty"`
	Mills        int64     `json:"mills,omitempty"`
	Duration     float64   `json:"duration,omitempty"`
	Absolute     *float64  `json:"absolute,omitempty"`
	Rate         *float64  `json:"rate,omitempty"`
}

// NightscoutProfile represents the user's Nightscout basal/ICR/ISF profile data.
type NightscoutProfile struct {
	ID          string                 `json:"_id"`
	DefaultProfile string              `json:"defaultProfile"`
	Store       map[string]interface{} `json:"store"`
	StartDate   string                 `json:"startDate"`
	Mills       int64                  `json:"mills"`
}

// NightscoutRepository handles persistence of Nightscout credentials.
type NightscoutRepository interface {
	SaveAccount(ctx context.Context, account *NightscoutAccount) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*NightscoutAccount, error)
	UpdateSyncStatus(ctx context.Context, id uuid.UUID, isValid bool, lastError *string) error
	DeleteAccount(ctx context.Context, userID uuid.UUID) error
}

// NightscoutClient defines HTTP communications with a remote Nightscout server.
type NightscoutClient interface {
	ValidateConnection(ctx context.Context, baseURL, apiSecret string) error
	FetchEntries(ctx context.Context, baseURL, apiSecret string, count int) ([]NightscoutEntry, error)
	FetchTreatments(ctx context.Context, baseURL, apiSecret string, count int) ([]NightscoutTreatment, error)
	FetchProfile(ctx context.Context, baseURL, apiSecret string) (*NightscoutProfile, error)
	CreateTreatment(ctx context.Context, baseURL, apiSecret string, treatment *NightscoutTreatment) error
}

// NightscoutService coordinates business logic for Nightscout integration.
type NightscoutService interface {
	Connect(ctx context.Context, userID uuid.UUID, rawURL, apiSecret string) error
	GetAccount(ctx context.Context, userID uuid.UUID) (*NightscoutAccount, error)
	GetDecryptedSecret(ctx context.Context, userID uuid.UUID) (string, error)
	FetchLatestReadings(ctx context.Context, userID uuid.UUID, count int) ([]NightscoutEntry, error)
	PostCarbTreatment(ctx context.Context, userID uuid.UUID, carbs float64, notes string) error
	SyncProfile(ctx context.Context, userID uuid.UUID) (*NightscoutProfile, error)
}
