package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	gStorage "github.com/raaf17/planta-track-backend/internal/gateway/storage"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type PenggajianUseCase interface {
	Preview(ctx context.Context, req *model.GeneratePenggajianRequest) ([]model.PenggajianResponse, error)
	Generate(ctx context.Context, req *model.GeneratePenggajianRequest) ([]model.PenggajianResponse, error)
	FindAll(ctx context.Context, filter entity.PenggajianFilter) ([]model.PenggajianResponse, int64, error)
	FindByID(ctx context.Context, id string) (*model.PenggajianDetailResponse, error)
	Approve(ctx context.Context, id, approverID string) (*model.PenggajianResponse, error)
	BulkApprove(ctx context.Context, req *model.BulkApprovePenggajianRequest, approverID string) error
	MarkPaid(ctx context.Context, id string) (*model.PenggajianResponse, error)
	GetMySalary(ctx context.Context, userID string, bulan, tahun int) (*model.PenggajianDetailResponse, error)
	GetSlipURL(ctx context.Context, id string) (string, error)
}

type penggajianUseCaseImpl struct {
	PenggajianRepository repository.PenggajianRepository
	AbsensiRepository    repository.AbsensiRepository
	AktivitasRepository  repository.AktivitasRepository
	SettingRepository    repository.SettingRepository
	Storage              gStorage.FileStorage
	NotifProducer        messaging.NotificationProducer
	Log                  *logrus.Logger
	Validate             *validator.Validate
}

func NewPenggajianUseCase(
	penggajianRepo repository.PenggajianRepository,
	absensiRepo repository.AbsensiRepository,
	aktivitasRepo repository.AktivitasRepository,
	settingRepo repository.SettingRepository,
	storage gStorage.FileStorage,
	notifProducer messaging.NotificationProducer,
	log *logrus.Logger,
	validate *validator.Validate,
) PenggajianUseCase {
	return &penggajianUseCaseImpl{
		PenggajianRepository: penggajianRepo,
		AbsensiRepository:    absensiRepo,
		AktivitasRepository:  aktivitasRepo,
		SettingRepository:    settingRepo,
		Storage:              storage,
		NotifProducer:        notifProducer,
		Log:                  log,
		Validate:             validate,
	}
}

func (u *penggajianUseCaseImpl) Preview(ctx context.Context, req *model.GeneratePenggajianRequest) ([]model.PenggajianResponse, error) {
	return u.calculate(ctx, req, false)
}

func (u *penggajianUseCaseImpl) Generate(ctx context.Context, req *model.GeneratePenggajianRequest) ([]model.PenggajianResponse, error) {
	return u.calculate(ctx, req, true)
}

func (u *penggajianUseCaseImpl) calculate(ctx context.Context, req *model.GeneratePenggajianRequest, persist bool) ([]model.PenggajianResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}

	from := time.Date(req.PeriodeTahun, time.Month(req.PeriodeBulan), 1, 0, 0, 0, 0, time.Local)
	to := from.AddDate(0, 1, -1)

	absensiRows, err := u.AbsensiRepository.RekapBulanan(ctx, req.KebunID, req.PeriodeBulan, req.PeriodeTahun)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data absensi")
	}

	var resp []model.PenggajianResponse
	for _, row := range absensiRows {
		userID := toString(row["user_id"])
		if len(req.UserIDs) > 0 && !contains(req.UserIDs, userID) {
			continue
		}

		totalHari := toInt(row["total_hadir"])
		totalUpah, _ := u.AktivitasRepository.SumUpahByUserAndPeriod(ctx, userID, from, to)

		p := &entity.Penggajian{
			ID:                 uuid.NewString(),
			UserID:             userID,
			KebunID:            req.KebunID,
			PeriodeBulan:       req.PeriodeBulan,
			PeriodeTahun:       req.PeriodeTahun,
			TotalHariKerja:     totalHari,
			TotalUpahAktivitas: totalUpah,
			TotalTunjangan:     0,
			TotalPotongan:      0,
			GajiBersih:         totalUpah,
			Status:             entity.PenggajianDraft,
		}

		if persist {
			aktivitas, _ := u.AktivitasRepository.FindByUserAndPeriod(ctx, userID, from, to)
			var details []entity.PenggajianDetail
			for _, a := range aktivitas {
				jaName := ""
				if a.JenisAktivitas != nil {
					jaName = a.JenisAktivitas.Nama
				}
				details = append(details, entity.PenggajianDetail{
					ID:             uuid.NewString(),
					PenggajianID:   p.ID,
					AktivitasID:    a.ID,
					Tanggal:        a.Tanggal,
					JenisAktivitas: jaName,
					Jumlah:         a.Jumlah,
					Satuan:         a.Satuan,
					UpahPerSatuan:  a.UpahPerSatuan,
					Total:          a.TotalUpah,
				})
			}
			if err := u.PenggajianRepository.CreateWithDetails(ctx, p, details, nil); err != nil {
				u.Log.WithError(err).Errorf("gagal menyimpan penggajian userID=%s", userID)
				continue
			}
		}

		resp = append(resp, *converter.PenggajianToResponse(p, ""))
	}
	return resp, nil
}

