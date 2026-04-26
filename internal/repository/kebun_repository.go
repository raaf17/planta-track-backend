package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type KebunRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Kebun, error)
	FindByKode(ctx context.Context, kode string) (*entity.Kebun, error)
	FindAll(ctx context.Context, filter entity.KebunFilter) ([]entity.Kebun, int64, error)
	Create(ctx context.Context, kebun *entity.Kebun) error
	Update(ctx context.Context, kebun *entity.Kebun) error
	Delete(ctx context.Context, id string) error
}

type kebunRepositoryImpl struct{ DB *gorm.DB }

func NewKebunRepository(db *gorm.DB) KebunRepository {
	return &kebunRepositoryImpl{DB: db}
}

func (r *kebunRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Kebun, error) {
	k := new(entity.Kebun)
	err := withContext(r.DB, ctx).
		Where("id = ? AND deleted_at IS NULL", id).First(k).Error
	return k, err
}

func (r *kebunRepositoryImpl) FindByKode(ctx context.Context, kode string) (*entity.Kebun, error) {
	k := new(entity.Kebun)
	err := withContext(r.DB, ctx).
		Where("kode = ? AND deleted_at IS NULL", kode).First(k).Error
	return k, err
}

func (r *kebunRepositoryImpl) FindAll(ctx context.Context, f entity.KebunFilter) ([]entity.Kebun, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).Where("deleted_at IS NULL")
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("nama ILIKE ? OR kode ILIKE ?", like, like)
	}
	if f.IsActive != nil {
		q = q.Where("is_active = ?", *f.IsActive)
	}
	var total int64
	if err := q.Model(&entity.Kebun{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Kebun
	err := q.Offset(offset(page, limit)).Limit(limit).Order("nama ASC").Find(&list).Error
	return list, total, err
}

func (r *kebunRepositoryImpl) Create(ctx context.Context, k *entity.Kebun) error {
	return withContext(r.DB, ctx).Create(k).Error
}

func (r *kebunRepositoryImpl) Update(ctx context.Context, k *entity.Kebun) error {
	return withContext(r.DB, ctx).Save(k).Error
}

func (r *kebunRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Kebun{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}
