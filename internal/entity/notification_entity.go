package entity

import "time"

type NotificationType string

const (
	NotifAbsensiCheckin     NotificationType = "absensi_checkin"
	NotifAbsensiCheckout    NotificationType = "absensi_checkout"
	NotifAbsensiApproval    NotificationType = "absensi_approval"
	NotifAktivitasApproval  NotificationType = "aktivitas_approval"
	NotifWOAssigned         NotificationType = "work_order_assigned"
	NotifWOReminder         NotificationType = "work_order_reminder"
	NotifPenggajianApproved NotificationType = "penggajian_approved"
	NotifPenggajianPaid     NotificationType = "penggajian_paid"
	NotifBroadcast          NotificationType = "broadcast"
	NotifSystem             NotificationType = "system"
)

type Notification struct {
	ID            string           `gorm:"column:id;primaryKey"`
	UserID        string           `gorm:"column:user_id"`
	Title         string           `gorm:"column:title"`
	Body          string           `gorm:"column:body"`
	Type          NotificationType `gorm:"column:type"`
	ReferenceID   string           `gorm:"column:reference_id"`
	ReferenceType string           `gorm:"column:reference_type"`
	Data          string           `gorm:"column:data;type:jsonb"`
	IsRead        bool             `gorm:"column:is_read"`
	ReadAt        *time.Time       `gorm:"column:read_at"`
	SentAt        *time.Time       `gorm:"column:sent_at"`
	CreatedAt     time.Time        `gorm:"column:created_at"`
}

func (Notification) TableName() string { return "notifications" }

type NotificationFilter struct {
	UserID string
	IsRead *bool
	Type   NotificationType
	Page   int
	Limit  int
}
