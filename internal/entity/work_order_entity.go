package entity

import "time"

type WorkOrderStatus string
type WorkOrderPriority string

const (
	WOStatusDraft      WorkOrderStatus = "draft"
	WOStatusActive     WorkOrderStatus = "active"
	WOStatusInProgress WorkOrderStatus = "in_progress"
	WOStatusCompleted  WorkOrderStatus = "completed"
	WOStatusCancelled  WorkOrderStatus = "cancelled"

	WOPriorityLow    WorkOrderPriority = "low"
	WOPriorityNormal WorkOrderPriority = "normal"
	WOPriorityHigh   WorkOrderPriority = "high"
	WOPriorityUrgent WorkOrderPriority = "urgent"
)

type WorkOrder struct {
	ID               string            `gorm:"column:id;primaryKey"`
	KebunID          string            `gorm:"column:kebun_id"`
	BlokID           string            `gorm:"column:blok_id"`
	JenisAktivitasID string            `gorm:"column:jenis_aktivitas_id"`
	Kode             string            `gorm:"column:kode"`
	Judul            string            `gorm:"column:judul"`
	Deskripsi        string            `gorm:"column:deskripsi"`
	TargetJumlah     float64           `gorm:"column:target_jumlah"`
	Satuan           string            `gorm:"column:satuan"`
	Status           WorkOrderStatus   `gorm:"column:status"`
	Prioritas        WorkOrderPriority `gorm:"column:prioritas"`
	StartDate        time.Time         `gorm:"column:start_date"`
	EndDate          time.Time         `gorm:"column:end_date"`
	CreatedBy        string            `gorm:"column:created_by"`
	CreatedAt        time.Time         `gorm:"column:created_at"`
	UpdatedAt        time.Time         `gorm:"column:updated_at"`
	DeletedAt        *time.Time        `gorm:"column:deleted_at"`

	Kebun          *Kebun                `gorm:"foreignKey:KebunID"`
	Blok           *Blok                 `gorm:"foreignKey:BlokID"`
	JenisAktivitas *JenisAktivitas       `gorm:"foreignKey:JenisAktivitasID"`
	Assignments    []WorkOrderAssignment `gorm:"foreignKey:WorkOrderID"`
}

func (WorkOrder) TableName() string { return "work_orders" }

type WorkOrderAssignment struct {
	ID          string    `gorm:"column:id;primaryKey"`
	WorkOrderID string    `gorm:"column:work_order_id"`
	UserID      string    `gorm:"column:user_id"`
	AssignedBy  string    `gorm:"column:assigned_by"`
	AssignedAt  time.Time `gorm:"column:assigned_at"`

	User *User `gorm:"foreignKey:UserID"`
}

func (WorkOrderAssignment) TableName() string { return "work_order_assignments" }

type WorkOrderProgress struct {
	ID            string    `gorm:"column:id;primaryKey"`
	WorkOrderID   string    `gorm:"column:work_order_id"`
	UserID        string    `gorm:"column:user_id"`
	JumlahSelesai float64   `gorm:"column:jumlah_selesai"`
	Catatan       string    `gorm:"column:catatan"`
	FotoKey       string    `gorm:"column:foto_key"`
	ReportedAt    time.Time `gorm:"column:reported_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (WorkOrderProgress) TableName() string { return "work_order_progress" }

type WorkOrderFilter struct {
	KebunID   string
	BlokID    string
	Status    WorkOrderStatus
	Prioritas WorkOrderPriority
	UserID    string
	DateFrom  *time.Time
	DateTo    *time.Time
	Page      int
	Limit     int
}
