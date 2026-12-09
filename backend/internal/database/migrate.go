package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/mysql/*.sql migrations/sqlite/*.sql
var files embed.FS

func dialectAndDir(driver string) (string, string, error) {
	switch driver {
	case "mysql":
		return "mysql", "migrations/mysql", nil
	case "sqlite", "sqlite3":
		return "sqlite3", "migrations/sqlite", nil
	default:
		return "", "", fmt.Errorf("unsupported driver: %s", driver)
	}
}

// Run executes a goose migration command against the provided database connection.
func Run(ctx context.Context, db *sql.DB, driver, command string, args ...string) error {
	dialect, dir, err := dialectAndDir(driver)
	if err != nil {
		return err
	}

	goose.SetBaseFS(files)
	if err := goose.SetDialect(dialect); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	switch command {
	case "up":
		return goose.UpContext(ctx, db, dir)

	case "up-by-one":
		return goose.UpByOneContext(ctx, db, dir)

	case "up-to":
		version, err := parseVersionArg(command, args)
		if err != nil {
			return err
		}
		return goose.UpToContext(ctx, db, dir, version)

	case "down":
		return goose.DownContext(ctx, db, dir)

	case "down-to":
		version, err := parseVersionArg(command, args)
		if err != nil {
			return err
		}
		return goose.DownToContext(ctx, db, dir, version)

	case "redo":
		return goose.RedoContext(ctx, db, dir)

	case "reset":
		return goose.ResetContext(ctx, db, dir)

	case "status":
		return goose.StatusContext(ctx, db, dir)

	case "version":
		return goose.VersionContext(ctx, db, dir)

	default:
		return fmt.Errorf("unknown migration command %q", command)
	}
}

// Create generates matching timestamped migration files in both mysql/ and sqlite/.
func Create(name, migrationType string) error {
	if migrationType == "" {
		migrationType = "sql"
	}

	for _, driver := range []string{"mysql", "sqlite"} {
		_, dir, err := dialectAndDir(driver)
		if err != nil {
			return err
		}
		diskDir := filepath.Join("internal", "database", dir)
		if err := os.MkdirAll(diskDir, 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", diskDir, err)
		}
		if err := goose.Create(nil, diskDir, name, migrationType); err != nil {
			return fmt.Errorf("create %s migration: %w", driver, err)
		}
	}

	return nil
}

func parseVersionArg(command string, args []string) (int64, error) {
	if len(args) == 0 {
		return 0, fmt.Errorf("%s requires a target version argument", command)
	}
	v, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid version %q for %s: %w", args[0], command, err)
	}
	return v, nil
}
