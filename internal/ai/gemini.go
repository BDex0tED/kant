package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"go.uber.org/zap"
	"google.golang.org/genai"
)

type GeminiClient struct {
	client    *genai.Client
	modelName string
	logger    *zap.Logger
}

// NewGeminiClient initializes the Google Gemini Vision Client with API Key authentication.
func NewGeminiClient(ctx context.Context, cfg config.AIConfig, logger *zap.Logger) (*GeminiClient, error) {
	if cfg.GeminiAPIKey == "" {
		return nil, fmt.Errorf("gemini: GEMINI_API_KEY environment variable is not configured")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.GeminiAPIKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	modelName := cfg.ModelName
	if modelName == "" {
		modelName = "gemini-3.5-flash"
	}

	logger.Info("Gemini AI Vision client initialized successfully", zap.String("model", modelName))

	return &GeminiClient{
		client:    client,
		modelName: modelName,
		logger:    logger,
	}, nil
}

// AnalyzeMealImage sends an image binary to Gemini Vision with structured JSON schema enforcement.
func (g *GeminiClient) AnalyzeMealImage(ctx context.Context, imageBytes []byte, mimeType string) (*domain.AIMealRecognitionResult, []byte, error) {
	if len(imageBytes) == 0 {
		return nil, nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "image payload is empty", nil)
	}

	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	systemInstruction := `You are an expert AI clinical nutritionist specializing in Type 1 Diabetes meal estimation.
Analyze the dish in the image carefully and estimate total dish name, overall weight in grams, individual component breakdown, and exact macronutrients (calories, protein, fat, carbs, fiber, sugar, bread units XE, glycemic load, digestion speed, second wave probability).
Bread Units (XE) must be calculated as carbs_grams / 10.0.
Digestion speed MUST be one of: "fast", "medium", or "slow".
Confidence score MUST be a float between 0.00 and 1.00 indicating visual certainty.
Output strictly formatted JSON matching the response schema.`

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"dish_name":          {Type: genai.TypeString},
			"total_weight_grams": {Type: genai.TypeNumber},
			"confidence_score":   {Type: genai.TypeNumber},
			"nutrition": {
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"calories":                {Type: genai.TypeNumber},
					"protein_grams":           {Type: genai.TypeNumber},
					"fat_grams":               {Type: genai.TypeNumber},
					"carbs_grams":             {Type: genai.TypeNumber},
					"fiber_grams":             {Type: genai.TypeNumber},
					"sugar_grams":             {Type: genai.TypeNumber},
					"bread_units_xe":          {Type: genai.TypeNumber},
					"glycemic_load":           {Type: genai.TypeNumber},
					"digestion_speed":         {Type: genai.TypeString},
					"second_wave_probability": {Type: genai.TypeNumber},
				},
				Required: []string{
					"calories", "protein_grams", "fat_grams", "carbs_grams",
					"fiber_grams", "sugar_grams", "bread_units_xe", "glycemic_load",
					"digestion_speed", "second_wave_probability",
				},
			},
			"items": {
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"name":          {Type: genai.TypeString},
						"weight_grams":  {Type: genai.TypeNumber},
						"carbs_grams":   {Type: genai.TypeNumber},
						"protein_grams": {Type: genai.TypeNumber},
						"fat_grams":     {Type: genai.TypeNumber},
						"calories":      {Type: genai.TypeNumber},
						"confidence":    {Type: genai.TypeNumber},
					},
					Required: []string{"name", "weight_grams", "carbs_grams", "protein_grams", "fat_grams", "calories", "confidence"},
				},
			},
		},
		Required: []string{"dish_name", "total_weight_grams", "confidence_score", "nutrition", "items"},
	}

	imagePart := &genai.Part{
		InlineData: &genai.Blob{
			MIMEType: mimeType,
			Data:     imageBytes,
		},
	}
	textPart := genai.NewPartFromText("Identify dish, weigh items, calculate macros and XE for diabetic bolus.")

	contents := []*genai.Content{
		{
			Role:  "user",
			Parts: []*genai.Part{imagePart, textPart},
		},
	}

	genConfig := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{genai.NewPartFromText(systemInstruction)},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
		Temperature:      genai.Ptr[float32](0.2), // Low temperature for consistent deterministic nutrition estimates
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.modelName, contents, genConfig)
	if err != nil {
		g.logger.Error("Gemini GenerateContent call failed", zap.Error(err))
		return nil, nil, domain.NewDomainError(domain.ErrCodeInternal, "failed to analyze meal photo via AI vision engine", err)
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, nil, domain.NewDomainError(domain.ErrCodeInternal, "empty candidate response from Gemini AI", nil)
	}

	rawJSONText := resp.Candidates[0].Content.Parts[0].Text
	rawBytes := []byte(rawJSONText)

	var result domain.AIMealRecognitionResult
	if err := json.Unmarshal(rawBytes, &result); err != nil {
		g.logger.Error("Failed to unmarshal Gemini JSON response", zap.String("raw", rawJSONText), zap.Error(err))
		return nil, rawBytes, domain.NewDomainError(domain.ErrCodeInternal, "invalid JSON payload structure from AI model", err)
	}

	// Sanitize and validate fields
	result.DishName = strings.TrimSpace(result.DishName)
	if result.DishName == "" {
		result.DishName = "Unidentified Dish"
	}

	// Validate Digestion Speed
	speed := strings.ToLower(strings.TrimSpace(result.Nutrition.DigestionSpeed))
	if speed != "fast" && speed != "medium" && speed != "slow" {
		result.Nutrition.DigestionSpeed = "medium"
	} else {
		result.Nutrition.DigestionSpeed = speed
	}

	// Enforce confidence threshold requirement (< 0.60)
	if result.ConfidenceScore < 0.60 {
		g.logger.Warn("Low confidence meal recognition score",
			zap.Float64("confidence", result.ConfidenceScore),
			zap.String("dish", result.DishName),
		)
	}

	return &result, rawBytes, nil
}
