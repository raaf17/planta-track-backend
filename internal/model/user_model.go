package model

import "time"

type CreateUserRequest struct {
	Name     string   `json:"name"     validate:"required,min=2,max=100"`
	Username string   `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email    string   `json:"email"    validate:"omitempty,email"`
	Phone    string   `json:"phone"    validate:"omitempty,max=20"`
	Password string   `json:"password" validate:"required,min=6"`
	Roles    []string `json:"roles"    validate:"required,min=1"`
}

type UpdateUserRequest struct {
	Name     string   `json:"name"     validate:"omitempty,min=2,max=100"`
	Email    string   `json:"email"    validate:"omitempty,email"`
	Phone    string   `json:"phone"    validate:"omitempty,max=20"`
	Roles    []string `json:"roles"    validate:"omitempty"`
	IsActive *bool    `json:"is_active"`
}

type UserResponse struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Username  string         `json:"username"`
	Email     string         `json:"email"`
	Phone     string         `json:"phone"`
	AvatarURL string         `json:"avatar_url,omitempty"`
	IsActive  bool           `json:"is_active"`
	Roles     []RoleResponse `json:"roles,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type RoleResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type UserListRequest struct {
	Search   string `query:"search"`
	RoleName string `query:"role"`
	IsActive *bool  `query:"is_active"`
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
}
