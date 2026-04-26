package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type JenisAktivitasRepository interface {
	FindByID(ctx context.Context, id string) (*entity.JenisAktivitas, error)
	FindByKode(ctx context.Context, kode string) (*entity.JenisAktivitas, error)
	FindAll(ctx context.Context, filter entity.JenisAktivitasFilter) ([]entity.JenisAktivitas, int64, error)
	Create(ctx context.Context, ja *entity.JenisAktivitas) error
	Update(ctx context.Context, ja *entity.JenisAktivitas) error
	Delete(ctx context.Context, id string) error
}

type jenisAktivitasRepositoryImpl struct{ DB *gorm.DB }

func NewJenisAktivitasRepository(db *gorm.DB) JenisAktivitasRepository {
	return &jenisAktivitasRepositoryImpl{DB: db}
}

func (r *jenisAktivitasRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.JenisAktivitas, error) {
	ja := new(entity.JenisAktivitas)
	err := withContext(r.DB, ctx).Where("id = ? AND deleted_at IS NULL", id).First(ja).Error
	return ja, err
}

func (r *jenisAktivitasRepositoryImpl) FindByKode(ctx context.Context, kode string) (*entity.JenisAktivitas, error) {
	ja := new(entity.JenisAktivitas)
	err := withContext(r.DB, ctx).Where("kode = ? AND deleted_at IS NULL", kode).First(ja).Error
	return ja, err
}

func (r *jenisAktivitasRepositoryImpl) FindAll(ctx context.Context, f entity.JenisAktivitasFilter) ([]entity.JenisAktivitas, int64, error) {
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
	if err := q.Model(&entity.JenisAktivitas{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.JenisAktivitas
	err := q.Offset(offset(page, limit)).Limit(limit).Order("nama ASC").Find(&list).Error
	return list, total, err
}

func (r *jenisAktivitasRepositoryImpl) Create(ctx context.Context, ja *entity.JenisAktivitas) error {
	return withContext(r.DB, ctx).Create(ja).Error
}

func (r *jenisAktivitasRepositoryImpl) Update(ctx context.Context, ja *entity.JenisAktivitas) error {
	return withContext(r.DB, ctx).Save(ja).Error
}

func (r *jenisAktivitasRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.JenisAktivitas{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}
