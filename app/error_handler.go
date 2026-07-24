package app

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

func ErrorHandler(err error, c echo.Context) {
	var (
		code = http.StatusInternalServerError
		msg  = "internal server error"
	)

	switch {
	case errors.Is(err, ErrNotFound):
		code = http.StatusNotFound
		msg = err.Error()

	case errors.Is(err, ErrConflict):
		code = http.StatusConflict
		msg = err.Error()

	case errors.Is(err, ErrUnauthorized):
		code = http.StatusUnauthorized
		msg = err.Error()

	case errors.Is(err, ErrForbidden):
		code = http.StatusForbidden
		msg = err.Error()

	case errors.Is(err, ErrValidation):
		code = http.StatusBadRequest
		msg = err.Error()

	case errors.Is(err, ErrBadRequest):
		code = http.StatusBadRequest
		msg = err.Error()

	case errors.Is(err, ErrInternal):
		code = http.StatusInternalServerError
		msg = err.Error()

	}

	slog.Error("request failed",
		"status", code,
		"error", err,
		"path", c.Path(),
	)

	if !c.Response().Committed {
		_ = c.JSON(code, map[string]any{
			"message": msg,
		})
	}
}
