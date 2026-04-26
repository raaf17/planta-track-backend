package entity

import "time"

type GPSTracking struct {
	ID        string    `gorm:"column:id;primaryKey"`
	UserID    string    `gorm:"column:user_id"`
	Latitude  float64   `gorm:"column:latitude"`
	Longitude float64   `gorm:"column:longitude"`
	Accuracy  float64   `gorm:"column:accuracy"`
	Altitude  float64   `gorm:"column:altitude"`
	Speed     float64   `gorm:"column:speed"`
	Bearing   float64   `gorm:"column:bearing"`
	Battery   int       `gorm:"column:battery"`
	IsInArea  bool      `gorm:"column:is_in_area"`
	KebunID   string    `gorm:"column:kebun_id"`
	BlokID    string    `gorm:"column:blok_id"`
	Timestamp time.Time `gorm:"column:timestamp"`
	CreatedAt time.Time `gorm:"column:created_at"`

	User *User `gorm:"foreignKey:UserID"`
}

func (GPSTracking) TableName() string { return "gps_tracking" }

type GPSDailySummary struct {
	ID               string     `gorm:"column:id;primaryKey"`
	UserID           string     `gorm:"column:user_id"`
	Tanggal          time.Time  `gorm:"column:tanggal"`
	TotalDistanceM   float64    `gorm:"column:total_distance_m"`
	TotalDurationMin int        `gorm:"column:total_duration_min"`
	FirstLocationAt  *time.Time `gorm:"column:first_location_at"`
	LastLocationAt   *time.Time `gorm:"column:last_location_at"`
	TotalPoints      int        `gorm:"column:total_points"`
	TimeInAreaMin    int        `gorm:"column:time_in_area_min"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
}

func (GPSDailySummary) TableName() string { return "gps_daily_summary" }

type TrackerFilter struct {
	UserID   string
	KebunID  string
	DateFrom *time.Time
	DateTo   *time.Time
	Page     int
	Limit    int
}
