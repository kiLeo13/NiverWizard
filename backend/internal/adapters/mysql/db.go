package mysql

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"niverwizard/internal/config"
)

func Open(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN))
	if err != nil {
		return nil, err
	}
	return db, nil
}
