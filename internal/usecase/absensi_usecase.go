package usecase

import (
	"context"
	"fmt"
	"strconv"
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

type AbsensiUseCase interface {
	CheckIn(ctx context.Context, userID string, req *model.CheckInRequest) (*model.AbsensiResponse, error)
	CheckOut(ctx context.Context, userID string, req *model.CheckOutRequest) (*model.AbsensiResponse, error)
	GetToday(ctx context.Context, userID string) (*model.AbsensiResponse, error)
	GetHistory(ctx context.Context, req *model.AbsensiFilter) ([]model.AbsensiResponse, int64, error)
	Approve(ctx context.Context, id, approverID string) (*model.AbsensiResponse, error)
	Reject(ctx context.Context, id, approverID string, req *model.AbsensiApprovalRequest) (*model.AbsensiResponse, error)
	RekapBulanan(ctx context.Context, kebunID string, bulan, tahun int) ([]model.RekapBulananResponse, error)
}

type absensiUseCaseImpl struct {
	AbsensiRepository repository.AbsensiRepository
	PetaRepository    repository.PetaRepository
	NotifProducer     messaging.NotificationProducer
	Storage           gStorage.FileStorage
	Log               *logrus.Logger
	Validate          *validator.Validate
}

func NewAbsensiUseCase(
	absensiRepo repository.AbsensiRepository,
	petaRepo repository.PetaRepository,
	notifProducer messaging.NotificationProducer,
	storage gStorage.FileStorage,
	log *logrus.Logger,
	validate *validator.Validate,
) AbsensiUseCase {
	return &absensiUseCaseImpl{
		AbsensiRepository: absensiRepo,
		PetaRepository:    petaRepo,
		NotifProducer:     notifProducer,
		Storage:           storage,
		Log:               log,
		Validate:          validate,
	}
}

func (u *absensiUseCaseImpl) CheckIn(ctx context.Context, userID string, req *model.CheckInRequest) (*model.AbsensiResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}

	today := time.Now().Truncate(24 * time.Hour)

	existing, err := u.AbsensiRepository.FindByUserAndDate(ctx, userID, today)
	if err == nil && existing.CheckinAt != nil {
		return nil, fmt.Errorf("kamu sudah melakukan check-in hari ini")
	}

	isInArea, _, _ := u.PetaRepository.IsPointInKebun(ctx, req.KebunID, req.Latitude, req.Longitude)

	now := time.Now()
	var absensi *entity.Absensi

	if existing != nil {
		existing.CheckinAt = &now
		existing.CheckinLat = req.Latitude
		existing.CheckinLng = req.Longitude
		existing.CheckinAccuracy = req.Accuracy
		existing.CheckinFotoKey = req.FotoKey
		existing.CheckinIsInArea = isInArea
		existing.CheckinKeterangan = req.Keterangan
		existing.Status = entity.AbsensiStatusHadir
		if err := u.AbsensiRepository.Update(ctx, existing); err != nil {
			return nil, fmt.Errorf("gagal menyimpan check-in")
		}
		absensi = existing
	} else {
		absensi = &entity.Absensi{
			ID:                uuid.NewString(),
			UserID:            userID,
			KebunID:           req.KebunID,
			BlokID:            req.BlokID,
			Tanggal:           today,
			Status:            entity.AbsensiStatusHadir,
			ApprovalStatus:    entity.AbsensiApprovalPending,
			CheckinAt:         &now,
			CheckinLat:        req.Latitude,
			CheckinLng:        req.Longitude,
			CheckinAccuracy:   req.Accuracy,
			CheckinFotoKey:    req.FotoKey,
			CheckinIsInArea:   isInArea,
			CheckinKeterangan: req.Keterangan,
		}
		if err := u.AbsensiRepository.Create(ctx, absensi); err != nil {
			return nil, fmt.Errorf("gagal menyimpan check-in")
		}
	}

	go func() {
		payload := messaging.BuildAbsensiCheckInPayload("", "", absensi.ID)
		_ = u.NotifProducer.SendToRole(context.Background(), "mandor", payload)
	}()

	checkinURL, _ := u.signURL(ctx, absensi.CheckinFotoKey)
	return converter.AbsensiToResponse(absensi, checkinURL, ""), nil
}

