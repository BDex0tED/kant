package handlers

import (
	"net/http"

	"github.com/bdex0ted/kant/internal/api/middleware"
	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	userService domain.UserService
	jwtCfg      config.JWTConfig
}

func NewAuthHandler(userService domain.UserService, jwtCfg config.JWTConfig) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtCfg:      jwtCfg,
	}
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid JSON payload", err)
	}

	user, err := h.userService.RegisterEmailUser(c.Request().Context(), req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		return err
	}

	token, err := middleware.GenerateJWT(user.ID, user.Role, h.jwtCfg)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, AuthResponse{
		Token: token,
		User:  user,
	})
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid JSON payload", err)
	}

	user, err := h.userService.AuthenticateEmail(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return err
	}

	token, err := middleware.GenerateJWT(user.ID, user.Role, h.jwtCfg)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User:  user,
	})
}
