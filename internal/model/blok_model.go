package model

import "time"

type CreateBlokRequest struct {
	KebunID        string  `json:"kebun_id"         validate:"required,uuid"`
	JenisTanamanID string  `json:"jenis_tanaman_id" validate:"omitempty,uuid"`
	Kode           string  `json:"kode"             validate:"required,max=20"`
	Nama           string  `json:"nama"             validate:"required,max=100"`
	LuasHa         float64 `json:"luas_ha"          validate:"omitempty,min=0"`
	TahunTanam     int     `json:"tahun_tanam"      validate:"omitempty,min=1900,max=2100"`
	JumlahPohon    int     `json:"jumlah_pohon"     validate:"omitempty,min=0"`
}

type UpdateBlokRequest struct {
	JenisTanamanID string  `json:"jenis_tanaman_id" validate:"omitempty,uuid"`
	Nama           string  `json:"nama"             validate:"omitempty,max=100"`
	LuasHa         float64 `json:"luas_ha"          validate:"omitempty,min=0"`
	TahunTanam     int     `json:"tahun_tanam"      validate:"omitempty,min=1900,max=2100"`
	JumlahPohon    int     `json:"jumlah_pohon"     validate:"omitempty,min=0"`
	IsActive       *bool   `json:"is_active"`
}

type BlokResponse struct {
	ID             string    `json:"id"`
	KebunID        string    `json:"kebun_id"`
	KebunNama      string    `json:"kebun_nama,omitempty"`
	JenisTanamanID string    `json:"jenis_tanaman_id,omitempty"`
	Kode           string    `json:"kode"`
	Nama           string    `json:"nama"`
	LuasHa         float64   `json:"luas_ha"`
	TahunTanam     int       `json:"tahun_tanam,omitempty"`
	JumlahPohon    int       `json:"jumlah_pohon,omitempty"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type BlokListRequest struct {
	KebunID  string `query:"kebun_id"`
	Search   string `query:"search"`
	IsActive *bool  `query:"is_active"`
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
}
