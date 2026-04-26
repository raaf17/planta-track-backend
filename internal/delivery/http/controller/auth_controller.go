package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type AuthController struct {
	AuthUseCase usecase.AuthUseCase
	Log         *logrus.Logger
}

func NewAuthController(authUC usecase.AuthUseCase, log *logrus.Logger) *AuthController {
	return &AuthController{AuthUseCase: authUC, Log: log}
}

// @Summary Login
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Login"
// @Success 200 {object} model.WebResponse[model.LoginResponse]
// @Router /api/v1/auth/login [post]
func (c *AuthController) Login(ctx *fiber.Ctx) error {
	req := new(model.LoginRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.AuthUseCase.Login(ctx.Context(), req)
	if err != nil {
		c.Log.WithError(err).Warn("login failed")
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.LoginResponse]{Data: resp})
}

// @Summary Refresh token
// @Tags Auth
// @Router /api/v1/auth/refresh [post]
func (c *AuthController) Refresh(ctx *fiber.Ctx) error {
	req := new(model.RefreshTokenRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.AuthUseCase.Refresh(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.LoginResponse]{Data: resp})
}

// @Summary Logout
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/logout [post]
func (c *AuthController) Logout(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	sessionID := middleware.GetSessionID(ctx)
	if err := c.AuthUseCase.Logout(ctx.Context(), userID, sessionID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "logged out"})
}

// @Summary Logout semua session
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/logout-all [post]
func (c *AuthController) LogoutAll(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	if err := c.AuthUseCase.LogoutAll(ctx.Context(), userID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "all sessions revoked"})
}

// @Summary Get current user
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/me [get]
func (c *AuthController) Me(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	resp, err := c.AuthUseCase.Me(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.UserResponse]{Data: resp})
}

// @Summary Ganti password
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/change-password [put]
func (c *AuthController) ChangePassword(ctx *fiber.Ctx) error {
	req := new(model.ChangePasswordRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	if err := c.AuthUseCase.ChangePassword(ctx.Context(), userID, req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "password berhasil diubah"})
}

// @Summary List sessions
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/sessions [get]
func (c *AuthController) GetSessions(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	resp, err := c.AuthUseCase.GetSessions(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[[]model.SessionResponse]{Data: resp})
}

// @Summary Revoke session
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/sessions/:id [delete]
func (c *AuthController) RevokeSession(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	sessionID := ctx.Params("id")
	if err := c.AuthUseCase.RevokeSession(ctx.Context(), userID, sessionID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "session dicabut"})
}

// @Summary Register FCM token
// @Tags Auth
// @Security BearerAuth
// @Router /api/v1/auth/fcm-token [post]
func (c *AuthController) RegisterFCMToken(ctx *fiber.Ctx) error {
	req := new(model.FCMTokenRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	if err := c.AuthUseCase.RegisterFCMToken(ctx.Context(), userID, req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "FCM token registered"})
}
