package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type NotificationRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Notification, error)
	FindByUserID(ctx context.Context, userID string, filter entity.NotificationFilter) ([]entity.Notification, int64, error)
	CountUnread(ctx context.Context, userID string) (int64, error)
	Create(ctx context.Context, n *entity.Notification) error
	CreateBulk(ctx context.Context, ns []entity.Notification) error
	MarkRead(ctx context.Context, id, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, id, userID string) error
}

type notificationRepositoryImpl struct{ DB *gorm.DB }

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepositoryImpl{DB: db}
}

func (r *notificationRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Notification, error) {
	n := new(entity.Notification)
	err := withContext(r.DB, ctx).Where("id = ?", id).First(n).Error
	return n, err
}

func (r *notificationRepositoryImpl) FindByUserID(ctx context.Context, userID string, f entity.NotificationFilter) ([]entity.Notification, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).Where("user_id = ?", userID)

	if f.IsRead != nil {
		q = q.Where("is_read = ?", *f.IsRead)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}

	var total int64
	if err := q.Model(&entity.Notification{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Notification
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *notificationRepositoryImpl) CountUnread(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := withContext(r.DB, ctx).
		Model(&entity.Notification{}).
		Where("user_id = ? AND is_read = FALSE", userID).Count(&count).Error
	return count, err
}

func (r *notificationRepositoryImpl) Create(ctx context.Context, n *entity.Notification) error {
	return withContext(r.DB, ctx).Create(n).Error
}

func (r *notificationRepositoryImpl) CreateBulk(ctx context.Context, ns []entity.Notification) error {
	if len(ns) == 0 {
		return nil
	}
	return withContext(r.DB, ctx).CreateInBatches(ns, 50).Error
}

func (r *notificationRepositoryImpl) MarkRead(ctx context.Context, id, userID string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *notificationRepositoryImpl) MarkAllRead(ctx context.Context, userID string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Notification{}).
		Where("user_id = ? AND is_read = FALSE", userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *notificationRepositoryImpl) Delete(ctx context.Context, id, userID string) error {
	return withContext(r.DB, ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&entity.Notification{}).Error
}
