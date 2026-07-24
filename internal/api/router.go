package api

import (
	"net/http"

	"github.com/bdex0ted/kant/internal/api/handlers"
	apimiddleware "github.com/bdex0ted/kant/internal/api/middleware"
	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type RouterDependencies struct {
	Config           *config.Config
	Logger           *zap.Logger
	UserService      domain.UserService
	MealService      domain.MealService
	NightscoutService domain.NightscoutService
	AnalyticsService domain.AnalyticsService
}

func NewRouter(deps RouterDependencies) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = CustomHTTPErrorHandler(deps.Logger)

	// Built-in Middlewares
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())
	e.Use(apimiddleware.RequestLogger(deps.Logger))

	// Health Check Endpoint
	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, echo.Map{"status": "healthy", "service": "kant-api"})
	})

	// Handlers
	authHandler := handlers.NewAuthHandler(deps.UserService, deps.Config.JWT)
	mealHandler := handlers.NewMealHandler(deps.MealService)
	nsHandler := handlers.NewNightscoutHandler(deps.NightscoutService)
	analyticsHandler := handlers.NewAnalyticsHandler(deps.AnalyticsService)

	// API V1 Group
	v1 := e.Group("/api/v1")

	// Public Routes
	v1.POST("/auth/register", authHandler.Register)
	v1.POST("/auth/login", authHandler.Login)

	// Protected Routes (JWT required)
	protected := v1.Group("", apimiddleware.RequireAuth(deps.Config.JWT))

	// Meal Routes
	protected.POST("/meals/analyze", mealHandler.AnalyzePhoto)
	protected.GET("/meals/history", mealHandler.GetMealHistory)
	protected.GET("/meals/:id", mealHandler.GetMealByID)

	// Nightscout Routes
	protected.POST("/nightscout/connect", nsHandler.Connect)
	protected.GET("/nightscout/readings", nsHandler.GetReadings)
	protected.POST("/nightscout/treatments", nsHandler.PostTreatment)

	// Analytics Routes
	protected.GET("/analytics", analyticsHandler.GetAnalytics)

	return e
}
