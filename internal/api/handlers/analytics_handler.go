package handlers

import (
	"net/http"
	"strconv"

	"github.com/bdex0ted/kant/internal/api/middleware"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/labstack/echo/v4"
)

type AnalyticsHandler struct {
	analyticsService domain.AnalyticsService
}

func NewAnalyticsHandler(analyticsService domain.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

func (h *AnalyticsHandler) GetAnalytics(c echo.Context) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 {
		days = 7
	}

	summary, err := h.analyticsService.GetAnalytics(c.Request().Context(), userID, days)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, summary)
}
