package logger

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var sensitiveKeys = map[string]struct{}{
	"password":       {},
	"secret":         {},
	"token":          {},
	"jwt":            {},
	"api_key":        {},
	"api_secret":     {},
	"authorization":  {},
	"nightscout_token": {},
}

// RedactSecretField sanitizes values if key matches sensitive parameters.
func RedactSecretField(key string, val interface{}) zap.Field {
	lk := strings.ToLower(key)
	for sk := range sensitiveKeys {
		if strings.Contains(lk, sk) {
			return zap.String(key, "[REDACTED]")
		}
	}
	return zap.Any(key, val)
}

// NewLogger initializes a production Zap logger with structured output.
func NewLogger(level string, env string) (*zap.Logger, error) {
	var zapConfig zap.Config

	if env == "production" {
		zapConfig = zap.NewProductionConfig()
		zapConfig.EncoderConfig.TimeKey = "timestamp"
		zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		zapConfig = zap.NewDevelopmentConfig()
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	var parsedLevel zapcore.Level
	if err := parsedLevel.UnmarshalText([]byte(strings.ToLower(level))); err != nil {
		parsedLevel = zapcore.InfoLevel
	}
	zapConfig.Level = zap.NewAtomicLevelAt(parsedLevel)

	logger, err := zapConfig.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	if err != nil {
		return nil, fmt.Errorf("failed to build zap logger: %w", err)
	}

	return logger, nil
}
