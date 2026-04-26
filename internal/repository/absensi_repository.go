package repository

import (
	"context"
	"time"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type AbsensiRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Absensi, error)
	FindByUserAndDate(ctx context.Context, userID string, date time.Time) (*entity.Absensi, error)
	FindAll(ctx context.Context, filter entity.AbsensiFilter) ([]entity.Absensi, int64, error)
	FindToday(ctx context.Context, userID string) (*entity.Absensi, error)
	FindPendingApproval(ctx context.Context, kebunID string, page, limit int) ([]entity.Absensi, int64, error)
	Create(ctx context.Context, absensi *entity.Absensi) error
	Update(ctx context.Context, absensi *entity.Absensi) error
	Delete(ctx context.Context, id string) error
	RekapBulanan(ctx context.Context, kebunID string, bulan, tahun int) ([]map[string]interface{}, error)
	CountByStatusAndKebun(ctx context.Context, kebunID string, from, to time.Time) (map[string]int64, error)
}

type absensiRepositoryImpl struct{ DB *gorm.DB }

func NewAbsensiRepository(db *gorm.DB) AbsensiRepository {
	return &absensiRepositoryImpl{DB: db}
}

func (r *absensiRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Absensi, error) {
	a := new(entity.Absensi)
	err := withContext(r.DB, ctx).
		Preload("User").Preload("Kebun").Preload("Blok").
		Where("id = ? AND deleted_at IS NULL", id).First(a).Error
	return a, err
}

func (r *absensiRepositoryImpl) FindByUserAndDate(ctx context.Context, userID string, date time.Time) (*entity.Absensi, error) {
	a := new(entity.Absensi)
	err := withContext(r.DB, ctx).
		Where("user_id = ? AND tanggal = ? AND deleted_at IS NULL", userID, date.Format("2006-01-02")).
		First(a).Error
	return a, err
}

func (r *absensiRepositoryImpl) FindAll(ctx context.Context, f entity.AbsensiFilter) ([]entity.Absensi, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).
		Preload("User").Preload("Kebun").
		Where("deleted_at IS NULL")

	if f.UserID != "" {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.KebunID != "" {
		q = q.Where("kebun_id = ?", f.KebunID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.ApprovalStatus != "" {
		q = q.Where("approval_status = ?", f.ApprovalStatus)
	}
	if f.TanggalFrom != nil {
		q = q.Where("tanggal >= ?", f.TanggalFrom.Format("2006-01-02"))
	}
	if f.TanggalTo != nil {
		q = q.Where("tanggal <= ?", f.TanggalTo.Format("2006-01-02"))
	}

	var total int64
	if err := q.Model(&entity.Absensi{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Absensi
	err := q.Offset(offset(page, limit)).Limit(limit).Order("tanggal DESC").Find(&list).Error
	return list, total, err
}

func (r *absensiRepositoryImpl) FindToday(ctx context.Context, userID string) (*entity.Absensi, error) {
	a := new(entity.Absensi)
	err := withContext(r.DB, ctx).
		Preload("Kebun").Preload("Blok").
		Where("user_id = ? AND tanggal = CURRENT_DATE AND deleted_at IS NULL", userID).
		First(a).Error
	return a, err
}

func (r *absensiRepositoryImpl) FindPendingApproval(ctx context.Context, kebunID string, page, limit int) ([]entity.Absensi, int64, error) {
	page, limit = normalizePage(page, limit)
	q := withContext(r.DB, ctx).
		Preload("User").Preload("Kebun").
		Where("approval_status = 'pending' AND deleted_at IS NULL")
	if kebunID != "" {
		q = q.Where("kebun_id = ?", kebunID)
	}
	var total int64
	if err := q.Model(&entity.Absensi{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []entity.Absensi
	err := q.Offset(offset(page, limit)).Limit(limit).Order("tanggal DESC").Find(&list).Error
	return list, total, err
}

func (r *absensiRepositoryImpl) Create(ctx context.Context, a *entity.Absensi) error {
	return withContext(r.DB, ctx).Create(a).Error
}

func (r *absensiRepositoryImpl) Update(ctx context.Context, a *entity.Absensi) error {
	return withContext(r.DB, ctx).Save(a).Error
}

func (r *absensiRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Absensi{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *absensiRepositoryImpl) RekapBulanan(ctx context.Context, kebunID string, bulan, tahun int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := withContext(r.DB, ctx).Raw(`
		SELECT
			u.id   AS user_id,
			u.name AS user_name,
			COUNT(*) FILTER (WHERE a.status = 'hadir')  AS total_hadir,
			COUNT(*) FILTER (WHERE a.status = 'izin')   AS total_izin,
			COUNT(*) FILTER (WHERE a.status = 'sakit')  AS total_sakit,
			COUNT(*) FILTER (WHERE a.status = 'alpha')  AS total_alpha,
			COUNT(*) FILTER (WHERE a.status = 'libur')  AS total_libur,
			COUNT(*) AS total_hari_kerja,
			AVG(a.overtime_menit) AS rata_overtime_menit
		FROM absensi a
		JOIN users u ON u.id = a.user_id
		WHERE a.deleted_at IS NULL
		  AND a.kebun_id = ?
		  AND EXTRACT(MONTH FROM a.tanggal) = ?
		  AND EXTRACT(YEAR  FROM a.tanggal) = ?
		GROUP BY u.id, u.name
		ORDER BY u.name
	`, kebunID, bulan, tahun).Scan(&results).Error
	return results, err
}

func (r *absensiRepositoryImpl) CountByStatusAndKebun(ctx context.Context, kebunID string, from, to time.Time) (map[string]int64, error) {
	type row struct {
		Status string
		Count  int64
	}
	var rows []row
	err := withContext(r.DB, ctx).Raw(`
		SELECT status, COUNT(*) AS count
		FROM absensi
		WHERE deleted_at IS NULL
		  AND kebun_id = ?
		  AND tanggal BETWEEN ? AND ?
		GROUP BY status
	`, kebunID, from.Format("2006-01-02"), to.Format("2006-01-02")).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, rw := range rows {
		m[rw.Status] = rw.Count
	}
	return m, nil
}
