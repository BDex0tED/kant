package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const UserIDContextKey = "user_id"

type JWTClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateJWT creates a signed JWT string for a user.
func GenerateJWT(userID uuid.UUID, role string, cfg config.JWTConfig) (string, error) {
	claims := &JWTClaims{
		UserID: userID.String(),
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.AccessExpMins) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return signed, nil
}

// RequireAuth middleware verifies Bearer JWT token in Authorization header.
func RequireAuth(cfg config.JWTConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return domain.ErrUnauthorized
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				return domain.ErrUnauthorized
			}

			tokenStr := parts[1]
			token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(cfg.Secret), nil
			})

			if err != nil || !token.Valid {
				return domain.ErrUnauthorized
			}

			claims, ok := token.Claims.(*JWTClaims)
			if !ok {
				return domain.ErrUnauthorized
			}

			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				return domain.ErrUnauthorized
			}

			c.Set(UserIDContextKey, userID)
			return next(c)
		}
	}
}

// GetUserIDFromContext extracts parsed user UUID from Echo request context.
func GetUserIDFromContext(c echo.Context) (uuid.UUID, error) {
	val := c.Get(UserIDContextKey)
	userID, ok := val.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, domain.ErrUnauthorized
	}
	return userID, nil
}
