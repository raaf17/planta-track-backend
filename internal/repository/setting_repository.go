package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type SettingRepository interface {
	FindAll(ctx context.Context) ([]entity.Setting, error)
	FindByKey(ctx context.Context, key string) (*entity.Setting, error)
	FindByGroup(ctx context.Context, group string) ([]entity.Setting, error)
	FindPublic(ctx context.Context) ([]entity.Setting, error)
	Upsert(ctx context.Context, key, value, updatedBy string) error
	BulkUpsert(ctx context.Context, items []entity.Setting) error
}

type settingRepositoryImpl struct{ DB *gorm.DB }

func NewSettingRepository(db *gorm.DB) SettingRepository {
	return &settingRepositoryImpl{DB: db}
}

func (r *settingRepositoryImpl) FindAll(ctx context.Context) ([]entity.Setting, error) {
	var list []entity.Setting
	err := withContext(r.DB, ctx).Order("group_name, key").Find(&list).Error
	return list, err
}

func (r *settingRepositoryImpl) FindByKey(ctx context.Context, key string) (*entity.Setting, error) {
	s := new(entity.Setting)
	err := withContext(r.DB, ctx).Where("key = ?", key).First(s).Error
	return s, err
}

func (r *settingRepositoryImpl) FindByGroup(ctx context.Context, group string) ([]entity.Setting, error) {
	var list []entity.Setting
	err := withContext(r.DB, ctx).Where("group_name = ?", group).Order("key").Find(&list).Error
	return list, err
}

func (r *settingRepositoryImpl) FindPublic(ctx context.Context) ([]entity.Setting, error) {
	var list []entity.Setting
	err := withContext(r.DB, ctx).Where("is_public = TRUE").Order("key").Find(&list).Error
	return list, err
}

func (r *settingRepositoryImpl) Upsert(ctx context.Context, key, value, updatedBy string) error {
	return withContext(r.DB, ctx).
		Exec(`UPDATE system_settings SET value = ?, updated_by = ?::uuid, updated_at = NOW() WHERE key = ?`,
			value, updatedBy, key).Error
}

func (r *settingRepositoryImpl) BulkUpsert(ctx context.Context, items []entity.Setting) error {
	return withContext(r.DB, ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if err := tx.Exec(
				`UPDATE system_settings SET value = ?, updated_by = ?::uuid, updated_at = NOW() WHERE key = ?`,
				item.Value, item.UpdatedBy, item.Key,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
