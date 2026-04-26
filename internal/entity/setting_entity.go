package entity

import "time"

type Setting struct {
	ID          string    `gorm:"column:id;primaryKey"`
	Key         string    `gorm:"column:key"`
	Value       string    `gorm:"column:value"`
	Description string    `gorm:"column:description"`
	GroupName   string    `gorm:"column:group_name"`
	IsPublic    bool      `gorm:"column:is_public"`
	UpdatedBy   string    `gorm:"column:updated_by"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Setting) TableName() string { return "system_settings" }
