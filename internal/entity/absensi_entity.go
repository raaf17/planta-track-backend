package entity

import "time"

type AbsensiStatus string
type AbsensiApprovalStatus string

const (
	AbsensiStatusHadir   AbsensiStatus = "hadir"
	AbsensiStatusIzin    AbsensiStatus = "izin"
	AbsensiStatusSakit   AbsensiStatus = "sakit"
	AbsensiStatusAlpha   AbsensiStatus = "alpha"
	AbsensiStatusLibur   AbsensiStatus = "libur"
	AbsensiStatusPending AbsensiStatus = "pending"

	AbsensiApprovalPending  AbsensiApprovalStatus = "pending"
	AbsensiApprovalApproved AbsensiApprovalStatus = "approved"
	AbsensiApprovalRejected AbsensiApprovalStatus = "rejected"
)

type Absensi struct {
	ID             string                `gorm:"column:id;primaryKey"`
	UserID         string                `gorm:"column:user_id"`
	KebunID        string                `gorm:"column:kebun_id"`
	BlokID         string                `gorm:"column:blok_id"`
	Tanggal        time.Time             `gorm:"column:tanggal"`
	Status         AbsensiStatus         `gorm:"column:status"`
	ApprovalStatus AbsensiApprovalStatus `gorm:"column:approval_status"`

	CheckinAt         *time.Time `gorm:"column:checkin_at"`
	CheckinLat        float64    `gorm:"column:checkin_lat"`
	CheckinLng        float64    `gorm:"column:checkin_lng"`
	CheckinAccuracy   float64    `gorm:"column:checkin_accuracy"`
	CheckinFotoKey    string     `gorm:"column:checkin_foto_key"`
	CheckinIsInArea   bool       `gorm:"column:checkin_is_in_area"`
	CheckinKeterangan string     `gorm:"column:checkin_keterangan"`

	CheckoutAt         *time.Time `gorm:"column:checkout_at"`
	CheckoutLat        float64    `gorm:"column:checkout_lat"`
	CheckoutLng        float64    `gorm:"column:checkout_lng"`
	CheckoutAccuracy   float64    `gorm:"column:checkout_accuracy"`
	CheckoutFotoKey    string     `gorm:"column:checkout_foto_key"`
	CheckoutIsInArea   bool       `gorm:"column:checkout_is_in_area"`
	CheckoutKeterangan string     `gorm:"column:checkout_keterangan"`

	ApprovedBy       string     `gorm:"column:approved_by"`
	ApprovedAt       *time.Time `gorm:"column:approved_at"`
	RejectionReason  string     `gorm:"column:rejection_reason"`
	Keterangan       string     `gorm:"column:keterangan"`
	DurasiKerjaMenit int        `gorm:"column:durasi_kerja_menit"`
	OvertimeMenit    int        `gorm:"column:overtime_menit"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`

	User  *User  `gorm:"foreignKey:UserID"`
	Kebun *Kebun `gorm:"foreignKey:KebunID"`
	Blok  *Blok  `gorm:"foreignKey:BlokID"`
}

func (Absensi) TableName() string { return "absensi" }

type AbsensiFilter struct {
	UserID         string
	KebunID        string
	BlokID         string
	Status         AbsensiStatus
	ApprovalStatus AbsensiApprovalStatus
	TanggalFrom    *time.Time
	TanggalTo      *time.Time
	Page           int
	Limit          int
}
