package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// Macronutrients defines the strict JSON schema returned by Gemini.
type Macronutrients struct {
	Carbs    float64 `json:"Углеводы"`
	Proteins float64 `json:"Белки"`
	Fats     float64 `json:"Жиры"`
	Calories float64 `json:"Калории"`
	Weight   float64 `json:"Вес"`
	Notes    string  `json:"Примечание"` // Explanation of the estimate
}

// Service defines the interface for interacting with the AI.
type Service interface {
	EstimateFromImage(ctx context.Context, imageData []byte, mimeType string) (*Macronutrients, error)
	EstimateFromAudio(ctx context.Context, audioData []byte, mimeType string) (*Macronutrients, error)
	AskText(ctx context.Context, prompt string) (string, error)
}

type GeminiService struct {
	client *genai.Client
	model  string
}

// NewGeminiService creates a new AI service using Google GenAI.
func NewGeminiService(apiKey string) (*GeminiService, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	return &GeminiService{
		client: client,
		model:  "gemini-3.5-flash",
	}, nil
}

// config returns the strict JSON schema configuration for generation.
func (s *GeminiService) config() *genai.GenerateContentConfig {
	prompt := `Ты — опытный клинический диетолог и эндокринолог, специализирующийся по сахарному диабету. Оцени макронутриенты и калорийность блюда пользователя. Всегда выдавай ответ в валидном формате JSON.`

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"Углеводы":   {Type: genai.TypeNumber},
			"Белки":      {Type: genai.TypeNumber},
			"Жиры":       {Type: genai.TypeNumber},
			"Калории":    {Type: genai.TypeNumber},
			"Вес":        {Type: genai.TypeNumber},
			"Примечание": {Type: genai.TypeString},
		},
	}

	return &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				genai.NewPartFromText(prompt),
			},
		},
	}
}

// EstimateFromImage estimates carbs from a photo.
func (s *GeminiService) EstimateFromImage(ctx context.Context, imageData []byte, mimeType string) (*Macronutrients, error) {
	prompt := genai.NewPartFromText("Если на фото видны весы с числовым дисплеем — точно прочитай КАЖДУЮ цифру на экране, включая единицы измерения (г/кг). \nНе округляй и не угадывай цифры, которые плохо видны — если цифра нечитаема, укажи это в поле \"Примечание\".\nЕсли весов нет, оцени вес блюда по объёму и типу посуды, и явно укажи в \"Примечание\", что вес приблизительный.")
	imagePart := genai.NewPartFromBytes(imageData, mimeType)

	content := &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{prompt, imagePart},
	}

	resp, err := s.client.Models.GenerateContent(ctx, s.model, []*genai.Content{content}, s.config())
	if err != nil {
		return nil, fmt.Errorf("failed to generate content from image: %w", err)
	}

	return s.parseResponse(resp)
}

// EstimateFromAudio estimates carbs from a voice memo.
func (s *GeminiService) EstimateFromAudio(ctx context.Context, audioData []byte, mimeType string) (*Macronutrients, error) {
	prompt := genai.NewPartFromText("The user is describing their meal. Estimate the carbohydrates.")
	audioPart := genai.NewPartFromBytes(audioData, mimeType)

	content := &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{prompt, audioPart},
	}

	resp, err := s.client.Models.GenerateContent(ctx, s.model, []*genai.Content{content}, s.config())
	if err != nil {
		return nil, fmt.Errorf("failed to generate content from audio: %w", err)
	}

	return s.parseResponse(resp)
}

func (s *GeminiService) parseResponse(resp *genai.GenerateContentResponse) (*Macronutrients, error) {
	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from gemini")
	}

	part := resp.Candidates[0].Content.Parts[0]
	// The error said part.Text is a string
	text := part.Text
	if text == "" {
		return nil, fmt.Errorf("failed to extract text from response")
	}

	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var macros Macronutrients
	if err := json.Unmarshal([]byte(text), &macros); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from gemini: %w (raw: %s)", err, text)
	}

	return &macros, nil
}

// AskText answers a general text prompt using an endocrinologist persona.
func (s *GeminiService) AskText(ctx context.Context, prompt string) (string, error) {
	prompt = "Ты профессиональный эндокринолог с опытом более 15 лет специализирующийся на сахарном диабете. Ответь на этот вопрос: " + prompt

	content := &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{genai.NewPartFromText(prompt)},
	}

	// We don't use s.config() here because we want plain text output, not the strict JSON macros schema.
	resp, err := s.client.Models.GenerateContent(ctx, s.model, []*genai.Content{content}, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate text response: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from gemini")
	}

	part := resp.Candidates[0].Content.Parts[0]
	if part.Text == "" {
		return "", fmt.Errorf("failed to extract text from response")
	}

	return part.Text, nil
}
