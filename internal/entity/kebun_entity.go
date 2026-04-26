package entity

import "time"

type Kebun struct {
	ID        string     `gorm:"column:id;primaryKey"`
	Kode      string     `gorm:"column:kode"`
	Nama      string     `gorm:"column:nama"`
	Alamat    string     `gorm:"column:alamat"`
	LuasHa    float64    `gorm:"column:luas_ha"`
	Provinsi  string     `gorm:"column:provinsi"`
	Kabupaten string     `gorm:"column:kabupaten"`
	Kecamatan string     `gorm:"column:kecamatan"`
	Latitude  float64    `gorm:"column:latitude"`
	Longitude float64    `gorm:"column:longitude"`
	IsActive  bool       `gorm:"column:is_active"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`

	Blok []Blok `gorm:"foreignKey:KebunID"`
}

func (Kebun) TableName() string { return "kebun" }

type KebunFilter struct {
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}
