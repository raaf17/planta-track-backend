package model

import "time"

type SyncPushRequest struct {
	Absensi   []CreateAbsensiSyncItem  `json:"absensi,omitempty"`
	Aktivitas []CreateAktivitasRequest `json:"aktivitas,omitempty"`
	Locations []LocationRequest        `json:"locations,omitempty"`
}

type CreateAbsensiSyncItem struct {
	LocalID    string     `json:"local_id"`
	KebunID    string     `json:"kebun_id"   validate:"required,uuid"`
	BlokID     string     `json:"blok_id"`
	Tanggal    string     `json:"tanggal"    validate:"required"`
	Type       string     `json:"type"       validate:"required,oneof=checkin checkout"`
	Latitude   float64    `json:"latitude"   validate:"required"`
	Longitude  float64    `json:"longitude"  validate:"required"`
	Accuracy   float64    `json:"accuracy"`
	FotoKey    string     `json:"foto_key"`
	Keterangan string     `json:"keterangan"`
	Timestamp  *time.Time `json:"timestamp"`
}

type SyncPushResponse struct {
	ProcessedAbsensi   int      `json:"processed_absensi"`
	ProcessedAktivitas int      `json:"processed_aktivitas"`
	ProcessedLocations int      `json:"processed_locations"`
	Errors             []string `json:"errors,omitempty"`
}

type SyncPullRequest struct {
	LastSyncAt string `query:"last_sync_at"`
	KebunID    string `query:"kebun_id"`
}

type SyncPullResponse struct {
	WorkOrders []WorkOrderResponse `json:"work_orders"`
	Kebun      []KebunResponse     `json:"kebun"`
	SyncedAt   time.Time           `json:"synced_at"`
}

type SyncStatusResponse struct {
	PendingAbsensi   int `json:"pending_absensi"`
	PendingAktivitas int `json:"pending_aktivitas"`
	PendingLocations int `json:"pending_locations"`
}
