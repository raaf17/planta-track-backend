package entity

import "time"

type Session struct {
	ID           string    `gorm:"column:id;primaryKey"`
	UserID       string    `gorm:"column:user_id"`
	RefreshToken string    `gorm:"column:refresh_token"`
	DeviceName   string    `gorm:"column:device_name"`
	DeviceOS     string    `gorm:"column:device_os"`
	IPAddress    string    `gorm:"column:ip_address"`
	UserAgent    string    `gorm:"column:user_agent"`
	FCMToken     string    `gorm:"column:fcm_token"`
	IsActive     bool      `gorm:"column:is_active"`
	ExpiresAt    time.Time `gorm:"column:expires_at"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`

	User *User `gorm:"foreignKey:UserID"`
}

func (Session) TableName() string { return "user_sessions" }
