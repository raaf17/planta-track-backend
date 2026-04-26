package model

import "time"

type CreateAktivitasRequest struct {
	KebunID          string   `json:"kebun_id"           validate:"required,uuid"`
	BlokID           string   `json:"blok_id"            validate:"omitempty,uuid"`
	JenisAktivitasID string   `json:"jenis_aktivitas_id" validate:"required,uuid"`
	WorkOrderID      string   `json:"work_order_id"      validate:"omitempty,uuid"`
	Tanggal          string   `json:"tanggal"            validate:"required"`
	Jumlah           float64  `json:"jumlah"             validate:"required,min=0"`
	Keterangan       string   `json:"keterangan"`
	FotoKeys         []string `json:"foto_keys"         validate:"omitempty,max=5"`
}

type UpdateAktivitasRequest struct {
	Jumlah     float64  `json:"jumlah"      validate:"omitempty,min=0"`
	Keterangan string   `json:"keterangan"`
	FotoKeys   []string `json:"foto_keys"   validate:"omitempty,max=5"`
}

type AktivitasApprovalRequest struct {
	Status          string `json:"status"           validate:"required,oneof=approved rejected"`
	RejectionReason string `json:"rejection_reason" validate:"required_if=Status rejected"`
}

type AktivitasResponse struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	UserName         string    `json:"user_name"`
	KebunID          string    `json:"kebun_id"`
	KebunNama        string    `json:"kebun_nama"`
	BlokID           string    `json:"blok_id,omitempty"`
	JenisAktivitasID string    `json:"jenis_aktivitas_id"`
	JenisAktivitas   string    `json:"jenis_aktivitas"`
	WorkOrderID      string    `json:"work_order_id,omitempty"`
	Tanggal          string    `json:"tanggal"`
	Jumlah           float64   `json:"jumlah"`
	Satuan           string    `json:"satuan"`
	UpahPerSatuan    float64   `json:"upah_per_satuan"`
	TotalUpah        float64   `json:"total_upah"`
	Keterangan       string    `json:"keterangan,omitempty"`
	Status           string    `json:"status"`
	FotoURLs         []string  `json:"foto_urls,omitempty"`
	RejectionReason  string    `json:"rejection_reason,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type BulkSyncAktivitasRequest struct {
	Items []CreateAktivitasRequest `json:"items" validate:"required,min=1,max=100,dive"`
}

type AktivitasFilter struct {
	UserID           string `query:"user_id"`
	KebunID          string `query:"kebun_id"`
	JenisAktivitasID string `query:"jenis_aktivitas_id"`
	Status           string `query:"status"`
	TanggalFrom      string `query:"tanggal_from"`
	TanggalTo        string `query:"tanggal_to"`
	Page             int    `query:"page"`
	Limit            int    `query:"limit"`
}
