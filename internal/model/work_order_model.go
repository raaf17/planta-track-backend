package model

import "time"

type CreateWorkOrderRequest struct {
	KebunID          string  `json:"kebun_id"           validate:"required,uuid"`
	BlokID           string  `json:"blok_id"            validate:"omitempty,uuid"`
	JenisAktivitasID string  `json:"jenis_aktivitas_id" validate:"required,uuid"`
	Judul            string  `json:"judul"              validate:"required,max=200"`
	Deskripsi        string  `json:"deskripsi"`
	TargetJumlah     float64 `json:"target_jumlah"      validate:"omitempty,min=0"`
	Satuan           string  `json:"satuan"`
	Prioritas        string  `json:"prioritas"          validate:"required,oneof=low normal high urgent"`
	StartDate        string  `json:"start_date"         validate:"required"`
	EndDate          string  `json:"end_date"           validate:"required"`
}

type AssignWorkOrderRequest struct {
	UserIDs []string `json:"user_ids" validate:"required,min=1,dive,uuid"`
}

type WorkOrderProgressRequest struct {
	JumlahSelesai float64 `json:"jumlah_selesai" validate:"required,min=0"`
	Catatan       string  `json:"catatan"`
	FotoKey       string  `json:"foto_key"`
}

type WorkOrderResponse struct {
	ID              string         `json:"id"`
	KebunID         string         `json:"kebun_id"`
	KebunNama       string         `json:"kebun_nama"`
	BlokID          string         `json:"blok_id,omitempty"`
	JenisAktivitas  string         `json:"jenis_aktivitas"`
	Kode            string         `json:"kode"`
	Judul           string         `json:"judul"`
	Deskripsi       string         `json:"deskripsi,omitempty"`
	TargetJumlah    float64        `json:"target_jumlah"`
	RealisasiJumlah float64        `json:"realisasi_jumlah"`
	PersenSelesai   float64        `json:"persen_selesai"`
	Satuan          string         `json:"satuan"`
	Status          string         `json:"status"`
	Prioritas       string         `json:"prioritas"`
	StartDate       string         `json:"start_date"`
	EndDate         string         `json:"end_date"`
	TotalPekerja    int            `json:"total_pekerja"`
	Assignments     []UserResponse `json:"assignments,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
}