func (u *absensiUseCaseImpl) CheckOut(ctx context.Context, userID string, req *model.CheckOutRequest) (*model.AbsensiResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}

	absensi, err := u.AbsensiRepository.FindToday(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("belum melakukan check-in hari ini")
	}
	if absensi.CheckoutAt != nil {
		return nil, fmt.Errorf("kamu sudah melakukan check-out hari ini")
	}

	isInArea, _, _ := u.PetaRepository.IsPointInKebun(ctx, absensi.KebunID, req.Latitude, req.Longitude)

	now := time.Now()
	absensi.CheckoutAt = &now
	absensi.CheckoutLat = req.Latitude
	absensi.CheckoutLng = req.Longitude
	absensi.CheckoutAccuracy = req.Accuracy
	absensi.CheckoutFotoKey = req.FotoKey
	absensi.CheckoutIsInArea = isInArea
	absensi.CheckoutKeterangan = req.Keterangan

	if absensi.CheckinAt != nil {
		dur := now.Sub(*absensi.CheckinAt)
		absensi.DurasiKerjaMenit = int(dur.Minutes())
		normalMenit := 8 * 60
		if absensi.DurasiKerjaMenit > normalMenit {
			absensi.OvertimeMenit = absensi.DurasiKerjaMenit - normalMenit
		}
	}

	if err := u.AbsensiRepository.Update(ctx, absensi); err != nil {
		return nil, fmt.Errorf("gagal menyimpan check-out")
	}

	go func() {
		payload := messaging.BuildAbsensiCheckOutPayload("", "", absensi.ID)
		_ = u.NotifProducer.SendToRole(context.Background(), "mandor", payload)
	}()

	checkinURL, _ := u.signURL(ctx, absensi.CheckinFotoKey)
	checkoutURL, _ := u.signURL(ctx, absensi.CheckoutFotoKey)
	return converter.AbsensiToResponse(absensi, checkinURL, checkoutURL), nil
}

func (u *absensiUseCaseImpl) GetToday(ctx context.Context, userID string) (*model.AbsensiResponse, error) {
	absensi, err := u.AbsensiRepository.FindToday(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("belum ada data absensi hari ini")
	}
	checkinURL, _ := u.signURL(ctx, absensi.CheckinFotoKey)
	checkoutURL, _ := u.signURL(ctx, absensi.CheckoutFotoKey)
	return converter.AbsensiToResponse(absensi, checkinURL, checkoutURL), nil
}

func (u *absensiUseCaseImpl) GetHistory(ctx context.Context, req *model.AbsensiFilter) ([]model.AbsensiResponse, int64, error) {
	filter := entity.AbsensiFilter{
		UserID:         req.UserID,
		KebunID:        req.KebunID,
		Status:         entity.AbsensiStatus(req.Status),
		ApprovalStatus: entity.AbsensiApprovalStatus(req.ApprovalStatus),
		Page:           req.Page,
		Limit:          req.Limit,
	}
	if req.TanggalFrom != "" {
		t, _ := time.Parse("2006-01-02", req.TanggalFrom)
		filter.TanggalFrom = &t
	}
	if req.TanggalTo != "" {
		t, _ := time.Parse("2006-01-02", req.TanggalTo)
		filter.TanggalTo = &t
	}

	list, total, err := u.AbsensiRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	var resp []model.AbsensiResponse
	for i := range list {
		checkinURL, _ := u.signURL(ctx, list[i].CheckinFotoKey)
		checkoutURL, _ := u.signURL(ctx, list[i].CheckoutFotoKey)
		r := converter.AbsensiToResponse(&list[i], checkinURL, checkoutURL)
		if r != nil {
			resp = append(resp, *r)
		}
	}
	return resp, total, nil
}

