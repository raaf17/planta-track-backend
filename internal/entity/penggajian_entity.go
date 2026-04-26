package entity

import "time"

type PenggajianStatus string

const (
	PenggajianDraft     PenggajianStatus = "draft"
	PenggajianApproved  PenggajianStatus = "approved"
	PenggajianPaid      PenggajianStatus = "paid"
	PenggajianCancelled PenggajianStatus = "cancelled"
)

type Penggajian struct {
	ID                 string           `gorm:"column:id;primaryKey"`
	UserID             string           `gorm:"column:user_id"`
	KebunID            string           `gorm:"column:kebun_id"`
	PeriodeBulan       int              `gorm:"column:periode_bulan"`
	PeriodeTahun       int              `gorm:"column:periode_tahun"`
	TotalHariKerja     int              `gorm:"column:total_hari_kerja"`
	TotalUpahAktivitas float64          `gorm:"column:total_upah_aktivitas"`
	TotalTunjangan     float64          `gorm:"column:total_tunjangan"`
	TotalPotongan      float64          `gorm:"column:total_potongan"`
	GajiBersih         float64          `gorm:"column:gaji_bersih"`
	Status             PenggajianStatus `gorm:"column:status"`
	ApprovedBy         string           `gorm:"column:approved_by"`
	ApprovedAt         *time.Time       `gorm:"column:approved_at"`
	PaidAt             *time.Time       `gorm:"column:paid_at"`
	SlipKey            string           `gorm:"column:slip_key"`
	Catatan            string           `gorm:"column:catatan"`
	CreatedAt          time.Time        `gorm:"column:created_at"`
	UpdatedAt          time.Time        `gorm:"column:updated_at"`

	User       *User                 `gorm:"foreignKey:UserID"`
	Kebun      *Kebun                `gorm:"foreignKey:KebunID"`
	Details    []PenggajianDetail    `gorm:"foreignKey:PenggajianID"`
	Components []PenggajianComponent `gorm:"foreignKey:PenggajianID"`
}

func (Penggajian) TableName() string { return "penggajian" }

type PenggajianDetail struct {
	ID             string    `gorm:"column:id;primaryKey"`
	PenggajianID   string    `gorm:"column:penggajian_id"`
	AktivitasID    string    `gorm:"column:aktivitas_id"`
	Tanggal        time.Time `gorm:"column:tanggal"`
	JenisAktivitas string    `gorm:"column:jenis_aktivitas"`
	Jumlah         float64   `gorm:"column:jumlah"`
	Satuan         string    `gorm:"column:satuan"`
	UpahPerSatuan  float64   `gorm:"column:upah_per_satuan"`
	Total          float64   `gorm:"column:total"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (PenggajianDetail) TableName() string { return "penggajian_detail" }

type PenggajianComponent struct {
	ID                 string    `gorm:"column:id;primaryKey"`
	PenggajianID       string    `gorm:"column:penggajian_id"`
	PayrollComponentID string    `gorm:"column:payroll_component_id"`
	Nama               string    `gorm:"column:nama"`
	Tipe               string    `gorm:"column:tipe"`
	Jumlah             float64   `gorm:"column:jumlah"`
	CreatedAt          time.Time `gorm:"column:created_at"`
}

func (PenggajianComponent) TableName() string { return "penggajian_components" }

type PenggajianFilter struct {
	UserID       string
	KebunID      string
	PeriodeBulan int
	PeriodeTahun int
	Status       PenggajianStatus
	Page         int
	Limit        int
}
