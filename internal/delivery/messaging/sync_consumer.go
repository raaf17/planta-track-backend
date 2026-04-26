package messaging

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type SyncConsumer struct {
	Redis *redis.Client
	Log   *logrus.Logger
}

func NewSyncConsumer(rdb *redis.Client, log *logrus.Logger) *SyncConsumer {
	return &SyncConsumer{Redis: rdb, Log: log}
}

func (c *SyncConsumer) Consume() {
	go func() {
		c.Log.Info("sync consumer started")
		for {
			result, err := c.Redis.BLPop(context.Background(), 0, "queue:sync").Result()
			if err != nil {
				c.Log.WithError(err).Error("sync consumer BLPOP error")
				time.Sleep(time.Second)
				continue
			}
			if len(result) < 2 {
				continue
			}
			var job map[string]interface{}
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				c.Log.WithError(err).Error("failed to parse sync job")
				continue
			}
			c.Log.Infof("processing sync job: %v", job)
		}
	}()
}
