package ai_test

import (
	"context"
	"testing"

	"github.com/bdex0ted/kant/internal/ai"
	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"go.uber.org/zap"
)

func TestGeminiClient_EmptyKey(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	cfg := config.AIConfig{
		GeminiAPIKey: "",
	}

	_, err := ai.NewGeminiClient(context.Background(), cfg, logger)
	if err == nil {
		t.Errorf("expected error when GeminiAPIKey is empty, got nil")
	}
}

func TestGeminiClient_EmptyImageBytes(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	cfg := config.AIConfig{
		GeminiAPIKey: "dummy_key_for_unit_test",
	}

	client, err := ai.NewGeminiClient(context.Background(), cfg, logger)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	_, _, err = client.AnalyzeMealImage(context.Background(), nil, "image/jpeg")
	if err == nil {
		t.Fatalf("expected error for empty image bytes, got nil")
	}

	if !domain.IsDomainCode(err, domain.ErrCodeInvalidInput) {
		t.Errorf("expected ErrCodeInvalidInput, got %v", err)
	}
}
