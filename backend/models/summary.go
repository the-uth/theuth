package models

import "time"

type Summary struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ChangeID  uint      `json:"change_id" gorm:"not null;uniqueIndex"`
	Summary   string    `json:"summary" gorm:"not null"`
	Details   string    `json:"details" gorm:"not null;type:text"`
	CreatedAt time.Time `json:"created_at"`
}
