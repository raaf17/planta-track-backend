package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TrackerRepository interface {
	Save(ctx context.Context, g *entity.GPSTracking) error
	SaveBulk(ctx context.Context, items []entity.GPSTracking) error
	FindLatestByUserID(ctx context.Context, userID string) (*entity.GPSTracking, error)
	FindAllLatest(ctx context.Context, kebunID string) ([]entity.GPSTracking, error)
	FindHistory(ctx context.Context, userID string, from, to time.Time, page, limit int) ([]entity.GPSTracking, int64, error)
	FindDailySummary(ctx context.Context, userID string, date time.Time) (*entity.GPSDailySummary, error)
	AggregateDaily(ctx context.Context) error
	SetLiveLocation(ctx context.Context, userID string, g *entity.GPSTracking) error
	GetLiveLocations(ctx context.Context, kebunID string) ([]entity.GPSTracking, error)
}

type trackerRepositoryImpl struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewTrackerRepository(db *gorm.DB, rdb *redis.Client) TrackerRepository {
	return &trackerRepositoryImpl{DB: db, Redis: rdb}
}

func (r *trackerRepositoryImpl) Save(ctx context.Context, g *entity.GPSTracking) error {
	return withContext(r.DB, ctx).Create(g).Error
}

func (r *trackerRepositoryImpl) SaveBulk(ctx context.Context, items []entity.GPSTracking) error {
	return withContext(r.DB, ctx).CreateInBatches(items, 100).Error
}

func (r *trackerRepositoryImpl) FindLatestByUserID(ctx context.Context, userID string) (*entity.GPSTracking, error) {
	g := new(entity.GPSTracking)
	err := withContext(r.DB, ctx).
		Preload("User").
		Where("user_id = ?", userID).
		Order("timestamp DESC").Limit(1).First(g).Error
	return g, err
}

func (r *trackerRepositoryImpl) FindAllLatest(ctx context.Context, kebunID string) ([]entity.GPSTracking, error) {
	var list []entity.GPSTracking
	q := withContext(r.DB, ctx).Raw(`
		SELECT DISTINCT ON (user_id) *
		FROM gps_tracking
		WHERE timestamp > NOW() - INTERVAL '1 hour'
		` + func() string {
		if kebunID != "" {
			return fmt.Sprintf("AND kebun_id = '%s'", kebunID)
		}
		return ""
	}() + `
		ORDER BY user_id, timestamp DESC
	`)
	err := q.Preload("User").Scan(&list).Error
	return list, err
}

func (r *trackerRepositoryImpl) FindHistory(ctx context.Context, userID string, from, to time.Time, page, limit int) ([]entity.GPSTracking, int64, error) {
	page, limit = normalizePage(page, limit)
	q := withContext(r.DB, ctx).
		Where("user_id = ? AND timestamp BETWEEN ? AND ?", userID, from, to)

	var total int64
	if err := q.Model(&entity.GPSTracking{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.GPSTracking
	err := q.Offset(offset(page, limit)).Limit(limit).Order("timestamp ASC").Find(&list).Error
	return list, total, err
}

func (r *trackerRepositoryImpl) FindDailySummary(ctx context.Context, userID string, date time.Time) (*entity.GPSDailySummary, error) {
	s := new(entity.GPSDailySummary)
	err := withContext(r.DB, ctx).
		Where("user_id = ? AND tanggal = ?", userID, date.Format("2006-01-02")).
		First(s).Error
	return s, err
}

func (r *trackerRepositoryImpl) AggregateDaily(ctx context.Context) error {
	return withContext(r.DB, ctx).Exec(`
		INSERT INTO gps_daily_summary (
			id, user_id, tanggal, total_points, first_location_at, last_location_at,
			time_in_area_min, created_at, updated_at
		)
		SELECT
			gen_random_uuid(), user_id,
			(NOW() - INTERVAL '1 day')::DATE AS tanggal,
			COUNT(*) AS total_points,
			MIN(timestamp) AS first_location_at,
			MAX(timestamp) AS last_location_at,
			COUNT(*) FILTER (WHERE is_in_area = TRUE) AS time_in_area_min,
			NOW(), NOW()
		FROM gps_tracking
		WHERE timestamp::DATE = (NOW() - INTERVAL '1 day')::DATE
		GROUP BY user_id
		ON CONFLICT (user_id, tanggal) DO UPDATE
		SET total_points      = EXCLUDED.total_points,
		    first_location_at = EXCLUDED.first_location_at,
		    last_location_at  = EXCLUDED.last_location_at,
		    time_in_area_min  = EXCLUDED.time_in_area_min,
		    updated_at        = NOW()
	`).Error
}

func liveKey(userID string) string { return "live:tracker:" + userID }

func (r *trackerRepositoryImpl) SetLiveLocation(ctx context.Context, userID string, g *entity.GPSTracking) error {
	data, err := json.Marshal(g)
	if err != nil {
		return err
	}
	return r.Redis.Set(ctx, liveKey(userID), data, 5*time.Minute).Err()
}

func (r *trackerRepositoryImpl) GetLiveLocations(ctx context.Context, kebunID string) ([]entity.GPSTracking, error) {
	var cursor uint64
	var keys []string
	for {
		batch, next, err := r.Redis.Scan(ctx, cursor, "live:tracker:*", 100).Result()
		if err != nil {
			return nil, err
		}
		keys = append(keys, batch...)
		cursor = next
		if cursor == 0 {
			break
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	vals, err := r.Redis.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	var list []entity.GPSTracking
	for _, v := range vals {
		if v == nil {
			continue
		}
		var g entity.GPSTracking
		if err := json.Unmarshal([]byte(v.(string)), &g); err == nil {
			if kebunID == "" || g.KebunID == kebunID {
				list = append(list, g)
			}
		}
	}
	return list, nil
}
