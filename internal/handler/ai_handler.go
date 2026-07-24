package handler

import (
	"io"
	"net/http"

	"github.com/bdex0ted/kant/internal/ai"
	"github.com/labstack/echo/v4"
)

type AIHandler struct {
	aiService ai.Service
}

func NewAIHandler(aiService ai.Service) *AIHandler {
	return &AIHandler{
		aiService: aiService,
	}
}

// AskAI accepts an image upload via multipart/form-data and returns the estimated carbs.
func (h *AIHandler) AskAI(c echo.Context) error {
	if h.aiService == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"error": "AI service is not configured (missing API key)",
		})
	}

	file, err := c.FormFile("image")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "image file is required in 'image' form field",
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to open uploaded file",
		})
	}
	defer src.Close()

	imgData, err := io.ReadAll(src)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to read uploaded file",
		})
	}

	// Determine MIME type (e.g. image/jpeg, image/png)
	mimeType := file.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg" // fallback
	}

	macros, err := h.aiService.EstimateFromImage(c.Request().Context(), imgData, mimeType)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ai estimation failed: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, macros)
}

// AskRequest is the body for text prompts.
type AskRequest struct {
	Text string `json:"text"`
}

// AskAIText accepts a JSON body with a text prompt and returns the AI's answer.
func (h *AIHandler) AskAIText(c echo.Context) error {
	if h.aiService == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"error": "AI service is not configured (missing API key)",
		})
	}

	var req AskRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body, expected {\"text\": \"...\"}",
		})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "text field is required",
		})
	}

	answer, err := h.aiService.AskText(c.Request().Context(), req.Text)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ai text generation failed: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"answer": answer,
	})
}

// RegisterRoutes sets up the HTTP endpoints for the AI handler.
func (h *AIHandler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api/v1")
	api.POST("/ai/estimate", h.AskAI)
	api.POST("/ai/ask", h.AskAIText)
}
