package handlers

import (
	"net/http"
	"strconv"

	"github.com/bdex0ted/kant/internal/api/middleware"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/labstack/echo/v4"
)

type NightscoutHandler struct {
	nsService domain.NightscoutService
}

func NewNightscoutHandler(nsService domain.NightscoutService) *NightscoutHandler {
	return &NightscoutHandler{nsService: nsService}
}

type ConnectNightscoutRequest struct {
	URL       string `json:"url"`
	APISecret string `json:"api_secret"`
}

type CreateTreatmentRequest struct {
	Carbs float64 `json:"carbs"`
	Notes string  `json:"notes"`
}

func (h *NightscoutHandler) Connect(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	var req ConnectNightscoutRequest
	if err := c.Bind(&req); err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid JSON payload", err)
	}

	if err := h.nsService.Connect(c.Request().Context(), userID, req.URL, req.APISecret); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Nightscout account connected successfully",
		"url":     req.URL,
	})
}

func (h *NightscoutHandler) GetReadings(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	count, _ := strconv.Atoi(c.QueryParam("count"))
	if count <= 0 {
		count = 10
	}

	readings, err := h.nsService.FetchLatestReadings(c.Request().Context(), userID, count)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"readings": readings,
	})
}

func (h *NightscoutHandler) PostTreatment(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	var req CreateTreatmentRequest
	if err := c.Bind(&req); err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid JSON payload", err)
	}

	if err := h.nsService.PostCarbTreatment(c.Request().Context(), userID, req.Carbs, req.Notes); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Carb treatment posted to Nightscout",
	})
}
