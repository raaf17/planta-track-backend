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

type WorkOrderUseCase interface {
	Create(ctx context.Context, createdBy string, req *model.CreateWorkOrderRequest) (*model.WorkOrderResponse, error)
	Update(ctx context.Context, id string, req *model.CreateWorkOrderRequest) (*model.WorkOrderResponse, error)
	FindByID(ctx context.Context, id string) (*model.WorkOrderResponse, error)
	FindAll(ctx context.Context, filter entity.WorkOrderFilter) ([]model.WorkOrderResponse, int64, error)
	Assign(ctx context.Context, id, assignerID string, req *model.AssignWorkOrderRequest) error
	Unassign(ctx context.Context, id, userID string) error
	GetMyTasks(ctx context.Context, userID string, filter entity.WorkOrderFilter) ([]model.WorkOrderResponse, int64, error)
	UpdateProgress(ctx context.Context, id, userID string, req *model.WorkOrderProgressRequest) error
	Complete(ctx context.Context, id string) (*model.WorkOrderResponse, error)
	Cancel(ctx context.Context, id string) (*model.WorkOrderResponse, error)
	SendDeadlineReminders(ctx context.Context) error
}

type workOrderUseCaseImpl struct {
	WorkOrderRepository repository.WorkOrderRepository
	NotifProducer       messaging.NotificationProducer
	Log                 *logrus.Logger
	Validate            *validator.Validate
}

func NewWorkOrderUseCase(woRepo repository.WorkOrderRepository, notifProducer messaging.NotificationProducer, log *logrus.Logger, validate *validator.Validate) WorkOrderUseCase {
	return &workOrderUseCaseImpl{WorkOrderRepository: woRepo, NotifProducer: notifProducer, Log: log, Validate: validate}
}

func (u *workOrderUseCaseImpl) Create(ctx context.Context, createdBy string, req *model.CreateWorkOrderRequest) (*model.WorkOrderResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("format start_date tidak valid")
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("format end_date tidak valid")
	}
	if end.Before(start) {
		return nil, fmt.Errorf("end_date harus setelah start_date")
	}
	kode := "WO-" + time.Now().Format("20060102") + "-" + uuid.NewString()[:6]
	wo := &entity.WorkOrder{
		ID:               uuid.NewString(),
		KebunID:          req.KebunID,
		BlokID:           req.BlokID,
		JenisAktivitasID: req.JenisAktivitasID,
		Kode:             kode,
		Judul:            req.Judul,
		Deskripsi:        req.Deskripsi,
		TargetJumlah:     req.TargetJumlah,
		Satuan:           req.Satuan,
		Status:           entity.WOStatusActive,
		Prioritas:        entity.WorkOrderPriority(req.Prioritas),
		StartDate:        start,
		EndDate:          end,
		CreatedBy:        createdBy,
	}
	if err := u.WorkOrderRepository.Create(ctx, wo); err != nil {
		return nil, fmt.Errorf("gagal membuat work order")
	}
	return converter.WorkOrderToResponse(wo, 0), nil
}

func (u *workOrderUseCaseImpl) Update(ctx context.Context, id string, req *model.CreateWorkOrderRequest) (*model.WorkOrderResponse, error) {
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("work order tidak ditemukan")
	}
	if req.Judul != "" {
		wo.Judul = req.Judul
	}
	if req.Deskripsi != "" {
		wo.Deskripsi = req.Deskripsi
	}
	if req.Prioritas != "" {
		wo.Prioritas = entity.WorkOrderPriority(req.Prioritas)
	}
	if req.EndDate != "" {
		if end, err := time.Parse("2006-01-02", req.EndDate); err == nil {
			wo.EndDate = end
		}
	}
	if err := u.WorkOrderRepository.Update(ctx, wo); err != nil {
		return nil, fmt.Errorf("gagal update work order")
	}
	realisasi, _ := u.WorkOrderRepository.SumRealisasi(ctx, id)
	return converter.WorkOrderToResponse(wo, realisasi), nil
}

func (u *workOrderUseCaseImpl) FindByID(ctx context.Context, id string) (*model.WorkOrderResponse, error) {
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("work order tidak ditemukan")
	}
	realisasi, _ := u.WorkOrderRepository.SumRealisasi(ctx, id)
	return converter.WorkOrderToResponse(wo, realisasi), nil
}

func (u *workOrderUseCaseImpl) FindAll(ctx context.Context, filter entity.WorkOrderFilter) ([]model.WorkOrderResponse, int64, error) {
	list, total, err := u.WorkOrderRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	var resp []model.WorkOrderResponse
	for i := range list {
		realisasi, _ := u.WorkOrderRepository.SumRealisasi(ctx, list[i].ID)
		r := converter.WorkOrderToResponse(&list[i], realisasi)
		resp = append(resp, *r)
	}
	return resp, total, nil
}

