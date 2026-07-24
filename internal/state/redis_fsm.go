package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// StateType defines the current state of the user in the conversation flow.
type StateType string

const (
	StateIdle                       StateType = "IDLE"
	StateWaitingForCarbConfirmation StateType = "WAITING_FOR_CARB_CONFIRMATION"
	StateWaitingForManualBG         StateType = "WAITING_FOR_MANUAL_BG"
	StateWaitingForDoseApproval     StateType = "WAITING_FOR_DOSE_APPROVAL"
)

var (
	ErrStateNotFound = errors.New("state not found")
)

// UserState represents the conversation state and optional payload.
type UserState struct {
	State StateType `json:"state"`
	// Contextual payload that might be passed between states
	// For instance, parsed carbs from Gemini, pending calculated dose, etc.
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// FSM Manager interface to allow dependency injection.
type Manager interface {
	GetState(ctx context.Context, telegramID int64) (*UserState, error)
	SetState(ctx context.Context, telegramID int64, state *UserState) error
	ClearState(ctx context.Context, telegramID int64) error
}

type RedisFSM struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisFSM creates a new Redis-backed Finite State Machine manager.
func NewRedisFSM(client *redis.Client, defaultTTL time.Duration) *RedisFSM {
	return &RedisFSM{
		client: client,
		ttl:    defaultTTL,
	}
}

func stateKey(telegramID int64) string {
	return fmt.Sprintf("fsm:telegram_user:%d", telegramID)
}

// GetState retrieves the user's current conversation state.
func (f *RedisFSM) GetState(ctx context.Context, telegramID int64) (*UserState, error) {
	val, err := f.client.Get(ctx, stateKey(telegramID)).Result()
	if errors.Is(err, redis.Nil) {
		// If no state exists, default to Idle
		return &UserState{State: StateIdle, Payload: make(map[string]interface{})}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get state from redis: %w", err)
	}

	var state UserState
	if err := json.Unmarshal([]byte(val), &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal state: %w", err)
	}

	return &state, nil
}

// SetState updates the user's state and refreshes the TTL.
func (f *RedisFSM) SetState(ctx context.Context, telegramID int64, state *UserState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := f.client.Set(ctx, stateKey(telegramID), data, f.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set state in redis: %w", err)
	}

	return nil
}

// ClearState removes the user's state entirely, functionally resetting to Idle.
func (f *RedisFSM) ClearState(ctx context.Context, telegramID int64) error {
	if err := f.client.Del(ctx, stateKey(telegramID)).Err(); err != nil {
		return fmt.Errorf("failed to delete state from redis: %w", err)
	}
	return nil
}
