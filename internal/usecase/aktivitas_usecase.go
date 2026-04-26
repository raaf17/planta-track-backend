package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type AktivitasUseCase interface {
	Create(ctx context.Context, userID string, req *model.CreateAktivitasRequest) (*model.AktivitasResponse, error)
	Update(ctx context.Context, id, userID string, req *model.UpdateAktivitasRequest) (*model.AktivitasResponse, error)
	Delete(ctx context.Context, id, userID string) error
	FindByID(ctx context.Context, id string) (*model.AktivitasResponse, error)
	FindAll(ctx context.Context, req *model.AktivitasFilter) ([]model.AktivitasResponse, int64, error)
	Approve(ctx context.Context, id, approverID string) (*model.AktivitasResponse, error)
	Reject(ctx context.Context, id, approverID string, req *model.AktivitasApprovalRequest) (*model.AktivitasResponse, error)
	BulkSync(ctx context.Context, userID string, req *model.BulkSyncAktivitasRequest) (int, []string, error)
}

type aktivitasUseCaseImpl struct {
	AktivitasRepository      repository.AktivitasRepository
	JenisAktivitasRepository repository.JenisAktivitasRepository
	NotifProducer            messaging.NotificationProducer
	Log                      *logrus.Logger
	Validate                 *validator.Validate
}

func NewAktivitasUseCase(
	aktivitasRepo repository.AktivitasRepository,
	notifProducer messaging.NotificationProducer,
	log *logrus.Logger,
	validate *validator.Validate,
) AktivitasUseCase {
	return &aktivitasUseCaseImpl{
		AktivitasRepository: aktivitasRepo,
		NotifProducer:       notifProducer,
		Log:                 log,
		Validate:            validate,
	}
}

func (u *aktivitasUseCaseImpl) Create(ctx context.Context, userID string, req *model.CreateAktivitasRequest) (*model.AktivitasResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid")
	}

	a := &entity.Aktivitas{
		ID:               uuid.NewString(),
		UserID:           userID,
		KebunID:          req.KebunID,
		BlokID:           req.BlokID,
		JenisAktivitasID: req.JenisAktivitasID,
		WorkOrderID:      req.WorkOrderID,
		Tanggal:          tanggal,
		Jumlah:           req.Jumlah,
		Keterangan:       req.Keterangan,
		Status:           entity.AktivitasSubmitted,
	}

	var foto []entity.AktivitasFoto
	for i, key := range req.FotoKeys {
		foto = append(foto, entity.AktivitasFoto{
			ID:          uuid.NewString(),
			AktivitasID: a.ID,
			FotoKey:     key,
			Urutan:      i + 1,
		})
	}

	if err := u.AktivitasRepository.CreateWithFoto(ctx, a, foto); err != nil {
		return nil, fmt.Errorf("gagal menyimpan aktivitas")
	}

	go func() {
		_ = u.NotifProducer.SendToRole(context.Background(), "mandor", messaging.NotificationPayload{
			Title: "Laporan Aktivitas Baru",
			Body:  "Ada laporan aktivitas baru yang menunggu persetujuan",
			Type:  "aktivitas_approval",
		})
	}()

	return converter.AktivitasToResponse(a, req.FotoKeys), nil
}

func (u *aktivitasUseCaseImpl) Update(ctx context.Context, id, userID string, req *model.UpdateAktivitasRequest) (*model.AktivitasResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	a, err := u.AktivitasRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("aktivitas tidak ditemukan")
	}
	if a.UserID != userID {
		return nil, fmt.Errorf("tidak memiliki akses untuk mengubah aktivitas ini")
	}
	if a.Status == entity.AktivitasApproved {
		return nil, fmt.Errorf("aktivitas yang sudah disetujui tidak dapat diubah")
	}
	if req.Jumlah > 0 {
		a.Jumlah = req.Jumlah
	}
	if req.Keterangan != "" {
		a.Keterangan = req.Keterangan
	}

	if len(req.FotoKeys) > 0 {
		_ = u.AktivitasRepository.DeleteFoto(ctx, id)
		for i, key := range req.FotoKeys {
			_ = u.AktivitasRepository.AddFoto(ctx, &entity.AktivitasFoto{
				ID:          uuid.NewString(),
				AktivitasID: id,
				FotoKey:     key,
				Urutan:      i + 1,
			})
		}
	}

	if err := u.AktivitasRepository.Update(ctx, a); err != nil {
		return nil, fmt.Errorf("gagal update aktivitas")
	}
	return converter.AktivitasToResponse(a, req.FotoKeys), nil
}

