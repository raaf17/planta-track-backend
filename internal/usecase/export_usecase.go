package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	gStorage "github.com/raaf17/planta-track-backend/internal/gateway/storage"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type ExportUseCase interface {
	ExportAbsensi(ctx context.Context, userID string, req *model.ExportAbsensiRequest) (*model.ExportJobResponse, error)
	ExportAktivitas(ctx context.Context, userID string, req *model.ExportAktivitasRequest) (*model.ExportJobResponse, error)
	ExportPenggajian(ctx context.Context, userID string, req *model.ExportPenggajianRequest) (*model.ExportJobResponse, error)
	GetHistory(ctx context.Context, userID string, page, limit int) ([]model.ExportJobResponse, int64, error)
	GetDownloadURL(ctx context.Context, jobID, userID string) (string, error)
	CleanupExpiredFiles(ctx context.Context)
}

type exportUseCaseImpl struct {
	AbsensiRepository    repository.AbsensiRepository
	AktivitasRepository  repository.AktivitasRepository
	PenggajianRepository repository.PenggajianRepository
	Storage              gStorage.FileStorage
	Log                  *logrus.Logger
}

func NewExportUseCase(
	absensiRepo repository.AbsensiRepository,
	aktivitasRepo repository.AktivitasRepository,
	penggajianRepo repository.PenggajianRepository,
	storage gStorage.FileStorage,
	log *logrus.Logger,
) ExportUseCase {
	return &exportUseCaseImpl{
		AbsensiRepository:    absensiRepo,
		AktivitasRepository:  aktivitasRepo,
		PenggajianRepository: penggajianRepo,
		Storage:              storage,
		Log:                  log,
	}
}

func (u *exportUseCaseImpl) ExportAbsensi(ctx context.Context, userID string, req *model.ExportAbsensiRequest) (*model.ExportJobResponse, error) {
	jobID := uuid.NewString()
	exp := time.Now().Add(24 * time.Hour)
	u.Log.Infof("export absensi job=%s user=%s format=%s", jobID, userID, req.Format)
	return &model.ExportJobResponse{
		ID:        jobID,
		Type:      "absensi",
		Status:    "queued",
		ExpiresAt: &exp,
		CreatedAt: time.Now(),
	}, nil
}

func (u *exportUseCaseImpl) ExportAktivitas(ctx context.Context, userID string, req *model.ExportAktivitasRequest) (*model.ExportJobResponse, error) {
	jobID := uuid.NewString()
	exp := time.Now().Add(24 * time.Hour)
	u.Log.Infof("export aktivitas job=%s user=%s format=%s", jobID, userID, req.Format)
	return &model.ExportJobResponse{
		ID:        jobID,
		Type:      "aktivitas",
		Status:    "queued",
		ExpiresAt: &exp,
		CreatedAt: time.Now(),
	}, nil
}

func (u *exportUseCaseImpl) ExportPenggajian(ctx context.Context, userID string, req *model.ExportPenggajianRequest) (*model.ExportJobResponse, error) {
	jobID := uuid.NewString()
	exp := time.Now().Add(24 * time.Hour)
	u.Log.Infof("export penggajian job=%s user=%s bulan=%d tahun=%d", jobID, userID, req.PeriodeBulan, req.PeriodeTahun)
	return &model.ExportJobResponse{
		ID:        jobID,
		Type:      "penggajian",
		Status:    "queued",
		ExpiresAt: &exp,
		CreatedAt: time.Now(),
	}, nil
}

func (u *exportUseCaseImpl) GetHistory(ctx context.Context, userID string, page, limit int) ([]model.ExportJobResponse, int64, error) {
	return nil, 0, nil
}

func (u *exportUseCaseImpl) GetDownloadURL(ctx context.Context, jobID, userID string) (string, error) {
	return "", fmt.Errorf("job tidak ditemukan atau belum selesai")
}

func (u *exportUseCaseImpl) CleanupExpiredFiles(ctx context.Context) {
	u.Log.Info("cleanup expired export files")
}
