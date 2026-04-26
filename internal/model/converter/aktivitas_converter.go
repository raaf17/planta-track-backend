package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func AktivitasToResponse(a *entity.Aktivitas, fotoURLs []string) *model.AktivitasResponse {
	if a == nil {
		return nil
	}
	resp := &model.AktivitasResponse{
		ID:               a.ID,
		UserID:           a.UserID,
		KebunID:          a.KebunID,
		BlokID:           a.BlokID,
		JenisAktivitasID: a.JenisAktivitasID,
		WorkOrderID:      a.WorkOrderID,
		Tanggal:          a.Tanggal.Format("2006-01-02"),
		Jumlah:           a.Jumlah,
		Satuan:           a.Satuan,
		UpahPerSatuan:    a.UpahPerSatuan,
		TotalUpah:        a.TotalUpah,
		Keterangan:       a.Keterangan,
		Status:           string(a.Status),
		RejectionReason:  a.RejectionReason,
		FotoURLs:         fotoURLs,
		CreatedAt:        a.CreatedAt,
	}
	if a.User != nil {
		resp.UserName = a.User.Name
	}
	if a.Kebun != nil {
		resp.KebunNama = a.Kebun.Nama
	}
	if a.JenisAktivitas != nil {
		resp.JenisAktivitas = a.JenisAktivitas.Nama
		resp.Satuan = a.JenisAktivitas.Satuan
	}
	return resp
}
