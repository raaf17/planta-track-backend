package usecase

import (
	"context"
	"time"

	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type DashboardUseCase interface {
	GetSummary(ctx context.Context, kebunID string) (map[string]interface{}, error)
	GetProduktivitas(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error)
	GetAbsensiRate(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error)
	GetAktivitasChart(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error)
	GetPenggajianSummary(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error)
}

type dashboardUseCaseImpl struct {
	AbsensiRepository    repository.AbsensiRepository
	AktivitasRepository  repository.AktivitasRepository
	PenggajianRepository repository.PenggajianRepository
	TrackerRepository    repository.TrackerRepository
	Log                  *logrus.Logger
}

func NewDashboardUseCase(
	absensiRepo repository.AbsensiRepository,
	aktivitasRepo repository.AktivitasRepository,
	penggajianRepo repository.PenggajianRepository,
	trackerRepo repository.TrackerRepository,
	log *logrus.Logger,
) DashboardUseCase {
	return &dashboardUseCaseImpl{
		AbsensiRepository:    absensiRepo,
		AktivitasRepository:  aktivitasRepo,
		PenggajianRepository: penggajianRepo,
		TrackerRepository:    trackerRepo,
		Log:                  log,
	}
}

func (u *dashboardUseCaseImpl) GetSummary(ctx context.Context, kebunID string) (map[string]interface{}, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	to := now

	absensiCount, _ := u.AbsensiRepository.CountByStatusAndKebun(ctx, kebunID, from, to)
	aktivitasCount, _ := u.AktivitasRepository.CountByKebunAndPeriod(ctx, kebunID, from, to)
	penggajianTotal, _ := u.PenggajianRepository.SumGajiBersihByKebunAndPeriode(ctx, kebunID, int(now.Month()), now.Year())

	return map[string]interface{}{
		"periode":          now.Format("January 2006"),
		"total_hadir":      absensiCount["hadir"],
		"total_aktivitas":  aktivitasCount,
		"total_penggajian": penggajianTotal,
		"updated_at":       now,
	}, nil
}

func (u *dashboardUseCaseImpl) GetProduktivitas(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error) {
	from := time.Date(tahun, time.Month(bulan), 1, 0, 0, 0, 0, time.Local)
	to := from.AddDate(0, 1, -1)
	count, _ := u.AktivitasRepository.CountByKebunAndPeriod(ctx, kebunID, from, to)
	return map[string]interface{}{"total_aktivitas": count, "bulan": bulan, "tahun": tahun}, nil
}

func (u *dashboardUseCaseImpl) GetAbsensiRate(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error) {
	from := time.Date(tahun, time.Month(bulan), 1, 0, 0, 0, 0, time.Local)
	to := from.AddDate(0, 1, -1)
	stats, _ := u.AbsensiRepository.CountByStatusAndKebun(ctx, kebunID, from, to)
	total := int64(0)
	for _, v := range stats {
		total += v
	}
	rate := 0.0
	if total > 0 {
		rate = float64(stats["hadir"]) / float64(total) * 100
	}
	return map[string]interface{}{
		"stats":      stats,
		"total":      total,
		"hadir_rate": rate,
		"bulan":      bulan,
		"tahun":      tahun,
	}, nil
}

func (u *dashboardUseCaseImpl) GetAktivitasChart(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error) {
	from := time.Date(tahun, time.Month(bulan), 1, 0, 0, 0, 0, time.Local)
	to := from.AddDate(0, 1, -1)
	count, _ := u.AktivitasRepository.CountByKebunAndPeriod(ctx, kebunID, from, to)
	return map[string]interface{}{"total": count, "bulan": bulan, "tahun": tahun}, nil
}

func (u *dashboardUseCaseImpl) GetPenggajianSummary(ctx context.Context, kebunID string, bulan, tahun int) (map[string]interface{}, error) {
	total, _ := u.PenggajianRepository.SumGajiBersihByKebunAndPeriode(ctx, kebunID, bulan, tahun)
	return map[string]interface{}{"total_gaji_bersih": total, "bulan": bulan, "tahun": tahun}, nil
}
