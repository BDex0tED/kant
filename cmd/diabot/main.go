package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bdex0ted/kant/internal/ai"
	"github.com/bdex0ted/kant/internal/cache"
	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/database"
	"github.com/bdex0ted/kant/internal/jobs"
	"github.com/bdex0ted/kant/internal/logger"
	"github.com/bdex0ted/kant/internal/nightscout"
	"github.com/bdex0ted/kant/internal/pkg/crypto"
	"github.com/bdex0ted/kant/internal/pkg/ssrf"
	"github.com/bdex0ted/kant/internal/repositories/postgres"
	"github.com/bdex0ted/kant/internal/scheduler"
	"github.com/bdex0ted/kant/internal/services"
	"github.com/bdex0ted/kant/internal/telegram"
	"go.uber.org/zap"
)

func main() {
	// 1. Load Config
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// 2. Init Logger
	log, err := logger.NewLogger(cfg.App.LogLevel, cfg.App.Env)
	if err != nil {
		fmt.Printf("Fatal: failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting Kant Telegram Bot (Diabot) Service", zap.String("env", cfg.App.Env))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 3. Infrastructure Pools
	pgPool, err := database.NewPostgresPool(ctx, cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL pool", zap.Error(err))
	}
	defer pgPool.Close()

	redisClient, err := cache.NewRedisClient(ctx, cfg.Redis, log)
	if err != nil {
		log.Warn("Redis client failed to connect", zap.Error(err))
	} else {
		defer redisClient.Close()
	}

	// 4. Crypto & Helper Infrastructure
	masterKey, err := cfg.Security.MasterKeyBytes()
	if err != nil {
		log.Fatal("Invalid encryption master key configuration", zap.Error(err))
	}

	encryptor, err := crypto.NewAESEncryptor(masterKey)
	if err != nil {
		log.Fatal("Failed to initialize AES encryptor", zap.Error(err))
	}

	ssrfValidator := ssrf.NewValidator()
	nsClient := nightscout.NewClient(ssrfValidator, log)

	geminiClient, err := ai.NewGeminiClient(ctx, cfg.AI, log)
	if err != nil {
		log.Fatal("Failed to initialize Gemini Vision AI client", zap.Error(err))
	}

	// 5. Repositories & Services
	userRepo := postgres.NewUserRepository(pgPool.Pool)
	nsRepo := postgres.NewNightscoutRepository(pgPool.Pool)
	mealRepo := postgres.NewMealRepository(pgPool.Pool)
	analyticsRepo := postgres.NewAnalyticsRepository(pgPool.Pool)

	userService := services.NewUserService(userRepo, log)
	nsService := services.NewNightscoutService(nsRepo, nsClient, encryptor, log)
	mealService := services.NewMealService(mealRepo, userRepo, geminiClient, redisClient, log)
	analyticsService := services.NewAnalyticsService(analyticsRepo, redisClient, log)

	// 6. Background Job Engine & Scheduler
	jobEngine := jobs.NewJobEngine(pgPool.Pool, log)
	jobScheduler := scheduler.NewScheduler(jobEngine, log)

	go jobEngine.StartWorkerLoop(ctx, 5*time.Second)
	jobScheduler.StartRecurringTasks(ctx)

	// 7. Initialize Telegram Bot Server
	botServer, err := telegram.NewBotServer(cfg.Telegram, userService, mealService, nsService, analyticsService, log)
	if err != nil {
		log.Fatal("Failed to create Telegram bot server", zap.Error(err))
	}

	go botServer.Start()

	// 8. Graceful Shutdown Signal Handler
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutdown signal received, shutting down Telegram Bot service...")
	botServer.Stop()
	log.Info("Kant Diabot gracefully terminated")
}
