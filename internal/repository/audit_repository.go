package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type AuditRepository interface {
	Create(ctx context.Context, a *entity.AuditLog) error
	FindByEntity(ctx context.Context, entityType, entityID string, page, limit int) ([]entity.AuditLog, int64, error)
	FindByUserID(ctx context.Context, userID string, page, limit int) ([]entity.AuditLog, int64, error)
}

type auditRepositoryImpl struct{ DB *gorm.DB }

func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepositoryImpl{DB: db}
}

func (r *auditRepositoryImpl) Create(ctx context.Context, a *entity.AuditLog) error {
	return withContext(r.DB, ctx).Create(a).Error
}

func (r *auditRepositoryImpl) FindByEntity(ctx context.Context, entityType, entityID string, page, limit int) ([]entity.AuditLog, int64, error) {
	page, limit = normalizePage(page, limit)
	q := withContext(r.DB, ctx).
		Where("entity_type = ? AND entity_id = ?::uuid", entityType, entityID)

	var total int64
	if err := q.Model(&entity.AuditLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.AuditLog
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *auditRepositoryImpl) FindByUserID(ctx context.Context, userID string, page, limit int) ([]entity.AuditLog, int64, error) {
	page, limit = normalizePage(page, limit)
	q := withContext(r.DB, ctx).Where("user_id = ?", userID)

	var total int64
	if err := q.Model(&entity.AuditLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.AuditLog
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("created_at DESC").Find(&list).Error
	return list, total, err
}
