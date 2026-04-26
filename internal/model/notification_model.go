package model

import "time"

type NotificationResponse struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Body          string     `json:"body"`
	Type          string     `json:"type"`
	ReferenceID   string     `json:"reference_id,omitempty"`
	ReferenceType string     `json:"reference_type,omitempty"`
	IsRead        bool       `json:"is_read"`
	ReadAt        *time.Time `json:"read_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type BroadcastRequest struct {
	Title     string   `json:"title"       validate:"required,max=200"`
	Body      string   `json:"body"        validate:"required"`
	RoleNames []string `json:"role_names"  validate:"omitempty"`
	UserIDs   []string `json:"user_ids"    validate:"omitempty,dive,uuid"`
}

type NotificationJob struct {
	Type        string            `json:"type"`
	UserIDs     []string          `json:"user_ids"`
	Title       string            `json:"title"`
	Body        string            `json:"body"`
	NotifType   string            `json:"notif_type"`
	ReferenceID string            `json:"reference_id"`
	Data        map[string]string `json:"data,omitempty"`
}
