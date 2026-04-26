package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func WorkOrderToResponse(wo *entity.WorkOrder, realisasi float64) *model.WorkOrderResponse {
	if wo == nil {
		return nil
	}
	persen := 0.0
	if wo.TargetJumlah > 0 {
		persen = (realisasi / wo.TargetJumlah) * 100
		if persen > 100 {
			persen = 100
		}
	}
	resp := &model.WorkOrderResponse{
		ID:              wo.ID,
		KebunID:         wo.KebunID,
		BlokID:          wo.BlokID,
		Kode:            wo.Kode,
		Judul:           wo.Judul,
		Deskripsi:       wo.Deskripsi,
		TargetJumlah:    wo.TargetJumlah,
		RealisasiJumlah: realisasi,
		PersenSelesai:   persen,
		Satuan:          wo.Satuan,
		Status:          string(wo.Status),
		Prioritas:       string(wo.Prioritas),
		StartDate:       wo.StartDate.Format("2006-01-02"),
		EndDate:         wo.EndDate.Format("2006-01-02"),
		TotalPekerja:    len(wo.Assignments),
		CreatedAt:       wo.CreatedAt,
	}
	if wo.Kebun != nil {
		resp.KebunNama = wo.Kebun.Nama
	}
	if wo.JenisAktivitas != nil {
		resp.JenisAktivitas = wo.JenisAktivitas.Nama
	}
	return resp
}
