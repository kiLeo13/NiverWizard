package sqlite

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"niverwizard/internal/config"
)

func Open(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(cfg.DSN))
	if err != nil {
		return nil, err
	}
	return db, nil
}
