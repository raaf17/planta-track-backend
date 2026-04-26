package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	"github.com/raaf17/planta-track-backend/internal/gateway/realtime"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type TrackerUseCase interface {
	SaveLocation(ctx context.Context, userID string, req *model.LocationRequest) error
	SaveBulkLocations(ctx context.Context, userID string, req *model.BulkLocationRequest) error
	GetLive(ctx context.Context, kebunID string) ([]model.LiveTrackerResponse, error)
	GetHistory(ctx context.Context, userID, dateStr string, page, limit int) (*model.TrackerHistoryResponse, error)
	CheckGeofence(ctx context.Context, req *model.GeofenceCheckRequest) (*model.GeofenceCheckResponse, error)
}

type trackerUseCaseImpl struct {
	TrackerRepository repository.TrackerRepository
	PetaRepository    repository.PetaRepository
	NotifProducer     messaging.NotificationProducer
	Hub               realtime.TrackerHub
	Log               *logrus.Logger
}

func NewTrackerUseCase(
	trackerRepo repository.TrackerRepository,
	petaRepo repository.PetaRepository,
	notifProducer messaging.NotificationProducer,
	hub realtime.TrackerHub,
	log *logrus.Logger,
) TrackerUseCase {
	return &trackerUseCaseImpl{
		TrackerRepository: trackerRepo,
		PetaRepository:    petaRepo,
		NotifProducer:     notifProducer,
		Hub:               hub,
		Log:               log,
	}
}

func (u *trackerUseCaseImpl) SaveLocation(ctx context.Context, userID string, req *model.LocationRequest) error {
	ts := time.Now()
	if req.Timestamp != "" {
		if parsed, err := time.Parse(time.RFC3339, req.Timestamp); err == nil {
			ts = parsed
		}
	}

	g := &entity.GPSTracking{
		ID:        uuid.NewString(),
		UserID:    userID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Accuracy:  req.Accuracy,
		Altitude:  req.Altitude,
		Speed:     req.Speed,
		Bearing:   req.Bearing,
		Battery:   req.Battery,
		Timestamp: ts,
		CreatedAt: time.Now(),
	}

	petas, _ := u.PetaRepository.FindAllKebun(ctx)
	for _, peta := range petas {
		inArea, _, err := u.PetaRepository.IsPointInKebun(ctx, peta.KebunID, req.Latitude, req.Longitude)
		if err == nil && inArea {
			g.IsInArea = true
			g.KebunID = peta.KebunID
			break
		}
	}

	if err := u.TrackerRepository.Save(ctx, g); err != nil {
		return fmt.Errorf("gagal menyimpan lokasi")
	}

	_ = u.TrackerRepository.SetLiveLocation(ctx, userID, g)

	u.Hub.Broadcast(realtime.TrackerMessage{
		UserID:    userID,
		Lat:       g.Latitude,
		Lng:       g.Longitude,
		Accuracy:  g.Accuracy,
		Battery:   g.Battery,
		Timestamp: g.Timestamp,
		IsInArea:  g.IsInArea,
		KebunID:   g.KebunID,
	})

	return nil
}

func (u *trackerUseCaseImpl) SaveBulkLocations(ctx context.Context, userID string, req *model.BulkLocationRequest) error {
	items := make([]entity.GPSTracking, 0, len(req.Items))
	for _, r := range req.Items {
		ts := time.Now()
		if r.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, r.Timestamp); err == nil {
				ts = parsed
			}
		}
		items = append(items, entity.GPSTracking{
			ID:        uuid.NewString(),
			UserID:    userID,
			Latitude:  r.Latitude,
			Longitude: r.Longitude,
			Accuracy:  r.Accuracy,
			Altitude:  r.Altitude,
			Speed:     r.Speed,
			Bearing:   r.Bearing,
			Battery:   r.Battery,
			Timestamp: ts,
			CreatedAt: time.Now(),
		})
	}
	if err := u.TrackerRepository.SaveBulk(ctx, items); err != nil {
		return fmt.Errorf("gagal menyimpan bulk lokasi")
	}

	if len(items) > 0 {
		last := items[len(items)-1]
		_ = u.TrackerRepository.SetLiveLocation(ctx, userID, &last)
	}
	return nil
}

func (u *trackerUseCaseImpl) GetLive(ctx context.Context, kebunID string) ([]model.LiveTrackerResponse, error) {
	cached, err := u.TrackerRepository.GetLiveLocations(ctx, kebunID)
	if err == nil && len(cached) > 0 {
		var resp []model.LiveTrackerResponse
		for i := range cached {
			r := converter.GPSToLiveResponse(&cached[i], "")
			if r != nil {
				resp = append(resp, *r)
			}
		}
		return resp, nil
	}

	list, err := u.TrackerRepository.FindAllLatest(ctx, kebunID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data live tracker")
	}
	var resp []model.LiveTrackerResponse
	for i := range list {
		r := converter.GPSToLiveResponse(&list[i], "")
		if r != nil {
			resp = append(resp, *r)
		}
	}
	return resp, nil
}

func (u *trackerUseCaseImpl) GetHistory(ctx context.Context, userID, dateStr string, page, limit int) (*model.TrackerHistoryResponse, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}
	from := date
	to := date.Add(24*time.Hour - time.Second)

	points, _, err := u.TrackerRepository.FindHistory(ctx, userID, from, to, page, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil riwayat lokasi")
	}

	summary, _ := u.TrackerRepository.FindDailySummary(ctx, userID, date)

	var trackPoints []model.TrackPoint
	for _, p := range points {
		trackPoints = append(trackPoints, model.TrackPoint{
			Lat:       p.Latitude,
			Lng:       p.Longitude,
			Accuracy:  p.Accuracy,
			Battery:   p.Battery,
			IsInArea:  p.IsInArea,
			Timestamp: p.Timestamp,
		})
	}

	resp := &model.TrackerHistoryResponse{
		UserID: userID,
		Date:   dateStr,
		Points: trackPoints,
	}
	if summary != nil {
		resp.Summary = model.TrackerDailySummary{
			TotalDistanceM:   summary.TotalDistanceM,
			TotalDurationMin: summary.TotalDurationMin,
			TimeInAreaMin:    summary.TimeInAreaMin,
			TotalPoints:      summary.TotalPoints,
		}
	}
	return resp, nil
}

func (u *trackerUseCaseImpl) CheckGeofence(ctx context.Context, req *model.GeofenceCheckRequest) (*model.GeofenceCheckResponse, error) {
	if err := validateGeofenceReq(req); err != nil {
		return nil, err
	}
	isInArea, distance, err := u.PetaRepository.IsPointInKebun(ctx, req.KebunID, req.Latitude, req.Longitude)
	if err != nil {
		return nil, fmt.Errorf("gagal memeriksa geofence")
	}
	peta, _ := u.PetaRepository.FindKebunByKebunID(ctx, req.KebunID)
	kebunNama := ""
	if peta != nil && peta.Kebun != nil {
		kebunNama = peta.Kebun.Nama
	}
	return &model.GeofenceCheckResponse{
		IsInArea:  isInArea,
		Distance:  distance,
		KebunID:   req.KebunID,
		KebunNama: kebunNama,
	}, nil
}

func validateGeofenceReq(req *model.GeofenceCheckRequest) error {
	if req.KebunID == "" {
		return fmt.Errorf("kebun_id wajib diisi")
	}
	if req.Latitude < -90 || req.Latitude > 90 {
		return fmt.Errorf("latitude tidak valid")
	}
	if req.Longitude < -180 || req.Longitude > 180 {
		return fmt.Errorf("longitude tidak valid")
	}
	return nil
}
