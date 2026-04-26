package usecase

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	gStorage "github.com/raaf17/planta-track-backend/internal/gateway/storage"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/sirupsen/logrus"
)

type UploadUseCase interface {
	UploadImage(ctx context.Context, data []byte, originalName, bucket string) (*model.UploadImageResponse, error)
	UploadDocument(ctx context.Context, data []byte, originalName, bucket string) (*model.UploadImageResponse, error)
	GetSignedURL(ctx context.Context, key string) (*model.SignedURLResponse, error)
	Delete(ctx context.Context, key string) error
}

type uploadUseCaseImpl struct {
	Storage  gStorage.FileStorage
	Log      *logrus.Logger
	Validate *validator.Validate
}

func NewUploadUseCase(storage gStorage.FileStorage, log *logrus.Logger, validate *validator.Validate) UploadUseCase {
	return &uploadUseCaseImpl{Storage: storage, Log: log, Validate: validate}
}

func (u *uploadUseCaseImpl) UploadImage(ctx context.Context, data []byte, originalName, bucket string) (*model.UploadImageResponse, error) {
	mime, err := gStorage.ValidateMIME(data)
	if err != nil {
		return nil, fmt.Errorf("format file tidak didukung")
	}
	if !strings.HasPrefix(mime, "image/") {
		return nil, fmt.Errorf("file harus berupa gambar")
	}

	processed, err := gStorage.ResizeAndCompress(data, 1280, 960, 80)
	if err != nil {
		u.Log.WithError(err).Warn("failed to process image, using original")
		processed = data
	}

	stripped, err := gStorage.StripEXIF(processed)
	if err == nil {
		processed = stripped
	}

	key := gStorage.BuildKey(bucket, "images", uuid.NewString()+".jpg")
	savedKey, err := u.Storage.Upload(ctx, gStorage.UploadRequest{
		Bucket:      bucket,
		Key:         strings.TrimPrefix(key, bucket+"/"),
		Data:        processed,
		ContentType: "image/jpeg",
		Size:        int64(len(processed)),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengupload gambar")
	}

	signedURL, _ := u.Storage.GenerateSignedURL(ctx, savedKey, time.Hour)
	return &model.UploadImageResponse{
		Key:         savedKey,
		URL:         signedURL,
		ContentType: "image/jpeg",
		SizeBytes:   int64(len(processed)),
	}, nil
}

func (u *uploadUseCaseImpl) UploadDocument(ctx context.Context, data []byte, originalName, bucket string) (*model.UploadImageResponse, error) {
	mime, err := gStorage.ValidateMIME(data)
	if err != nil {
		return nil, fmt.Errorf("format file tidak didukung")
	}

	ext := filepath.Ext(originalName)
	if ext == "" {
		ext = ".pdf"
	}
	key := gStorage.BuildKey(bucket, "documents", uuid.NewString()+ext)
	savedKey, err := u.Storage.Upload(ctx, gStorage.UploadRequest{
		Bucket:      bucket,
		Key:         strings.TrimPrefix(key, bucket+"/"),
		Data:        data,
		ContentType: mime,
		Size:        int64(len(data)),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengupload dokumen")
	}

	signedURL, _ := u.Storage.GenerateSignedURL(ctx, savedKey, time.Hour)
	return &model.UploadImageResponse{
		Key:         savedKey,
		URL:         signedURL,
		ContentType: mime,
		SizeBytes:   int64(len(data)),
	}, nil
}

func (u *uploadUseCaseImpl) GetSignedURL(ctx context.Context, key string) (*model.SignedURLResponse, error) {
	if key == "" {
		return nil, fmt.Errorf("key tidak boleh kosong")
	}
	ttl := time.Hour
	url, err := u.Storage.GenerateSignedURL(ctx, key, ttl)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat signed URL")
	}
	return &model.SignedURLResponse{URL: url, ExpiresIn: int(ttl.Seconds())}, nil
}

func (u *uploadUseCaseImpl) Delete(ctx context.Context, key string) error {
	if key == "" {
		return fmt.Errorf("key tidak boleh kosong")
	}
	return u.Storage.Delete(ctx, key)
}
