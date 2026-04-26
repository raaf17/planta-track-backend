package entity

import "time"

type SyncStatus string
type SyncEntityType string

const (
	SyncPending    SyncStatus = "pending"
	SyncProcessing SyncStatus = "processing"
	SyncSuccess    SyncStatus = "success"
	SyncFailed     SyncStatus = "failed"

	SyncEntityAbsensi   SyncEntityType = "absensi"
	SyncEntityAktivitas SyncEntityType = "aktivitas"
	SyncEntityTracker   SyncEntityType = "tracker"
)

type SyncLog struct {
	ID           string         `gorm:"column:id;primaryKey"`
	UserID       string         `gorm:"column:user_id"`
	EntityType   SyncEntityType `gorm:"column:entity_type"`
	EntityID     string         `gorm:"column:entity_id"`
	Payload      string         `gorm:"column:payload;type:jsonb"`
	Status       SyncStatus     `gorm:"column:status"`
	ErrorMessage string         `gorm:"column:error_message"`
	AttemptCount int            `gorm:"column:attempt_count"`
	SyncedAt     *time.Time     `gorm:"column:synced_at"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
}

func (SyncLog) TableName() string { return "sync_log" }
