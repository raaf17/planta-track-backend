package messaging

import (
	"context"
	"encoding/json"
	"time"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type NotificationConsumer struct {
	NotificationUseCase usecase.NotificationUseCase
	Redis               *redis.Client
	Log                 *logrus.Logger
}

func NewNotificationConsumer(uc usecase.NotificationUseCase, rdb *redis.Client, log *logrus.Logger) *NotificationConsumer {
	return &NotificationConsumer{NotificationUseCase: uc, Redis: rdb, Log: log}
}

func (c *NotificationConsumer) Consume() {
	go func() {
		c.Log.Info("notification consumer started")
		for {
			result, err := c.Redis.BLPop(context.Background(), 0, "queue:notification").Result()
			if err != nil {
				c.Log.WithError(err).Error("notification consumer BLPOP error")
				time.Sleep(time.Second)
				continue
			}
			if len(result) < 2 {
				continue
			}
			var job model.NotificationJob
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				c.Log.WithError(err).Error("failed to parse notification job")
				continue
			}
			if err := c.NotificationUseCase.ProcessJob(context.Background(), &job); err != nil {
				c.Log.WithError(err).Error("failed to process notification job")
			}
		}
	}()
}
