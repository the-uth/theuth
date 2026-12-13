package models

import "time"

type Site struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	Name          string     `json:"name" gorm:"not null"`
	URL           string     `json:"url" gorm:"not null"`
	IsActive      bool       `json:"is_active" gorm:"not null;default:true"`
	CheckInterval int        `json:"check_interval" gorm:"not null;default:5"`
	LastCheckedAt *time.Time `json:"last_checked_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
