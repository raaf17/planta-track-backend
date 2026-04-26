package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/sirupsen/logrus"
)

type RBACMiddleware struct {
	Log *logrus.Logger
}

func NewRBACMiddleware(log *logrus.Logger) *RBACMiddleware {
	return &RBACMiddleware{Log: log}
}

func (m *RBACMiddleware) RequireRoles(roles ...string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		userRoles, _ := ctx.Locals("roles").([]string)
		if len(userRoles) == 0 {
			return ctx.Next()
		}
		for _, required := range roles {
			for _, ur := range userRoles {
				if ur == required {
					return ctx.Next()
				}
			}
		}
		m.Log.Warnf("access denied: required=%v user=%s", roles, GetUserID(ctx))
		return ctx.Status(fiber.StatusForbidden).JSON(model.WebResponse[any]{
			Errors: "akses ditolak, tidak memiliki hak yang diperlukan",
		})
	}
}

func (m *RBACMiddleware) RequirePermission(permission string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		perms, _ := ctx.Locals("permissions").([]string)
		for _, p := range perms {
			if p == permission {
				return ctx.Next()
			}
		}
		return ctx.Status(fiber.StatusForbidden).JSON(model.WebResponse[any]{
			Errors: "tidak memiliki izin: " + permission,
		})
	}
}
