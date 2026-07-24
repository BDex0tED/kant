package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bdex0ted/kant/internal/ai"
	"github.com/bdex0ted/kant/internal/api"
	"github.com/bdex0ted/kant/internal/cache"
	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/database"
	"github.com/bdex0ted/kant/internal/logger"
	"github.com/bdex0ted/kant/internal/nightscout"
	"github.com/bdex0ted/kant/internal/pkg/crypto"
	"github.com/bdex0ted/kant/internal/pkg/ssrf"
	"github.com/bdex0ted/kant/internal/repositories/postgres"
	"github.com/bdex0ted/kant/internal/services"
	"go.uber.org/zap"
)

func main() {
	// 1. Load & Validate Configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize Zap Logger
	log, err := logger.NewLogger(cfg.App.LogLevel, cfg.App.Env)
	if err != nil {
		fmt.Printf("Fatal: failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting Kant API Backend Service", zap.String("env", cfg.App.Env), zap.String("port", cfg.App.Port))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 3. Initialize Infrastructure Connections
	pgPool, err := database.NewPostgresPool(ctx, cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL pool", zap.Error(err))
	}
	defer pgPool.Close()

	redisClient, err := cache.NewRedisClient(ctx, cfg.Redis, log)
	if err != nil {
		log.Warn("Redis connection failed, cache degraded", zap.Error(err))
	} else {
		defer redisClient.Close()
	}

	// 4. Initialize Security & Helper Modules
	masterKey, err := cfg.Security.MasterKeyBytes()
	if err != nil {
		log.Fatal("Invalid encryption key configuration", zap.Error(err))
	}

	encryptor, err := crypto.NewAESEncryptor(masterKey)
	if err != nil {
		log.Fatal("Failed to initialize AES encryptor", zap.Error(err))
	}

	ssrfValidator := ssrf.NewValidator()
	nsClient := nightscout.NewClient(ssrfValidator, log)

	geminiClient, err := ai.NewGeminiClient(ctx, cfg.AI, log)
	if err != nil {
		log.Warn("Gemini Vision AI initialization warning (check API key)", zap.Error(err))
	}

	// 5. Initialize Repositories
	userRepo := postgres.NewUserRepository(pgPool.Pool)
	nsRepo := postgres.NewNightscoutRepository(pgPool.Pool)
	mealRepo := postgres.NewMealRepository(pgPool.Pool)
	analyticsRepo := postgres.NewAnalyticsRepository(pgPool.Pool)

	// 6. Initialize Services
	userService := services.NewUserService(userRepo, log)
	nsService := services.NewNightscoutService(nsRepo, nsClient, encryptor, log)
	mealService := services.NewMealService(mealRepo, userRepo, geminiClient, redisClient, log)
	analyticsService := services.NewAnalyticsService(analyticsRepo, redisClient, log)

	// 7. Initialize Echo HTTP Router
	router := api.NewRouter(api.RouterDependencies{
		Config:           cfg,
		Logger:           log,
		UserService:      userService,
		MealService:      mealService,
		NightscoutService: nsService,
		AnalyticsService: analyticsService,
	})

	// 8. Start HTTP Server Async
	go func() {
		if err := router.Start(cfg.App.Port); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server execution error", zap.Error(err))
		}
	}()

	// 9. Graceful Shutdown Signal Interceptor
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutdown signal received, terminating active services gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := router.Shutdown(shutdownCtx); err != nil {
		log.Error("Forced HTTP server shutdown", zap.Error(err))
	}

	log.Info("Kant API backend gracefully shut down")
}
