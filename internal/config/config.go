package config

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

// Config aggregates all operational settings for the application.
type Config struct {
	App        AppConfig
	Database   DatabaseConfig
	Redis      RedisConfig
	JWT        JWTConfig
	Telegram   TelegramConfig
	AI         AIConfig
	Security   SecurityConfig
	Telemetry TelemetryConfig
}

type AppConfig struct {
	Env      string `env:"APP_ENV" env-default:"development"` // "development", "staging", "production"
	Port     string `env:"API_PORT" env-default:":8080"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`
}

type DatabaseConfig struct {
	Host        string `env:"DB_HOST" env-default:"localhost"`
	Port        string `env:"DB_PORT" env-default:"5432"`
	User        string `env:"DB_USER" env-default:"postgres"`
	Password    string `env:"DB_PASSWORD" env-default:"postgres"`
	Name        string `env:"DB_NAME" env-default:"kant"`
	SSLMode     string `env:"DB_SSLMODE" env-default:"disable"`
	MaxConns    int32  `env:"DB_MAX_CONNS" env-default:"25"`
	MinConns    int32  `env:"DB_MIN_CONNS" env-default:"5"`
	MaxIdleTime string `env:"DB_MAX_IDLE_TIME" env-default:"15m"`
}

func (db DatabaseConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s&pool_max_conns=%d&pool_min_conns=%d",
		db.User, db.Password, db.Host, db.Port, db.Name, db.SSLMode, db.MaxConns, db.MinConns)
}

type RedisConfig struct {
	Addr     string `env:"REDIS_ADDR" env-default:"localhost:6379"`
	Password string `env:"REDIS_PASSWORD" env-default:""`
	DB       int    `env:"REDIS_DB" env-default:"0"`
}

type JWTConfig struct {
	Secret        string `env:"JWT_SECRET" env-default:"dev_jwt_secret_key_change_in_production"`
	AccessExpMins int    `env:"JWT_ACCESS_EXP_MINS" env-default:"15"`
	RefreshExpDays int   `env:"JWT_REFRESH_EXP_DAYS" env-default:"7"`
}

type TelegramConfig struct {
	BotToken string `env:"TELEGRAM_BOT_TOKEN" env-default:""`
}

type AIConfig struct {
	GeminiAPIKey string `env:"GEMINI_API_KEY" env-default:""`
	ModelName    string `env:"GEMINI_MODEL" env-default:"gemini-3.5-flash"`
}

type SecurityConfig struct {
	// MasterEncryptionKeyHex must be a 64-character hex string (32 bytes).
	MasterEncryptionKeyHex string `env:"MASTER_ENCRYPTION_KEY" env-default:"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"`
}

func (s SecurityConfig) MasterKeyBytes() ([]byte, error) {
	b, err := hex.DecodeString(s.MasterEncryptionKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode MASTER_ENCRYPTION_KEY hex string: %w", err)
	}
	if len(b) != 32 {
		return nil, errors.New("MASTER_ENCRYPTION_KEY must decode to exactly 32 bytes")
	}
	return b, nil
}

type TelemetryConfig struct {
	PrometheusPort string `env:"PROMETHEUS_PORT" env-default:":9090"`
	OTelEndpoint   string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" env-default:""`
	ServiceName    string `env:"OTEL_SERVICE_NAME" env-default:"kant-backend"`
}

// Load reads config from environment and validates fields.
func Load() (*Config, error) {
	_ = godotenv.Load(".env", "../.env", "../../.env")

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation error: %w", err)
	}

	return &cfg, nil
}

// Validate checks for critical configuration flaws in production environments.
func (c *Config) Validate() error {
	if c.App.Env == "production" {
		if c.JWT.Secret == "dev_jwt_secret_key_change_in_production" {
			return errors.New("JWT_SECRET must be explicitly set in production mode")
		}
		if c.Security.MasterEncryptionKeyHex == "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f" {
			return errors.New("MASTER_ENCRYPTION_KEY must be explicitly overridden in production mode")
		}
		if c.Telegram.BotToken == "" {
			return errors.New("TELEGRAM_BOT_TOKEN is required in production mode")
		}
		if c.AI.GeminiAPIKey == "" {
			return errors.New("GEMINI_API_KEY is required in production mode")
		}
	}
	_, err := c.Security.MasterKeyBytes()
	if err != nil {
		return fmt.Errorf("invalid encryption key: %w", err)
	}
	return nil
}
