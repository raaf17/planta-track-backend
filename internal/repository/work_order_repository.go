package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type WorkOrderRepository interface {
	FindByID(ctx context.Context, id string) (*entity.WorkOrder, error)
	FindByKode(ctx context.Context, kode string) (*entity.WorkOrder, error)
	FindAll(ctx context.Context, filter entity.WorkOrderFilter) ([]entity.WorkOrder, int64, error)
	FindByUserID(ctx context.Context, userID string, filter entity.WorkOrderFilter) ([]entity.WorkOrder, int64, error)
	FindDeadlineApproaching(ctx context.Context, days int) ([]entity.WorkOrder, error)
	Create(ctx context.Context, wo *entity.WorkOrder) error
	Update(ctx context.Context, wo *entity.WorkOrder) error
	Delete(ctx context.Context, id string) error
	AssignUsers(ctx context.Context, woID string, assignments []entity.WorkOrderAssignment) error
	UnassignUser(ctx context.Context, woID, userID string) error
	AddProgress(ctx context.Context, p *entity.WorkOrderProgress) error
	SumRealisasi(ctx context.Context, woID string) (float64, error)
	SendDeadlineReminders(ctx context.Context) error
}

type workOrderRepositoryImpl struct{ DB *gorm.DB }

func NewWorkOrderRepository(db *gorm.DB) WorkOrderRepository {
	return &workOrderRepositoryImpl{DB: db}
}

func (r *workOrderRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.WorkOrder, error) {
	wo := new(entity.WorkOrder)
	err := withContext(r.DB, ctx).
		Preload("Kebun").Preload("Blok").Preload("JenisAktivitas").
		Preload("Assignments.User").
		Where("id = ? AND deleted_at IS NULL", id).First(wo).Error
	return wo, err
}

func (r *workOrderRepositoryImpl) FindByKode(ctx context.Context, kode string) (*entity.WorkOrder, error) {
	wo := new(entity.WorkOrder)
	err := withContext(r.DB, ctx).
		Where("kode = ? AND deleted_at IS NULL", kode).First(wo).Error
	return wo, err
}

func (r *workOrderRepositoryImpl) FindAll(ctx context.Context, f entity.WorkOrderFilter) ([]entity.WorkOrder, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).
		Preload("Kebun").Preload("JenisAktivitas").Preload("Assignments").
		Where("deleted_at IS NULL")

	if f.KebunID != "" {
		q = q.Where("kebun_id = ?", f.KebunID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Prioritas != "" {
		q = q.Where("prioritas = ?", f.Prioritas)
	}
	if f.DateFrom != nil {
		q = q.Where("end_date >= ?", f.DateFrom.Format("2006-01-02"))
	}
	if f.DateTo != nil {
		q = q.Where("start_date <= ?", f.DateTo.Format("2006-01-02"))
	}

	var total int64
	if err := q.Model(&entity.WorkOrder{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.WorkOrder
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("end_date ASC, prioritas DESC").Find(&list).Error
	return list, total, err
}

func (r *workOrderRepositoryImpl) FindByUserID(ctx context.Context, userID string, f entity.WorkOrderFilter) ([]entity.WorkOrder, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).
		Preload("Kebun").Preload("JenisAktivitas").
		Joins("JOIN work_order_assignments woa ON woa.work_order_id = work_orders.id").
		Where("woa.user_id = ? AND work_orders.deleted_at IS NULL", userID)

	if f.Status != "" {
		q = q.Where("work_orders.status = ?", f.Status)
	}

	var total int64
	if err := q.Model(&entity.WorkOrder{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.WorkOrder
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("work_orders.end_date ASC").Find(&list).Error
	return list, total, err
}

func (r *workOrderRepositoryImpl) FindDeadlineApproaching(ctx context.Context, days int) ([]entity.WorkOrder, error) {
	var list []entity.WorkOrder
	err := withContext(r.DB, ctx).
		Preload("Assignments.User").
		Where("status IN ('active','in_progress') AND end_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '1 day' * ? AND deleted_at IS NULL", days).
		Find(&list).Error
	return list, err
}

func (r *workOrderRepositoryImpl) Create(ctx context.Context, wo *entity.WorkOrder) error {
	return withContext(r.DB, ctx).Create(wo).Error
}

func (r *workOrderRepositoryImpl) Update(ctx context.Context, wo *entity.WorkOrder) error {
	return withContext(r.DB, ctx).Save(wo).Error
}

func (r *workOrderRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.WorkOrder{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *workOrderRepositoryImpl) AssignUsers(ctx context.Context, woID string, assignments []entity.WorkOrderAssignment) error {
	return withContext(r.DB, ctx).Transaction(func(tx *gorm.DB) error {
		for _, a := range assignments {
			res := tx.Exec(
				"INSERT INTO work_order_assignments (id, work_order_id, user_id, assigned_by) VALUES (gen_random_uuid(), ?, ?, ?) ON CONFLICT DO NOTHING",
				woID, a.UserID, a.AssignedBy,
			)
			if res.Error != nil {
				return res.Error
			}
		}
		return nil
	})
}

func (r *workOrderRepositoryImpl) UnassignUser(ctx context.Context, woID, userID string) error {
	return withContext(r.DB, ctx).
		Where("work_order_id = ? AND user_id = ?", woID, userID).
		Delete(&entity.WorkOrderAssignment{}).Error
}

func (r *workOrderRepositoryImpl) AddProgress(ctx context.Context, p *entity.WorkOrderProgress) error {
	return withContext(r.DB, ctx).Create(p).Error
}

func (r *workOrderRepositoryImpl) SumRealisasi(ctx context.Context, woID string) (float64, error) {
	var total float64
	err := withContext(r.DB, ctx).
		Model(&entity.WorkOrderProgress{}).
		Where("work_order_id = ?", woID).
		Select("COALESCE(SUM(jumlah_selesai), 0)").Scan(&total).Error
	return total, err
}

func (r *workOrderRepositoryImpl) SendDeadlineReminders(ctx context.Context) error {
	return nil
}
