package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func PenggajianToResponse(p *entity.Penggajian, slipURL string) *model.PenggajianResponse {
	if p == nil {
		return nil
	}
	resp := &model.PenggajianResponse{
		ID:                 p.ID,
		UserID:             p.UserID,
		KebunID:            p.KebunID,
		PeriodeBulan:       p.PeriodeBulan,
		PeriodeTahun:       p.PeriodeTahun,
		TotalHariKerja:     p.TotalHariKerja,
		TotalUpahAktivitas: p.TotalUpahAktivitas,
		TotalTunjangan:     p.TotalTunjangan,
		TotalPotongan:      p.TotalPotongan,
		GajiBersih:         p.GajiBersih,
		Status:             string(p.Status),
		ApprovedAt:         p.ApprovedAt,
		PaidAt:             p.PaidAt,
		SlipURL:            slipURL,
		Catatan:            p.Catatan,
		CreatedAt:          p.CreatedAt,
	}
	if p.User != nil {
		resp.UserName = p.User.Name
	}
	if p.Kebun != nil {
		resp.KebunNama = p.Kebun.Nama
	}
	return resp
}

func PenggajianToDetailResponse(p *entity.Penggajian, slipURL string) *model.PenggajianDetailResponse {
	base := PenggajianToResponse(p, slipURL)
	resp := &model.PenggajianDetailResponse{PenggajianResponse: *base}

	for _, d := range p.Details {
		resp.Details = append(resp.Details, model.PenggajianDetailItem{
			Tanggal:        d.Tanggal.Format("2006-01-02"),
			JenisAktivitas: d.JenisAktivitas,
			Jumlah:         d.Jumlah,
			Satuan:         d.Satuan,
			UpahPerSatuan:  d.UpahPerSatuan,
			Total:          d.Total,
		})
	}
	for _, c := range p.Components {
		resp.Components = append(resp.Components, model.PenggajianComponentItem{
			Nama:   c.Nama,
			Tipe:   c.Tipe,
			Jumlah: c.Jumlah,
		})
	}
	return resp
}
