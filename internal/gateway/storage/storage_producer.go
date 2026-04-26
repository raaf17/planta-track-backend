package storage

import (
	"context"
	"time"
)

type FileStorage interface {
	Upload(ctx context.Context, req UploadRequest) (key string, err error)
	GenerateSignedURL(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
	DeleteBulk(ctx context.Context, keys []string) error
}

type UploadRequest struct {
	Bucket      string
	Key         string
	Data        []byte
	ContentType string
	Size        int64
}
