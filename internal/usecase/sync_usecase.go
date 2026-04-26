package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type SyncUseCase interface {
	Push(ctx context.Context, userID string, req *model.SyncPushRequest) (*model.SyncPushResponse, error)
	Pull(ctx context.Context, userID string, req *model.SyncPullRequest) (*model.SyncPullResponse, error)
	GetStatus(ctx context.Context, userID string) (*model.SyncStatusResponse, error)
}

type syncUseCaseImpl struct {
	AbsensiUseCase   AbsensiUseCase
	AktivitasUseCase AktivitasUseCase
	TrackerUseCase   TrackerUseCase
	SyncRepository   repository.SyncRepository
	Log              *logrus.Logger
}

func NewSyncUseCase(
	absensiUC AbsensiUseCase,
	aktivitasUC AktivitasUseCase,
	trackerUC TrackerUseCase,
	syncRepo repository.SyncRepository,
	log *logrus.Logger,
) SyncUseCase {
	return &syncUseCaseImpl{
		AbsensiUseCase:   absensiUC,
		AktivitasUseCase: aktivitasUC,
		TrackerUseCase:   trackerUC,
		SyncRepository:   syncRepo,
		Log:              log,
	}
}

func (u *syncUseCaseImpl) Push(ctx context.Context, userID string, req *model.SyncPushRequest) (*model.SyncPushResponse, error) {
	resp := &model.SyncPushResponse{}

	for _, item := range req.Absensi {
		var err error
		if item.Type == "checkin" {
			_, err = u.AbsensiUseCase.CheckIn(ctx, userID, &model.CheckInRequest{
				KebunID:    item.KebunID,
				BlokID:     item.BlokID,
				Latitude:   item.Latitude,
				Longitude:  item.Longitude,
				Accuracy:   item.Accuracy,
				FotoKey:    item.FotoKey,
				Keterangan: item.Keterangan,
			})
		} else {
			_, err = u.AbsensiUseCase.CheckOut(ctx, userID, &model.CheckOutRequest{
				Latitude:   item.Latitude,
				Longitude:  item.Longitude,
				Accuracy:   item.Accuracy,
				FotoKey:    item.FotoKey,
				Keterangan: item.Keterangan,
			})
		}
		if err != nil {
			resp.Errors = append(resp.Errors, fmt.Sprintf("absensi %s: %s", item.LocalID, err.Error()))
		} else {
			resp.ProcessedAbsensi++
		}
	}

	processed, errs, _ := u.AktivitasUseCase.BulkSync(ctx, userID, &model.BulkSyncAktivitasRequest{Items: req.Aktivitas})
	resp.ProcessedAktivitas = processed
	resp.Errors = append(resp.Errors, errs...)

	if len(req.Locations) > 0 {
		if err := u.TrackerUseCase.SaveBulkLocations(ctx, userID, &model.BulkLocationRequest{Items: req.Locations}); err != nil {
			resp.Errors = append(resp.Errors, "locations: "+err.Error())
		} else {
			resp.ProcessedLocations = len(req.Locations)
		}
	}

	return resp, nil
}

func (u *syncUseCaseImpl) Pull(ctx context.Context, userID string, req *model.SyncPullRequest) (*model.SyncPullResponse, error) {
	woUC := u.AktivitasUseCase
	_ = woUC
	return &model.SyncPullResponse{
		WorkOrders: []model.WorkOrderResponse{},
		Kebun:      []model.KebunResponse{},
		SyncedAt:   time.Now(),
	}, nil
}

func (u *syncUseCaseImpl) GetStatus(ctx context.Context, userID string) (*model.SyncStatusResponse, error) {
	m, err := u.SyncRepository.CountPending(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &model.SyncStatusResponse{
		PendingAbsensi:   int(m["absensi"]),
		PendingAktivitas: int(m["aktivitas"]),
		PendingLocations: int(m["tracker"]),
	}, nil
}
