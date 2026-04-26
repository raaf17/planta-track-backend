package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func KebunToResponse(k *entity.Kebun) *model.KebunResponse {
	if k == nil {
		return nil
	}
	return &model.KebunResponse{
		ID:        k.ID,
		Kode:      k.Kode,
		Nama:      k.Nama,
		Alamat:    k.Alamat,
		LuasHa:    k.LuasHa,
		Provinsi:  k.Provinsi,
		Kabupaten: k.Kabupaten,
		Kecamatan: k.Kecamatan,
		Latitude:  k.Latitude,
		Longitude: k.Longitude,
		IsActive:  k.IsActive,
		CreatedAt: k.CreatedAt,
	}
}

func KebunListToResponse(list []entity.Kebun) []model.KebunResponse {
	res := make([]model.KebunResponse, 0, len(list))
	for i := range list {
		res = append(res, *KebunToResponse(&list[i]))
	}
	return res
}
