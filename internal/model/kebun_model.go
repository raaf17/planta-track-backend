package model

import "time"

type CreateKebunRequest struct {
	Kode      string  `json:"kode"      validate:"required,max=20"`
	Nama      string  `json:"nama"      validate:"required,max=150"`
	Alamat    string  `json:"alamat"`
	LuasHa    float64 `json:"luas_ha"   validate:"omitempty,min=0"`
	Provinsi  string  `json:"provinsi"  validate:"omitempty,max=100"`
	Kabupaten string  `json:"kabupaten" validate:"omitempty,max=100"`
	Kecamatan string  `json:"kecamatan" validate:"omitempty,max=100"`
	Latitude  float64 `json:"latitude"  validate:"omitempty,min=-90,max=90"`
	Longitude float64 `json:"longitude" validate:"omitempty,min=-180,max=180"`
}

type UpdateKebunRequest struct {
	Nama      string  `json:"nama"      validate:"omitempty,max=150"`
	Alamat    string  `json:"alamat"`
	LuasHa    float64 `json:"luas_ha"`
	Provinsi  string  `json:"provinsi"`
	Kabupaten string  `json:"kabupaten"`
	Kecamatan string  `json:"kecamatan"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	IsActive  *bool   `json:"is_active"`
}

type KebunResponse struct {
	ID        string    `json:"id"`
	Kode      string    `json:"kode"`
	Nama      string    `json:"nama"`
	Alamat    string    `json:"alamat"`
	LuasHa    float64   `json:"luas_ha"`
	Provinsi  string    `json:"provinsi"`
	Kabupaten string    `json:"kabupaten"`
	Kecamatan string    `json:"kecamatan"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type KebunListRequest struct {
	Search   string `query:"search"`
	IsActive *bool  `query:"is_active"`
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
}
