package entity

import "time"

type JenisAktivitas struct {
	ID           string     `gorm:"column:id;primaryKey"`
	Kode         string     `gorm:"column:kode"`
	Nama         string     `gorm:"column:nama"`
	Satuan       string     `gorm:"column:satuan"`
	MerlukanFoto bool       `gorm:"column:memerlukan_foto"`
	IsActive     bool       `gorm:"column:is_active"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at"`
}

func (JenisAktivitas) TableName() string { return "jenis_aktivitas" }

type JenisAktivitasFilter struct {
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}
