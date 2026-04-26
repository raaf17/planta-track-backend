package middleware

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type AuditMiddleware struct {
	AuditRepository repository.AuditRepository
	Log             *logrus.Logger
}

func NewAuditMiddleware(auditRepo repository.AuditRepository, log *logrus.Logger) *AuditMiddleware {
	return &AuditMiddleware{AuditRepository: auditRepo, Log: log}
}

func (m *AuditMiddleware) AuditLog(ctx *fiber.Ctx) error {
	method := ctx.Method()
	if method == fiber.MethodGet || method == fiber.MethodOptions {
		return ctx.Next()
	}

	start := time.Now()
	err := ctx.Next()
	duration := time.Since(start)

	status := ctx.Response().StatusCode()
	if status >= 200 && status < 300 {
		go func() {
			action := methodToAction(method)
			entityType, entityID := parseEntityFromPath(ctx.Path())

			body := ctx.Body()
			var newData interface{}
			_ = json.Unmarshal(body, &newData)
			newDataStr := ""
			if b, e := json.Marshal(newData); e == nil {
				newDataStr = string(b)
			}

			log := &entity.AuditLog{
				ID:         uuid.NewString(),
				UserID:     GetUserID(ctx),
				EntityType: entityType,
				EntityID:   entityID,
				Action:     action,
				NewData:    newDataStr,
				IPAddress:  ctx.IP(),
				UserAgent:  ctx.Get("User-Agent"),
				CreatedAt:  time.Now(),
			}
			if err2 := m.AuditRepository.Create(ctx.Context(), log); err2 != nil {
				m.Log.WithError(err2).Warn("failed to write audit log")
			}
			m.Log.Debugf("audit: %s %s %s duration=%s", action, entityType, entityID, duration)
		}()
	}

	return err
}

func methodToAction(method string) string {
	switch method {
	case fiber.MethodPost:
		return "create"
	case fiber.MethodPut, fiber.MethodPatch:
		return "update"
	case fiber.MethodDelete:
		return "delete"
	default:
		return strings.ToLower(method)
	}
}

func parseEntityFromPath(path string) (entityType, entityID string) {
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/")
	if len(parts) >= 1 {
		entityType = parts[0]
	}
	if len(parts) >= 2 {
		entityID = parts[1]
	}
	return
}
