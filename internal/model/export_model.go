package model

import "time"

type ExportAbsensiRequest struct {
	KebunID     string `json:"kebun_id"      validate:"omitempty,uuid"`
	TanggalFrom string `json:"tanggal_from"  validate:"required"`
	TanggalTo   string `json:"tanggal_to"    validate:"required"`
	Format      string `json:"format"        validate:"required,oneof=xlsx csv"`
}

type ExportAktivitasRequest struct {
	KebunID     string `json:"kebun_id"      validate:"omitempty,uuid"`
	UserID      string `json:"user_id"       validate:"omitempty,uuid"`
	TanggalFrom string `json:"tanggal_from"  validate:"required"`
	TanggalTo   string `json:"tanggal_to"    validate:"required"`
	Format      string `json:"format"        validate:"required,oneof=xlsx csv"`
}

type ExportPenggajianRequest struct {
	KebunID      string `json:"kebun_id"      validate:"omitempty,uuid"`
	PeriodeBulan int    `json:"periode_bulan" validate:"required,min=1,max=12"`
	PeriodeTahun int    `json:"periode_tahun" validate:"required,min=2000"`
	Format       string `json:"format"        validate:"required,oneof=xlsx pdf"`
}

type ExportJobResponse struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Status      string     `json:"status"`
	FileName    string     `json:"file_name,omitempty"`
	DownloadURL string     `json:"download_url,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
