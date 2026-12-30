package database

import (
	"database/sql"
	"fmt"
	"net"
	"niverwizard/internal/config"
	"os"
	"path/filepath"

	"github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

// NewSQLDB opens a standard *sql.DB connection for running migrations.
func NewSQLDB(cfg config.DatabaseConfig) (*sql.DB, error) {
	var driverName string
	var dsn string

	switch cfg.Driver {
	case "sqlite":
		if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite directory: %w", err)
		}
		driverName = "sqlite"
		dsn = fmt.Sprintf(
			"file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)",
			cfg.SQLitePath,
		)

	case "mysql":
		mysqlCfg := mysql.NewConfig()
		mysqlCfg.Net = "tcp"
		mysqlCfg.Addr = net.JoinHostPort(cfg.Host, cfg.Port)
		mysqlCfg.DBName = cfg.Name
		mysqlCfg.User = cfg.User
		mysqlCfg.Passwd = cfg.Password
		mysqlCfg.ParseTime = true
		mysqlCfg.MultiStatements = true

		driverName = "mysql"
		dsn = mysqlCfg.FormatDSN()

	default:
		return nil, fmt.Errorf("unsupported driver: %s", cfg.Driver)
	}

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s database: %w", cfg.Driver, err)
	}

	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping %s database: %w", cfg.Driver, err)
	}
	return db, nil
}
