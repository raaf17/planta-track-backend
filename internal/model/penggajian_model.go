package model

import "time"

type GeneratePenggajianRequest struct {
	KebunID      string   `json:"kebun_id"      validate:"required,uuid"`
	PeriodeBulan int      `json:"periode_bulan" validate:"required,min=1,max=12"`
	PeriodeTahun int      `json:"periode_tahun" validate:"required,min=2000"`
	UserIDs      []string `json:"user_ids"    validate:"omitempty,dive,uuid"`
}

type BulkApprovePenggajianRequest struct {
	IDs []string `json:"ids" validate:"required,min=1,dive,uuid"`
}

type PenggajianResponse struct {
	ID                 string     `json:"id"`
	UserID             string     `json:"user_id"`
	UserName           string     `json:"user_name"`
	KebunID            string     `json:"kebun_id"`
	KebunNama          string     `json:"kebun_nama"`
	PeriodeBulan       int        `json:"periode_bulan"`
	PeriodeTahun       int        `json:"periode_tahun"`
	TotalHariKerja     int        `json:"total_hari_kerja"`
	TotalUpahAktivitas float64    `json:"total_upah_aktivitas"`
	TotalTunjangan     float64    `json:"total_tunjangan"`
	TotalPotongan      float64    `json:"total_potongan"`
	GajiBersih         float64    `json:"gaji_bersih"`
	Status             string     `json:"status"`
	ApprovedAt         *time.Time `json:"approved_at,omitempty"`
	PaidAt             *time.Time `json:"paid_at,omitempty"`
	SlipURL            string     `json:"slip_url,omitempty"`
	Catatan            string     `json:"catatan,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type PenggajianDetailResponse struct {
	PenggajianResponse
	Details    []PenggajianDetailItem    `json:"details"`
	Components []PenggajianComponentItem `json:"components"`
}

type PenggajianDetailItem struct {
	Tanggal        string  `json:"tanggal"`
	JenisAktivitas string  `json:"jenis_aktivitas"`
	Jumlah         float64 `json:"jumlah"`
	Satuan         string  `json:"satuan"`
	UpahPerSatuan  float64 `json:"upah_per_satuan"`
	Total          float64 `json:"total"`
}

type PenggajianComponentItem struct {
	Nama   string  `json:"nama"`
	Tipe   string  `json:"tipe"`
	Jumlah float64 `json:"jumlah"`
}
