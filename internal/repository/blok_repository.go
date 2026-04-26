package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type BlokRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Blok, error)
	FindByKebunID(ctx context.Context, kebunID string, filter entity.BlokFilter) ([]entity.Blok, int64, error)
	FindAll(ctx context.Context, filter entity.BlokFilter) ([]entity.Blok, int64, error)
	Create(ctx context.Context, blok *entity.Blok) error
	Update(ctx context.Context, blok *entity.Blok) error
	Delete(ctx context.Context, id string) error
}

type blokRepositoryImpl struct{ DB *gorm.DB }

func NewBlokRepository(db *gorm.DB) BlokRepository {
	return &blokRepositoryImpl{DB: db}
}

func (r *blokRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Blok, error) {
	b := new(entity.Blok)
	err := withContext(r.DB, ctx).
		Preload("Kebun").
		Where("id = ? AND deleted_at IS NULL", id).First(b).Error
	return b, err
}

func (r *blokRepositoryImpl) FindByKebunID(ctx context.Context, kebunID string, f entity.BlokFilter) ([]entity.Blok, int64, error) {
	f.KebunID = kebunID
	return r.FindAll(ctx, f)
}

func (r *blokRepositoryImpl) FindAll(ctx context.Context, f entity.BlokFilter) ([]entity.Blok, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).Where("deleted_at IS NULL")
	if f.KebunID != "" {
		q = q.Where("kebun_id = ?", f.KebunID)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("nama ILIKE ? OR kode ILIKE ?", like, like)
	}
	if f.IsActive != nil {
		q = q.Where("is_active = ?", *f.IsActive)
	}
	var total int64
	if err := q.Model(&entity.Blok{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Blok
	err := q.Preload("Kebun").Offset(offset(page, limit)).Limit(limit).
		Order("kode ASC").Find(&list).Error
	return list, total, err
}

func (r *blokRepositoryImpl) Create(ctx context.Context, b *entity.Blok) error {
	return withContext(r.DB, ctx).Create(b).Error
}

func (r *blokRepositoryImpl) Update(ctx context.Context, b *entity.Blok) error {
	return withContext(r.DB, ctx).Save(b).Error
}

func (r *blokRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Blok{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}
