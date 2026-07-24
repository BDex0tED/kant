package api

import (
	"errors"
	"net/http"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CustomHTTPErrorHandler handles all Echo errors and maps domain errors to standard JSON response.
func CustomHTTPErrorHandler(logger *zap.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		var (
			statusCode = http.StatusInternalServerError
			code       = string(domain.ErrCodeInternal)
			message    = "an internal server error occurred"
		)

		var de *domain.DomainError
		if errors.As(err, &de) {
			code = string(de.Code)
			message = de.Message

			switch de.Code {
			case domain.ErrCodeInvalidInput:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeUnauthorized:
				statusCode = http.StatusUnauthorized
			case domain.ErrCodeForbidden, domain.ErrCodeSSRFForbidden:
				statusCode = http.StatusForbidden
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeConflict:
				statusCode = http.StatusConflict
			case domain.ErrCodeRateLimitExceeded:
				statusCode = http.StatusTooManyRequests
			case domain.ErrCodeNightscoutFailed:
				statusCode = http.StatusBadGateway
			case domain.ErrCodeLowConfidence:
				statusCode = http.StatusUnprocessableEntity
			default:
				statusCode = http.StatusInternalServerError
			}
		} else if he, ok := err.(*echo.HTTPError); ok {
			statusCode = he.Code
			if msg, ok := he.Message.(string); ok {
				message = msg
			} else {
				message = http.StatusText(he.Code)
			}
			code = "HTTP_ERROR"
		} else {
			logger.Error("Unhandled system error", zap.Error(err))
		}

		resp := ErrorResponse{
			Error: ErrorDetail{
				Code:    code,
				Message: message,
			},
		}

		_ = c.JSON(statusCode, resp)
	}
}
