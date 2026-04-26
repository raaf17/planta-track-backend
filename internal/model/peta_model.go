package model

type CreatePetaKebunRequest struct {
	KebunID   string      `json:"kebun_id"  validate:"required,uuid"`
	GeoJSON   interface{} `json:"geojson"   validate:"required"`
	ZoomLevel int         `json:"zoom_level" validate:"omitempty,min=1,max=22"`
}

type CreatePetaBlokRequest struct {
	BlokID  string      `json:"blok_id"  validate:"required,uuid"`
	GeoJSON interface{} `json:"geojson"  validate:"required"`
}

type PetaKebunResponse struct {
	ID         string      `json:"id"`
	KebunID    string      `json:"kebun_id"`
	KebunNama  string      `json:"kebun_nama"`
	LuasCalcHa float64     `json:"luas_calc_ha"`
	CenterLat  float64     `json:"center_lat"`
	CenterLng  float64     `json:"center_lng"`
	ZoomLevel  int         `json:"zoom_level"`
	GeoJSON    interface{} `json:"geojson"`
}

type PetaFullResponse struct {
	Kebun []PetaKebunResponse `json:"kebun"`
	Blok  []PetaBlokResponse  `json:"blok"`
}

type PetaBlokResponse struct {
	ID         string      `json:"id"`
	BlokID     string      `json:"blok_id"`
	BlokNama   string      `json:"blok_nama"`
	KebunID    string      `json:"kebun_id"`
	LuasCalcHa float64     `json:"luas_calc_ha"`
	GeoJSON    interface{} `json:"geojson"`
}

type HeatmapRequest struct {
	KebunID     string `query:"kebun_id"     validate:"required,uuid"`
	TanggalFrom string `query:"tanggal_from"`
	TanggalTo   string `query:"tanggal_to"`
	Type        string `query:"type"         validate:"omitempty,oneof=absensi aktivitas tracker"`
}