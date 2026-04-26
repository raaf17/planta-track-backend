package controller

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type HealthController struct {
	DB    *gorm.DB
	Redis *redis.Client
	Minio *minio.Client
	Log   *logrus.Logger
}

func NewHealthController(db *gorm.DB, rdb *redis.Client, minio *minio.Client, log *logrus.Logger) *HealthController {
	return &HealthController{DB: db, Redis: rdb, Minio: minio, Log: log}
}

func (c *HealthController) Health(ctx *fiber.Ctx) error {
	return ctx.JSON(fiber.Map{"status": "ok", "time": time.Now()})
}

func (c *HealthController) Ready(ctx *fiber.Ctx) error {
	checks := fiber.Map{}
	allOK := true

	sqlDB, err := c.DB.DB()
	if err != nil || sqlDB.PingContext(context.Background()) != nil {
		checks["database"] = "unhealthy"
		allOK = false
	} else {
		checks["database"] = "healthy"
	}

	if err := c.Redis.Ping(context.Background()).Err(); err != nil {
		checks["redis"] = "unhealthy"
		allOK = false
	} else {
		checks["redis"] = "healthy"
	}

	if _, err := c.Minio.ListBuckets(context.Background()); err != nil {
		checks["minio"] = "unhealthy"
		allOK = false
	} else {
		checks["minio"] = "healthy"
	}

	status := fiber.StatusOK
	if !allOK {
		status = fiber.StatusServiceUnavailable
	}
	return ctx.Status(status).JSON(fiber.Map{"status": map[bool]string{true: "ready", false: "not ready"}[allOK], "checks": checks})
}
