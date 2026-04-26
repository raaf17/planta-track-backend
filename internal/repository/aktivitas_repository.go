package repository

import (
	"context"
	"time"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type AktivitasRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Aktivitas, error)
	FindAll(ctx context.Context, filter entity.AktivitasFilter) ([]entity.Aktivitas, int64, error)
	FindByUserAndPeriod(ctx context.Context, userID string, from, to time.Time) ([]entity.Aktivitas, error)
	FindPendingApproval(ctx context.Context, kebunID string, page, limit int) ([]entity.Aktivitas, int64, error)
	Create(ctx context.Context, a *entity.Aktivitas) error
	CreateWithFoto(ctx context.Context, a *entity.Aktivitas, foto []entity.AktivitasFoto) error
	Update(ctx context.Context, a *entity.Aktivitas) error
	Delete(ctx context.Context, id string) error
	AddFoto(ctx context.Context, foto *entity.AktivitasFoto) error
	DeleteFoto(ctx context.Context, aktivitasID string) error
	SumUpahByUserAndPeriod(ctx context.Context, userID string, from, to time.Time) (float64, error)
	CountByKebunAndPeriod(ctx context.Context, kebunID string, from, to time.Time) (int64, error)
}

type aktivitasRepositoryImpl struct{ DB *gorm.DB }

func NewAktivitasRepository(db *gorm.DB) AktivitasRepository {
	return &aktivitasRepositoryImpl{DB: db}
}

func (r *aktivitasRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Aktivitas, error) {
	a := new(entity.Aktivitas)
	err := withContext(r.DB, ctx).
		Preload("User").Preload("Kebun").Preload("Blok").
		Preload("JenisAktivitas").Preload("Foto").
		Where("id = ? AND deleted_at IS NULL", id).First(a).Error
	return a, err
}

func (r *aktivitasRepositoryImpl) FindAll(ctx context.Context, f entity.AktivitasFilter) ([]entity.Aktivitas, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).
		Preload("User").Preload("JenisAktivitas").Preload("Kebun").Preload("Foto").
		Where("deleted_at IS NULL")

	if f.UserID != "" {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.KebunID != "" {
		q = q.Where("kebun_id = ?", f.KebunID)
	}
	if f.JenisAktivitasID != "" {
		q = q.Where("jenis_aktivitas_id = ?", f.JenisAktivitasID)
	}
	if f.WorkOrderID != "" {
		q = q.Where("work_order_id = ?", f.WorkOrderID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.TanggalFrom != nil {
		q = q.Where("tanggal >= ?", f.TanggalFrom.Format("2006-01-02"))
	}
	if f.TanggalTo != nil {
		q = q.Where("tanggal <= ?", f.TanggalTo.Format("2006-01-02"))
	}

	var total int64
	if err := q.Model(&entity.Aktivitas{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Aktivitas
	err := q.Offset(offset(page, limit)).Limit(limit).Order("tanggal DESC, created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *aktivitasRepositoryImpl) FindByUserAndPeriod(ctx context.Context, userID string, from, to time.Time) ([]entity.Aktivitas, error) {
	var list []entity.Aktivitas
	err := withContext(r.DB, ctx).
		Preload("JenisAktivitas").
		Where("user_id = ? AND tanggal BETWEEN ? AND ? AND status = 'approved' AND deleted_at IS NULL",
			userID, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Order("tanggal ASC").Find(&list).Error
	return list, err
}

func (r *aktivitasRepositoryImpl) FindPendingApproval(ctx context.Context, kebunID string, page, limit int) ([]entity.Aktivitas, int64, error) {
	page, limit = normalizePage(page, limit)
	q := withContext(r.DB, ctx).
		Preload("User").Preload("JenisAktivitas").Preload("Kebun").
		Where("status = 'submitted' AND deleted_at IS NULL")
	if kebunID != "" {
		q = q.Where("kebun_id = ?", kebunID)
	}
	var total int64
	if err := q.Model(&entity.Aktivitas{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Aktivitas
	err := q.Offset(offset(page, limit)).Limit(limit).Order("created_at ASC").Find(&list).Error
	return list, total, err
}

func (r *aktivitasRepositoryImpl) Create(ctx context.Context, a *entity.Aktivitas) error {
	return withContext(r.DB, ctx).Create(a).Error
}

func (r *aktivitasRepositoryImpl) CreateWithFoto(ctx context.Context, a *entity.Aktivitas, foto []entity.AktivitasFoto) error {
	return withContext(r.DB, ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(a).Error; err != nil {
			return err
		}
		for i := range foto {
			foto[i].AktivitasID = a.ID
		}
		if len(foto) > 0 {
			return tx.Create(&foto).Error
		}
		return nil
	})
}

func (r *aktivitasRepositoryImpl) Update(ctx context.Context, a *entity.Aktivitas) error {
	return withContext(r.DB, ctx).Save(a).Error
}

func (r *aktivitasRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Aktivitas{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *aktivitasRepositoryImpl) AddFoto(ctx context.Context, foto *entity.AktivitasFoto) error {
	return withContext(r.DB, ctx).Create(foto).Error
}

func (r *aktivitasRepositoryImpl) DeleteFoto(ctx context.Context, aktivitasID string) error {
	return withContext(r.DB, ctx).
		Where("aktivitas_id = ?", aktivitasID).Delete(&entity.AktivitasFoto{}).Error
}

func (r *aktivitasRepositoryImpl) SumUpahByUserAndPeriod(ctx context.Context, userID string, from, to time.Time) (float64, error) {
	var total float64
	err := withContext(r.DB, ctx).
		Model(&entity.Aktivitas{}).
		Where("user_id = ? AND tanggal BETWEEN ? AND ? AND status = 'approved' AND deleted_at IS NULL",
			userID, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Select("COALESCE(SUM(total_upah), 0)").Scan(&total).Error
	return total, err
}

func (r *aktivitasRepositoryImpl) CountByKebunAndPeriod(ctx context.Context, kebunID string, from, to time.Time) (int64, error) {
	var count int64
	err := withContext(r.DB, ctx).
		Model(&entity.Aktivitas{}).
		Where("kebun_id = ? AND tanggal BETWEEN ? AND ? AND deleted_at IS NULL",
			kebunID, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Count(&count).Error
	return count, err
}
