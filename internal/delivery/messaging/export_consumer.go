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

type ExportConsumer struct {
	ExportUseCase usecase.ExportUseCase
	Redis         *redis.Client
	Log           *logrus.Logger
}

func NewExportConsumer(uc usecase.ExportUseCase, rdb *redis.Client, log *logrus.Logger) *ExportConsumer {
	return &ExportConsumer{ExportUseCase: uc, Redis: rdb, Log: log}
}

func (c *ExportConsumer) Consume() {
	go func() {
		c.Log.Info("export consumer started")
		for {
			result, err := c.Redis.BLPop(context.Background(), 0, "queue:export").Result()
			if err != nil {
				c.Log.WithError(err).Error("export consumer BLPOP error")
				time.Sleep(time.Second)
				continue
			}
			if len(result) < 2 {
				continue
			}
			var job struct {
				Type   string                     `json:"type"`
				UserID string                     `json:"user_id"`
				Req    model.ExportAbsensiRequest `json:"req"`
			}
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				c.Log.WithError(err).Error("failed to parse export job")
				continue
			}
			c.Log.Infof("processing export job type=%s user=%s", job.Type, job.UserID)
			switch job.Type {
			case "absensi":
				_, err = c.ExportUseCase.ExportAbsensi(context.Background(), job.UserID, &job.Req)
			default:
				c.Log.Warnf("unknown export type: %s", job.Type)
			}
			if err != nil {
				c.Log.WithError(err).Error("failed to process export job")
			}
		}
	}()
}

func (c *ExportConsumer) CleanupOldFiles(ctx context.Context) {
	c.Log.Info("cleaning up expired export files")
	c.ExportUseCase.CleanupExpiredFiles(ctx)
}
