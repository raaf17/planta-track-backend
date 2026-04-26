package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type SyncRepository interface {
	Create(ctx context.Context, s *entity.SyncLog) error
	FindPending(ctx context.Context, userID string, limit int) ([]entity.SyncLog, error)
	UpdateStatus(ctx context.Context, id string, status entity.SyncStatus, errMsg string) error
	CountPending(ctx context.Context, userID string) (map[string]int64, error)
}

type syncRepositoryImpl struct{ DB *gorm.DB }

func NewSyncRepository(db *gorm.DB) SyncRepository {
	return &syncRepositoryImpl{DB: db}
}

func (r *syncRepositoryImpl) Create(ctx context.Context, s *entity.SyncLog) error {
	return withContext(r.DB, ctx).Create(s).Error
}

func (r *syncRepositoryImpl) FindPending(ctx context.Context, userID string, limit int) ([]entity.SyncLog, error) {
	var list []entity.SyncLog
	err := withContext(r.DB, ctx).
		Where("user_id = ? AND status = 'pending'", userID).
		Order("created_at ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *syncRepositoryImpl) UpdateStatus(ctx context.Context, id string, status entity.SyncStatus, errMsg string) error {
	updates := map[string]interface{}{
		"status":        status,
		"attempt_count": gorm.Expr("attempt_count + 1"),
		"updated_at":    gorm.Expr("NOW()"),
	}
	if errMsg != "" {
		updates["error_message"] = errMsg
	}
	if status == entity.SyncSuccess {
		updates["synced_at"] = gorm.Expr("NOW()")
	}
	return withContext(r.DB, ctx).
		Model(&entity.SyncLog{}).Where("id = ?", id).
		Updates(updates).Error
}

func (r *syncRepositoryImpl) CountPending(ctx context.Context, userID string) (map[string]int64, error) {
	type row struct {
		EntityType string
		Count      int64
	}
	var rows []row
	err := withContext(r.DB, ctx).Raw(`
		SELECT entity_type, COUNT(*) AS count
		FROM sync_log
		WHERE user_id = ? AND status = 'pending'
		GROUP BY entity_type
	`, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, rw := range rows {
		m[rw.EntityType] = rw.Count
	}
	return m, nil
}
