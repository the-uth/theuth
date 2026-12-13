package database

import (
	"os"
	"path/filepath"

	"backend/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Connect(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&models.Site{}, &models.Snapshot{}, &models.Change{}, &models.Summary{}); err != nil {
		return nil, err
	}
	return db, nil
}
