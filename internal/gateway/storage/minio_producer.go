package storage

import (
	"bytes"
	"context"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/sirupsen/logrus"
)

type minioFileStorage struct {
	Client *minio.Client
	Log    *logrus.Logger
}

func NewFileStorage(client *minio.Client, log *logrus.Logger) FileStorage {
	return &minioFileStorage{Client: client, Log: log}
}

func (s *minioFileStorage) Upload(ctx context.Context, req UploadRequest) (string, error) {
	_, err := s.Client.PutObject(ctx, req.Bucket, req.Key,
		bytes.NewReader(req.Data), req.Size,
		minio.PutObjectOptions{ContentType: req.ContentType},
	)
	if err != nil {
		s.Log.WithError(err).Errorf("failed to upload to minio: bucket=%s key=%s", req.Bucket, req.Key)
		return "", err
	}
	s.Log.Debugf("uploaded to minio: bucket=%s key=%s size=%d", req.Bucket, req.Key, req.Size)
	return req.Key, nil
}

func (s *minioFileStorage) GenerateSignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	bucket, objectKey := splitBucketKey(key)
	u, err := s.Client.PresignedGetObject(ctx, bucket, objectKey, ttl, nil)
	if err != nil {
		s.Log.WithError(err).Errorf("failed to generate signed url: key=%s", key)
		return "", err
	}
	return u.String(), nil
}

func (s *minioFileStorage) Delete(ctx context.Context, key string) error {
	bucket, objectKey := splitBucketKey(key)
	err := s.Client.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{})
	if err != nil {
		s.Log.WithError(err).Errorf("failed to delete from minio: key=%s", key)
	}
	return err
}

func (s *minioFileStorage) DeleteBulk(ctx context.Context, keys []string) error {
	objectsCh := make(chan minio.ObjectInfo, len(keys))
	for _, key := range keys {
		bucket, objectKey := splitBucketKey(key)
		_ = bucket
		objectsCh <- minio.ObjectInfo{Key: objectKey}
	}
	close(objectsCh)

	if len(keys) > 0 {
		bucket, _ := splitBucketKey(keys[0])
		for err := range s.Client.RemoveObjects(ctx, bucket, objectsCh, minio.RemoveObjectsOptions{}) {
			if err.Err != nil {
				s.Log.WithError(err.Err).Errorf("failed to delete object: %s", err.ObjectName)
			}
		}
	}
	return nil
}

func splitBucketKey(key string) (string, string) {
	for i, c := range key {
		if c == '/' {
			return key[:i], key[i+1:]
		}
	}
	return key, ""
}
