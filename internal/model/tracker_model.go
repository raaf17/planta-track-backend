package model

import "time"

type LocationRequest struct {
	Latitude  float64 `json:"latitude"  validate:"required,min=-90,max=90"`
	Longitude float64 `json:"longitude" validate:"required,min=-180,max=180"`
	Accuracy  float64 `json:"accuracy"`
	Altitude  float64 `json:"altitude"`
	Speed     float64 `json:"speed"`
	Bearing   float64 `json:"bearing"`
	Battery   int     `json:"battery"   validate:"omitempty,min=0,max=100"`
	Timestamp string  `json:"timestamp"`
}

type BulkLocationRequest struct {
	Items []LocationRequest `json:"items" validate:"required,min=1,max=500,dive"`
}

type LiveTrackerResponse struct {
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Accuracy  float64   `json:"accuracy"`
	Battery   int       `json:"battery"`
	IsInArea  bool      `json:"is_in_area"`
	KebunID   string    `json:"kebun_id,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TrackerHistoryResponse struct {
	UserID  string              `json:"user_id"`
	Date    string              `json:"date"`
	Points  []TrackPoint        `json:"points"`
	Summary TrackerDailySummary `json:"summary"`
}

type TrackPoint struct {
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Accuracy  float64   `json:"accuracy"`
	Battery   int       `json:"battery"`
	IsInArea  bool      `json:"is_in_area"`
	Timestamp time.Time `json:"timestamp"`
}

type TrackerDailySummary struct {
	TotalDistanceM   float64 `json:"total_distance_m"`
	TotalDurationMin int     `json:"total_duration_min"`
	TimeInAreaMin    int     `json:"time_in_area_min"`
	TotalPoints      int     `json:"total_points"`
}

type GeofenceCheckRequest struct {
	Latitude  float64 `json:"latitude"  validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	KebunID   string  `json:"kebun_id"  validate:"required,uuid"`
}

type GeofenceCheckResponse struct {
	IsInArea  bool    `json:"is_in_area"`
	Distance  float64 `json:"distance_m"`
	KebunID   string  `json:"kebun_id"`
	KebunNama string  `json:"kebun_nama"`
}
