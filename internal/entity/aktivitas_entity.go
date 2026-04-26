package entity

import "time"

type AktivitasStatus string

const (
	AktivitasDraft     AktivitasStatus = "draft"
	AktivitasSubmitted AktivitasStatus = "submitted"
	AktivitasApproved  AktivitasStatus = "approved"
	AktivitasRejected  AktivitasStatus = "rejected"
)

type Aktivitas struct {
	ID               string          `gorm:"column:id;primaryKey"`
	UserID           string          `gorm:"column:user_id"`
	KebunID          string          `gorm:"column:kebun_id"`
	BlokID           string          `gorm:"column:blok_id"`
	JenisAktivitasID string          `gorm:"column:jenis_aktivitas_id"`
	WorkOrderID      string          `gorm:"column:work_order_id"`
	Tanggal          time.Time       `gorm:"column:tanggal"`
	Jumlah           float64         `gorm:"column:jumlah"`
	Satuan           string          `gorm:"column:satuan"`
	UpahPerSatuan    float64         `gorm:"column:upah_per_satuan"`
	TotalUpah        float64         `gorm:"column:total_upah"`
	Keterangan       string          `gorm:"column:keterangan"`
	Status           AktivitasStatus `gorm:"column:status"`
	ApprovedBy       string          `gorm:"column:approved_by"`
	ApprovedAt       *time.Time      `gorm:"column:approved_at"`
	RejectionReason  string          `gorm:"column:rejection_reason"`
	CreatedAt        time.Time       `gorm:"column:created_at"`
	UpdatedAt        time.Time       `gorm:"column:updated_at"`
	DeletedAt        *time.Time      `gorm:"column:deleted_at"`

	User           *User           `gorm:"foreignKey:UserID"`
	Kebun          *Kebun          `gorm:"foreignKey:KebunID"`
	Blok           *Blok           `gorm:"foreignKey:BlokID"`
	JenisAktivitas *JenisAktivitas `gorm:"foreignKey:JenisAktivitasID"`
	Foto           []AktivitasFoto `gorm:"foreignKey:AktivitasID"`
}

func (Aktivitas) TableName() string { return "aktivitas_kebun" }

type AktivitasFoto struct {
	ID          string    `gorm:"column:id;primaryKey"`
	AktivitasID string    `gorm:"column:aktivitas_id"`
	FotoKey     string    `gorm:"column:foto_key"`
	Urutan      int       `gorm:"column:urutan"`
	Keterangan  string    `gorm:"column:keterangan"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (AktivitasFoto) TableName() string { return "aktivitas_foto" }

type AktivitasFilter struct {
	UserID           string
	KebunID          string
	BlokID           string
	JenisAktivitasID string
	WorkOrderID      string
	Status           AktivitasStatus
	TanggalFrom      *time.Time
	TanggalTo        *time.Time
	Page             int
	Limit            int
}