func (u *workOrderUseCaseImpl) Assign(ctx context.Context, id, assignerID string, req *model.AssignWorkOrderRequest) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("work order tidak ditemukan")
	}
	var assignments []entity.WorkOrderAssignment
	for _, uid := range req.UserIDs {
		assignments = append(assignments, entity.WorkOrderAssignment{
			ID:          uuid.NewString(),
			WorkOrderID: id,
			UserID:      uid,
			AssignedBy:  assignerID,
		})
	}
	if err := u.WorkOrderRepository.AssignUsers(ctx, id, assignments); err != nil {
		return fmt.Errorf("gagal assign user ke work order")
	}
	go func() {
		payload := messaging.BuildWOAssignedPayload(wo.Kode, wo.Judul, wo.ID)
		_ = u.NotifProducer.SendToUsers(context.Background(), req.UserIDs, payload)
	}()
	return nil
}

func (u *workOrderUseCaseImpl) Unassign(ctx context.Context, id, userID string) error {
	return u.WorkOrderRepository.UnassignUser(ctx, id, userID)
}

func (u *workOrderUseCaseImpl) GetMyTasks(ctx context.Context, userID string, filter entity.WorkOrderFilter) ([]model.WorkOrderResponse, int64, error) {
	list, total, err := u.WorkOrderRepository.FindByUserID(ctx, userID, filter)
	if err != nil {
		return nil, 0, err
	}
	var resp []model.WorkOrderResponse
	for i := range list {
		realisasi, _ := u.WorkOrderRepository.SumRealisasi(ctx, list[i].ID)
		resp = append(resp, *converter.WorkOrderToResponse(&list[i], realisasi))
	}
	return resp, total, nil
}

func (u *workOrderUseCaseImpl) UpdateProgress(ctx context.Context, id, userID string, req *model.WorkOrderProgressRequest) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("work order tidak ditemukan")
	}
	if wo.Status != entity.WOStatusActive && wo.Status != entity.WOStatusInProgress {
		return fmt.Errorf("work order tidak dalam status aktif")
	}
	p := &entity.WorkOrderProgress{
		ID:            uuid.NewString(),
		WorkOrderID:   id,
		UserID:        userID,
		JumlahSelesai: req.JumlahSelesai,
		Catatan:       req.Catatan,
		FotoKey:       req.FotoKey,
		ReportedAt:    time.Now(),
	}
	if err := u.WorkOrderRepository.AddProgress(ctx, p); err != nil {
		return fmt.Errorf("gagal menyimpan progress")
	}

	if wo.Status == entity.WOStatusActive {
		wo.Status = entity.WOStatusInProgress
		_ = u.WorkOrderRepository.Update(ctx, wo)
	}
	return nil
}

func (u *workOrderUseCaseImpl) Complete(ctx context.Context, id string) (*model.WorkOrderResponse, error) {
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("work order tidak ditemukan")
	}
	wo.Status = entity.WOStatusCompleted
	if err := u.WorkOrderRepository.Update(ctx, wo); err != nil {
		return nil, fmt.Errorf("gagal menyelesaikan work order")
	}
	realisasi, _ := u.WorkOrderRepository.SumRealisasi(ctx, id)
	return converter.WorkOrderToResponse(wo, realisasi), nil
}

func (u *workOrderUseCaseImpl) Cancel(ctx context.Context, id string) (*model.WorkOrderResponse, error) {
	wo, err := u.WorkOrderRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("work order tidak ditemukan")
	}
	wo.Status = entity.WOStatusCancelled
	if err := u.WorkOrderRepository.Update(ctx, wo); err != nil {
		return nil, fmt.Errorf("gagal membatalkan work order")
	}
	return converter.WorkOrderToResponse(wo, 0), nil
}

func (u *workOrderUseCaseImpl) SendDeadlineReminders(ctx context.Context) error {
	wos, err := u.WorkOrderRepository.FindDeadlineApproaching(ctx, 3)
	if err != nil {
		return err
	}
	for _, wo := range wos {
		deadline := wo.EndDate.Format("02 Jan 2006")
		payload := messaging.BuildWOReminderPayload(wo.Kode, wo.Judul, wo.ID, deadline)
		var userIDs []string
		for _, a := range wo.Assignments {
			userIDs = append(userIDs, a.UserID)
		}
		if len(userIDs) > 0 {
			_ = u.NotifProducer.SendToUsers(ctx, userIDs, payload)
		}
	}
	return nil
}
