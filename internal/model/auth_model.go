package model

import "time"

type LoginRequest struct {
	Username   string `json:"username"    validate:"required,min=3,max=50"`
	Password   string `json:"password"    validate:"required,min=6"`
	DeviceName string `json:"device_name"`
	DeviceOS   string `json:"device_os"`
	FCMToken   string `json:"fcm_token"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    time.Time    `json:"expires_at"`
	User         UserResponse `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password"     validate:"required"`
	NewPassword     string `json:"new_password"     validate:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type SessionResponse struct {
	ID         string    `json:"id"`
	DeviceName string    `json:"device_name"`
	DeviceOS   string    `json:"device_os"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type FCMTokenRequest struct {
	FCMToken string `json:"fcm_token" validate:"required"`
}
