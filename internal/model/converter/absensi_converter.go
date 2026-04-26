package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func AbsensiToResponse(a *entity.Absensi, checkinFotoURL, checkoutFotoURL string) *model.AbsensiResponse {
	if a == nil {
		return nil
	}
	resp := &model.AbsensiResponse{
		ID:               a.ID,
		UserID:           a.UserID,
		KebunID:          a.KebunID,
		BlokID:           a.BlokID,
		Tanggal:          a.Tanggal.Format("2006-01-02"),
		Status:           string(a.Status),
		ApprovalStatus:   string(a.ApprovalStatus),
		CheckinAt:        a.CheckinAt,
		CheckinIsInArea:  a.CheckinIsInArea,
		CheckinFotoURL:   checkinFotoURL,
		CheckoutAt:       a.CheckoutAt,
		CheckoutIsInArea: a.CheckoutIsInArea,
		CheckoutFotoURL:  checkoutFotoURL,
		DurasiKerjaMenit: a.DurasiKerjaMenit,
		OvertimeMenit:    a.OvertimeMenit,
		Keterangan:       a.Keterangan,
		RejectionReason:  a.RejectionReason,
		CreatedAt:        a.CreatedAt,
	}
	if a.User != nil {
		resp.UserName = a.User.Name
	}
	if a.Kebun != nil {
		resp.KebunNama = a.Kebun.Nama
	}
	return resp
}
