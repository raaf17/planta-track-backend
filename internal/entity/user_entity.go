package entity

import "time"

type User struct {
	ID        string     `gorm:"column:id;primaryKey"`
	Name      string     `gorm:"column:name"`
	Username  string     `gorm:"column:username"`
	Email     string     `gorm:"column:email"`
	Phone     string     `gorm:"column:phone"`
	Password  string     `gorm:"column:password"`
	AvatarKey string     `gorm:"column:avatar_key"`
	IsActive  bool       `gorm:"column:is_active"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`

	Roles []Role `gorm:"many2many:user_roles"`
}

func (User) TableName() string { return "users" }

type UserFilter struct {
	Search   string
	RoleName string
	IsActive *bool
	Page     int
	Limit    int
}
