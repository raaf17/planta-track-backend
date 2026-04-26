package entity

import "time"

type PetaKebun struct {
	ID         string    `gorm:"column:id;primaryKey"`
	KebunID    string    `gorm:"column:kebun_id"`
	Geometry   string    `gorm:"column:geometry;type:geometry(Polygon,4326)"`
	LuasCalcHa float64   `gorm:"column:luas_calc_ha"`
	CenterLat  float64   `gorm:"column:center_lat"`
	CenterLng  float64   `gorm:"column:center_lng"`
	ZoomLevel  int       `gorm:"column:zoom_level"`
	GeoJSON    string    `gorm:"column:geojson;type:jsonb"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`

	Kebun *Kebun `gorm:"foreignKey:KebunID"`
}

func (PetaKebun) TableName() string { return "peta_kebun" }

type PetaBlok struct {
	ID         string    `gorm:"column:id;primaryKey"`
	BlokID     string    `gorm:"column:blok_id"`
	KebunID    string    `gorm:"column:kebun_id"`
	Geometry   string    `gorm:"column:geometry;type:geometry(Polygon,4326)"`
	LuasCalcHa float64   `gorm:"column:luas_calc_ha"`
	GeoJSON    string    `gorm:"column:geojson;type:jsonb"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`

	Blok  *Blok  `gorm:"foreignKey:BlokID"`
	Kebun *Kebun `gorm:"foreignKey:KebunID"`
}

func (PetaBlok) TableName() string { return "peta_blok" }
