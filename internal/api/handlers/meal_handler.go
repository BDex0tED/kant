package handlers

import (
	"io"
	"net/http"
	"strconv"

	"github.com/bdex0ted/kant/internal/api/middleware"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type MealHandler struct {
	mealService domain.MealService
}

func NewMealHandler(mealService domain.MealService) *MealHandler {
	return &MealHandler{mealService: mealService}
}

func (h *MealHandler) AnalyzePhoto(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "missing 'photo' form-data field", err)
	}

	file, err := fileHeader.Open()
	if err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "unable to open uploaded file", err)
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(file)
	if err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "failed to read image file content", err)
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	analysis, err := h.mealService.AnalyzeMealPhoto(c.Request().Context(), userID, imageBytes, mimeType)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, analysis)
}

func (h *MealHandler) GetMealByID(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	mealIDStr := c.Param("id")
	mealID, err := uuid.Parse(mealIDStr)
	if err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid meal ID format", err)
	}

	analysis, err := h.mealService.GetMealByID(c.Request().Context(), userID, mealID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, analysis)
}

func (h *MealHandler) GetMealHistory(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	filter := domain.FilterMealOptions{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	}

	meals, total, err := h.mealService.GetUserMealHistory(c.Request().Context(), filter)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"meals":  meals,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}
