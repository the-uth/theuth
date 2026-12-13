package models

import "time"

type Snapshot struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	SiteID    uint      `json:"site_id" gorm:"not null;index"`
	Content   string    `json:"content" gorm:"not null"`
	Hash      string    `json:"hash" gorm:"not null;index"`
	CreatedAt time.Time `json:"created_at"`
}