func (u *penggajianUseCaseImpl) FindAll(ctx context.Context, filter entity.PenggajianFilter) ([]model.PenggajianResponse, int64, error) {
	list, total, err := u.PenggajianRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	var resp []model.PenggajianResponse
	for i := range list {
		slipURL, _ := u.Storage.GenerateSignedURL(ctx, list[i].SlipKey, time.Hour)
		resp = append(resp, *converter.PenggajianToResponse(&list[i], slipURL))
	}
	return resp, total, nil
}

func (u *penggajianUseCaseImpl) FindByID(ctx context.Context, id string) (*model.PenggajianDetailResponse, error) {
	p, err := u.PenggajianRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("penggajian tidak ditemukan")
	}
	slipURL, _ := u.Storage.GenerateSignedURL(ctx, p.SlipKey, time.Hour)
	return converter.PenggajianToDetailResponse(p, slipURL), nil
}

func (u *penggajianUseCaseImpl) Approve(ctx context.Context, id, approverID string) (*model.PenggajianResponse, error) {
	p, err := u.PenggajianRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("penggajian tidak ditemukan")
	}
	if p.Status != entity.PenggajianDraft {
		return nil, fmt.Errorf("penggajian tidak dalam status draft")
	}
	now := time.Now()
	p.Status = entity.PenggajianApproved
	p.ApprovedBy = approverID
	p.ApprovedAt = &now
	if err := u.PenggajianRepository.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal menyetujui penggajian")
	}
	go func() {
		payload := messaging.BuildPenggajianApprovedPayload(p.PeriodeBulan, p.PeriodeTahun, id)
		_ = u.NotifProducer.SendToUser(context.Background(), p.UserID, payload)
	}()
	return converter.PenggajianToResponse(p, ""), nil
}

func (u *penggajianUseCaseImpl) BulkApprove(ctx context.Context, req *model.BulkApprovePenggajianRequest, approverID string) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	return u.PenggajianRepository.BulkUpdateStatus(ctx, req.IDs, entity.PenggajianApproved, approverID)
}

func (u *penggajianUseCaseImpl) MarkPaid(ctx context.Context, id string) (*model.PenggajianResponse, error) {
	p, err := u.PenggajianRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("penggajian tidak ditemukan")
	}
	if p.Status != entity.PenggajianApproved {
		return nil, fmt.Errorf("penggajian belum disetujui")
	}
	now := time.Now()
	p.Status = entity.PenggajianPaid
	p.PaidAt = &now
	if err := u.PenggajianRepository.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal menandai penggajian sebagai terbayar")
	}
	go func() {
		payload := messaging.BuildPenggajianPaidPayload(p.PeriodeBulan, p.PeriodeTahun, p.GajiBersih, id)
		_ = u.NotifProducer.SendToUser(context.Background(), p.UserID, payload)
	}()
	return converter.PenggajianToResponse(p, ""), nil
}

func (u *penggajianUseCaseImpl) GetMySalary(ctx context.Context, userID string, bulan, tahun int) (*model.PenggajianDetailResponse, error) {
	p, err := u.PenggajianRepository.FindByUserAndPeriode(ctx, userID, bulan, tahun)
	if err != nil {
		return nil, fmt.Errorf("data penggajian tidak ditemukan untuk periode %02d/%d", bulan, tahun)
	}
	slipURL, _ := u.Storage.GenerateSignedURL(ctx, p.SlipKey, time.Hour)
	return converter.PenggajianToDetailResponse(p, slipURL), nil
}

func (u *penggajianUseCaseImpl) GetSlipURL(ctx context.Context, id string) (string, error) {
	p, err := u.PenggajianRepository.FindByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("penggajian tidak ditemukan")
	}
	if p.SlipKey == "" {
		return "", fmt.Errorf("slip belum tersedia")
	}
	return u.Storage.GenerateSignedURL(ctx, p.SlipKey, time.Hour)
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
