package models

import "time"

const (
	ChangePending    = "pending"
	ChangeProcessing = "processing"
	ChangeCompleted  = "completed"
	ChangeFailed     = "failed"
)

type Change struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	SiteID        uint      `json:"site_id" gorm:"not null;index"`
	OldSnapshotID uint      `json:"old_snapshot_id" gorm:"not null"`
	NewSnapshotID uint      `json:"new_snapshot_id" gorm:"not null"`
	Diff          string    `json:"diff" gorm:"not null"`
	Status        string    `json:"status" gorm:"not null;default:pending;index"`
	CreatedAt     time.Time `json:"created_at"`
}