func (u *aktivitasUseCaseImpl) Delete(ctx context.Context, id, userID string) error {
	a, err := u.AktivitasRepository.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("aktivitas tidak ditemukan")
	}
	if a.UserID != userID {
		return fmt.Errorf("tidak memiliki akses")
	}
	if a.Status == entity.AktivitasApproved {
		return fmt.Errorf("aktivitas yang sudah disetujui tidak dapat dihapus")
	}
	return u.AktivitasRepository.Delete(ctx, id)
}

func (u *aktivitasUseCaseImpl) FindByID(ctx context.Context, id string) (*model.AktivitasResponse, error) {
	a, err := u.AktivitasRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("aktivitas tidak ditemukan")
	}
	var fotoKeys []string
	for _, f := range a.Foto {
		fotoKeys = append(fotoKeys, f.FotoKey)
	}
	return converter.AktivitasToResponse(a, fotoKeys), nil
}

func (u *aktivitasUseCaseImpl) FindAll(ctx context.Context, req *model.AktivitasFilter) ([]model.AktivitasResponse, int64, error) {
	filter := entity.AktivitasFilter{
		UserID:           req.UserID,
		KebunID:          req.KebunID,
		JenisAktivitasID: req.JenisAktivitasID,
		Status:           entity.AktivitasStatus(req.Status),
		Page:             req.Page,
		Limit:            req.Limit,
	}
	if req.TanggalFrom != "" {
		t, _ := time.Parse("2006-01-02", req.TanggalFrom)
		filter.TanggalFrom = &t
	}
	if req.TanggalTo != "" {
		t, _ := time.Parse("2006-01-02", req.TanggalTo)
		filter.TanggalTo = &t
	}
	list, total, err := u.AktivitasRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	var resp []model.AktivitasResponse
	for i := range list {
		var keys []string
		for _, f := range list[i].Foto {
			keys = append(keys, f.FotoKey)
		}
		r := converter.AktivitasToResponse(&list[i], keys)
		if r != nil {
			resp = append(resp, *r)
		}
	}
	return resp, total, nil
}

func (u *aktivitasUseCaseImpl) Approve(ctx context.Context, id, approverID string) (*model.AktivitasResponse, error) {
	a, err := u.AktivitasRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("aktivitas tidak ditemukan")
	}
	if a.Status != entity.AktivitasSubmitted {
		return nil, fmt.Errorf("aktivitas tidak dalam status submitted")
	}
	now := time.Now()
	a.Status = entity.AktivitasApproved
	a.ApprovedBy = approverID
	a.ApprovedAt = &now
	if err := u.AktivitasRepository.Update(ctx, a); err != nil {
		return nil, fmt.Errorf("gagal menyetujui aktivitas")
	}
	go func() {
		_ = u.NotifProducer.SendToUser(context.Background(), a.UserID, messaging.NotificationPayload{
			Title:         "Aktivitas Disetujui",
			Body:          "Laporan aktivitas kamu telah disetujui",
			Type:          "aktivitas_approval",
			ReferenceID:   id,
			ReferenceType: "aktivitas",
		})
	}()
	return converter.AktivitasToResponse(a, nil), nil
}

func (u *aktivitasUseCaseImpl) Reject(ctx context.Context, id, approverID string, req *model.AktivitasApprovalRequest) (*model.AktivitasResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	a, err := u.AktivitasRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("aktivitas tidak ditemukan")
	}
	now := time.Now()
	a.Status = entity.AktivitasRejected
	a.ApprovedBy = approverID
	a.ApprovedAt = &now
	a.RejectionReason = req.RejectionReason
	if err := u.AktivitasRepository.Update(ctx, a); err != nil {
		return nil, fmt.Errorf("gagal menolak aktivitas")
	}
	go func() {
		_ = u.NotifProducer.SendToUser(context.Background(), a.UserID, messaging.NotificationPayload{
			Title: "Aktivitas Ditolak", Body: "Laporan aktivitas kamu ditolak: " + req.RejectionReason,
			Type: "aktivitas_approval", ReferenceID: id, ReferenceType: "aktivitas",
		})
	}()
	return converter.AktivitasToResponse(a, nil), nil
}

func (u *aktivitasUseCaseImpl) BulkSync(ctx context.Context, userID string, req *model.BulkSyncAktivitasRequest) (int, []string, error) {
	processed := 0
	var errs []string
	for _, item := range req.Items {
		if _, err := u.Create(ctx, userID, &item); err != nil {
			errs = append(errs, fmt.Sprintf("item tanggal %s: %s", item.Tanggal, err.Error()))
		} else {
			processed++
		}
	}
	return processed, errs, nil
}