func (u *absensiUseCaseImpl) Approve(ctx context.Context, id, approverID string) (*model.AbsensiResponse, error) {
	absensi, err := u.AbsensiRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("absensi tidak ditemukan")
	}
	if absensi.ApprovalStatus != entity.AbsensiApprovalPending {
		return nil, fmt.Errorf("absensi sudah diproses sebelumnya")
	}

	now := time.Now()
	absensi.ApprovalStatus = entity.AbsensiApprovalApproved
	absensi.ApprovedBy = approverID
	absensi.ApprovedAt = &now

	if err := u.AbsensiRepository.Update(ctx, absensi); err != nil {
		return nil, fmt.Errorf("gagal menyetujui absensi")
	}

	go func() {
		payload := messaging.BuildAbsensiApprovalPayload("approved", id)
		_ = u.NotifProducer.SendToUser(context.Background(), absensi.UserID, payload)
	}()

	checkinURL, _ := u.signURL(ctx, absensi.CheckinFotoKey)
	checkoutURL, _ := u.signURL(ctx, absensi.CheckoutFotoKey)
	return converter.AbsensiToResponse(absensi, checkinURL, checkoutURL), nil
}

func (u *absensiUseCaseImpl) Reject(ctx context.Context, id, approverID string, req *model.AbsensiApprovalRequest) (*model.AbsensiResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	absensi, err := u.AbsensiRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("absensi tidak ditemukan")
	}
	if absensi.ApprovalStatus != entity.AbsensiApprovalPending {
		return nil, fmt.Errorf("absensi sudah diproses sebelumnya")
	}

	now := time.Now()
	absensi.ApprovalStatus = entity.AbsensiApprovalRejected
	absensi.ApprovedBy = approverID
	absensi.ApprovedAt = &now
	absensi.RejectionReason = req.RejectionReason

	if err := u.AbsensiRepository.Update(ctx, absensi); err != nil {
		return nil, fmt.Errorf("gagal menolak absensi")
	}

	go func() {
		payload := messaging.BuildAbsensiApprovalPayload("rejected", id)
		_ = u.NotifProducer.SendToUser(context.Background(), absensi.UserID, payload)
	}()

	checkinURL, _ := u.signURL(ctx, absensi.CheckinFotoKey)
	checkoutURL, _ := u.signURL(ctx, absensi.CheckoutFotoKey)
	return converter.AbsensiToResponse(absensi, checkinURL, checkoutURL), nil
}

func (u *absensiUseCaseImpl) RekapBulanan(ctx context.Context, kebunID string, bulan, tahun int) ([]model.RekapBulananResponse, error) {
	rows, err := u.AbsensiRepository.RekapBulanan(ctx, kebunID, bulan, tahun)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil rekap bulanan")
	}
	var resp []model.RekapBulananResponse
	for _, row := range rows {
		resp = append(resp, model.RekapBulananResponse{
			UserID:            toString(row["user_id"]),
			UserName:          toString(row["user_name"]),
			Bulan:             bulan,
			Tahun:             tahun,
			TotalHadir:        toInt(row["total_hadir"]),
			TotalIzin:         toInt(row["total_izin"]),
			TotalSakit:        toInt(row["total_sakit"]),
			TotalAlpha:        toInt(row["total_alpha"]),
			TotalLibur:        toInt(row["total_libur"]),
			TotalHariKerja:    toInt(row["total_hari_kerja"]),
			RataOvertimeMenit: toFloat(row["rata_overtime_menit"]),
		})
	}
	return resp, nil
}

func (u *absensiUseCaseImpl) signURL(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	return u.Storage.GenerateSignedURL(ctx, key, time.Hour)
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
func toInt(v interface{}) int {
	if v == nil {
		return 0
	}
	n, _ := strconv.Atoi(fmt.Sprintf("%v", v))
	return n
}
func toFloat(v interface{}) float64 {
	if v == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(fmt.Sprintf("%v", v), 64)
	return f
}
