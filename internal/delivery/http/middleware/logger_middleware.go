package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func NewLoggerMiddleware(log *logrus.Logger) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		start := time.Now()
		err := ctx.Next()
		duration := time.Since(start)

		fields := logrus.Fields{
			"method":     ctx.Method(),
			"path":       ctx.Path(),
			"status":     ctx.Response().StatusCode(),
			"ip":         ctx.IP(),
			"duration":   duration.String(),
			"user_agent": ctx.Get("User-Agent"),
			"request_id": ctx.Get("X-Request-ID"),
		}
		if uid := GetUserID(ctx); uid != "" {
			fields["user_id"] = uid
		}

		status := ctx.Response().StatusCode()
		switch {
		case status >= 500:
			log.WithFields(fields).Error("server error")
		case status >= 400:
			log.WithFields(fields).Warn("client error")
		default:
			log.WithFields(fields).Info("request")
		}
		return err
	}
}
