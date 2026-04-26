package model

import "time"

type CheckInRequest struct {
	KebunID    string  `json:"kebun_id"   validate:"required,uuid"`
	BlokID     string  `json:"blok_id"    validate:"omitempty,uuid"`
	Latitude   float64 `json:"latitude"   validate:"required,min=-90,max=90"`
	Longitude  float64 `json:"longitude"  validate:"required,min=-180,max=180"`
	Accuracy   float64 `json:"accuracy"`
	FotoKey    string  `json:"foto_key"   validate:"required"`
	Keterangan string  `json:"keterangan"`
}

type CheckOutRequest struct {
	Latitude   float64 `json:"latitude"  validate:"required,min=-90,max=90"`
	Longitude  float64 `json:"longitude" validate:"required,min=-180,max=180"`
	Accuracy   float64 `json:"accuracy"`
	FotoKey    string  `json:"foto_key"`
	Keterangan string  `json:"keterangan"`
}

type AbsensiApprovalRequest struct {
	Status          string `json:"status"           validate:"required,oneof=approved rejected"`
	RejectionReason string `json:"rejection_reason" validate:"required_if=Status rejected"`
}

type AbsensiResponse struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	UserName         string     `json:"user_name"`
	KebunID          string     `json:"kebun_id"`
	KebunNama        string     `json:"kebun_nama"`
	BlokID           string     `json:"blok_id,omitempty"`
	Tanggal          string     `json:"tanggal"`
	Status           string     `json:"status"`
	ApprovalStatus   string     `json:"approval_status"`
	CheckinAt        *time.Time `json:"checkin_at,omitempty"`
	CheckinIsInArea  bool       `json:"checkin_is_in_area"`
	CheckinFotoURL   string     `json:"checkin_foto_url,omitempty"`
	CheckoutAt       *time.Time `json:"checkout_at,omitempty"`
	CheckoutIsInArea bool       `json:"checkout_is_in_area"`
	CheckoutFotoURL  string     `json:"checkout_foto_url,omitempty"`
	DurasiKerjaMenit int        `json:"durasi_kerja_menit"`
	OvertimeMenit    int        `json:"overtime_menit"`
	Keterangan       string     `json:"keterangan,omitempty"`
	RejectionReason  string     `json:"rejection_reason,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type AbsensiFilter struct {
	UserID         string `query:"user_id"`
	KebunID        string `query:"kebun_id"`
	Status         string `query:"status"`
	ApprovalStatus string `query:"approval_status"`
	TanggalFrom    string `query:"tanggal_from"`
	TanggalTo      string `query:"tanggal_to"`
	Page           int    `query:"page"`
	Limit          int    `query:"limit"`
}

type RekapBulananResponse struct {
	UserID            string  `json:"user_id"`
	UserName          string  `json:"user_name"`
	Bulan             int     `json:"bulan"`
	Tahun             int     `json:"tahun"`
	TotalHadir        int     `json:"total_hadir"`
	TotalIzin         int     `json:"total_izin"`
	TotalSakit        int     `json:"total_sakit"`
	TotalAlpha        int     `json:"total_alpha"`
	TotalLibur        int     `json:"total_libur"`
	TotalHariKerja    int     `json:"total_hari_kerja"`
	RataOvertimeMenit float64 `json:"rata_overtime_menit"`
}
