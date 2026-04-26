package entity

import "time"

type Blok struct {
	ID             string     `gorm:"column:id;primaryKey"`
	KebunID        string     `gorm:"column:kebun_id"`
	JenisTanamanID string     `gorm:"column:jenis_tanaman_id"`
	Kode           string     `gorm:"column:kode"`
	Nama           string     `gorm:"column:nama"`
	LuasHa         float64    `gorm:"column:luas_ha"`
	TahunTanam     int        `gorm:"column:tahun_tanam"`
	JumlahPohon    int        `gorm:"column:jumlah_pohon"`
	IsActive       bool       `gorm:"column:is_active"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
	DeletedAt      *time.Time `gorm:"column:deleted_at"`

	Kebun *Kebun `gorm:"foreignKey:KebunID"`
}

func (Blok) TableName() string { return "blok" }

type BlokFilter struct {
	KebunID  string
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}
