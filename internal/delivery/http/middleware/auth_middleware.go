package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type AuthMiddleware struct {
	AuthUseCase usecase.AuthUseCase
	Log         *logrus.Logger
}

func NewAuthMiddleware(authUC usecase.AuthUseCase, log *logrus.Logger) *AuthMiddleware {
	return &AuthMiddleware{AuthUseCase: authUC, Log: log}
}

func (m *AuthMiddleware) Authenticate(ctx *fiber.Ctx) error {
	authHeader := ctx.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Errors: "token tidak ditemukan",
		})
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	userID, sessionID, err := m.AuthUseCase.ValidateAccessToken(ctx.Context(), token)
	if err != nil {
		m.Log.WithError(err).Warn("invalid access token")
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Errors: "token tidak valid atau sudah kadaluarsa",
		})
	}

	ctx.Locals("userID", userID)
	ctx.Locals("sessionID", sessionID)
	return ctx.Next()
}

func (m *AuthMiddleware) OptionalAuth(ctx *fiber.Ctx) error {
	authHeader := ctx.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		userID, sessionID, err := m.AuthUseCase.ValidateAccessToken(ctx.Context(), token)
		if err == nil {
			ctx.Locals("userID", userID)
			ctx.Locals("sessionID", sessionID)
		}
	}
	return ctx.Next()
}

func GetUserID(ctx *fiber.Ctx) string {
	v, _ := ctx.Locals("userID").(string)
	return v
}

func GetSessionID(ctx *fiber.Ctx) string {
	v, _ := ctx.Locals("sessionID").(string)
	return v
}
