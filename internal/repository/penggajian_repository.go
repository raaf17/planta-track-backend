package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type PenggajianRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Penggajian, error)
	FindAll(ctx context.Context, filter entity.PenggajianFilter) ([]entity.Penggajian, int64, error)
	FindByUserAndPeriode(ctx context.Context, userID string, bulan, tahun int) (*entity.Penggajian, error)
	FindByKebunAndPeriode(ctx context.Context, kebunID string, bulan, tahun int) ([]entity.Penggajian, error)
	Create(ctx context.Context, p *entity.Penggajian) error
	CreateWithDetails(ctx context.Context, p *entity.Penggajian, details []entity.PenggajianDetail, components []entity.PenggajianComponent) error
	Update(ctx context.Context, p *entity.Penggajian) error
	BulkUpdateStatus(ctx context.Context, ids []string, status entity.PenggajianStatus, approvedBy string) error
	SumGajiBersihByKebunAndPeriode(ctx context.Context, kebunID string, bulan, tahun int) (float64, error)
}

type penggajianRepositoryImpl struct{ DB *gorm.DB }

func NewPenggajianRepository(db *gorm.DB) PenggajianRepository {
	return &penggajianRepositoryImpl{DB: db}
}

func (r *penggajianRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Penggajian, error) {
	p := new(entity.Penggajian)
	err := withContext(r.DB, ctx).
		Preload("User").Preload("Kebun").
		Preload("Details").Preload("Components").
		Where("id = ?", id).First(p).Error
	return p, err
}

func (r *penggajianRepositoryImpl) FindAll(ctx context.Context, f entity.PenggajianFilter) ([]entity.Penggajian, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).Preload("User").Preload("Kebun")

	if f.UserID != "" {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.KebunID != "" {
		q = q.Where("kebun_id = ?", f.KebunID)
	}
	if f.PeriodeBulan > 0 {
		q = q.Where("periode_bulan = ?", f.PeriodeBulan)
	}
	if f.PeriodeTahun > 0 {
		q = q.Where("periode_tahun = ?", f.PeriodeTahun)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}

	var total int64
	if err := q.Model(&entity.Penggajian{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Penggajian
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("periode_tahun DESC, periode_bulan DESC, created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *penggajianRepositoryImpl) FindByUserAndPeriode(ctx context.Context, userID string, bulan, tahun int) (*entity.Penggajian, error) {
	p := new(entity.Penggajian)
	err := withContext(r.DB, ctx).
		Preload("Details").Preload("Components").
		Where("user_id = ? AND periode_bulan = ? AND periode_tahun = ?", userID, bulan, tahun).
		First(p).Error
	return p, err
}

func (r *penggajianRepositoryImpl) FindByKebunAndPeriode(ctx context.Context, kebunID string, bulan, tahun int) ([]entity.Penggajian, error) {
	var list []entity.Penggajian
	err := withContext(r.DB, ctx).
		Preload("User").
		Where("kebun_id = ? AND periode_bulan = ? AND periode_tahun = ?", kebunID, bulan, tahun).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *penggajianRepositoryImpl) Create(ctx context.Context, p *entity.Penggajian) error {
	return withContext(r.DB, ctx).Create(p).Error
}

func (r *penggajianRepositoryImpl) CreateWithDetails(ctx context.Context, p *entity.Penggajian, details []entity.PenggajianDetail, components []entity.PenggajianComponent) error {
	return withContext(r.DB, ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		for i := range details {
			details[i].PenggajianID = p.ID
		}
		if len(details) > 0 {
			if err := tx.Create(&details).Error; err != nil {
				return err
			}
		}
		for i := range components {
			components[i].PenggajianID = p.ID
		}
		if len(components) > 0 {
			if err := tx.Create(&components).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *penggajianRepositoryImpl) Update(ctx context.Context, p *entity.Penggajian) error {
	return withContext(r.DB, ctx).Save(p).Error
}

func (r *penggajianRepositoryImpl) BulkUpdateStatus(ctx context.Context, ids []string, status entity.PenggajianStatus, approvedBy string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Penggajian{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"status":      status,
			"approved_by": approvedBy,
			"approved_at": gorm.Expr("NOW()"),
			"updated_at":  gorm.Expr("NOW()"),
		}).Error
}

func (r *penggajianRepositoryImpl) SumGajiBersihByKebunAndPeriode(ctx context.Context, kebunID string, bulan, tahun int) (float64, error) {
	var total float64
	err := withContext(r.DB, ctx).
		Model(&entity.Penggajian{}).
		Where("kebun_id = ? AND periode_bulan = ? AND periode_tahun = ? AND status != 'cancelled'", kebunID, bulan, tahun).
		Select("COALESCE(SUM(gaji_bersih), 0)").Scan(&total).Error
	return total, err
}
