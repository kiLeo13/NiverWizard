package main

import (
	"context"
	"fmt"
	"log"
	"niverwizard/internal/config"
	"niverwizard/internal/database"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	if command == "help" || command == "--help" || command == "-h" {
		printUsage()
		return
	}

	if command == "create" {
		if len(args) == 0 {
			log.Fatal("usage: go run ./cmd/cli create <name> [sql|go]")
		}
		migType := "sql"
		if len(args) > 1 {
			migType = args[1]
		}
		if err := database.Create(args[0], migType); err != nil {
			log.Fatalf("create failed: %v", err)
		}
		return
	}

	cfg, err := config.LoadDatabase()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.NewSQLDB(cfg)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()

	if err := database.Run(context.Background(), db, cfg.Driver, command, args...); err != nil {
		log.Fatalf("migration %q failed: %v", command, err)
	}
}

func printUsage() {
	fmt.Println(`Usage:
  go run ./cmd/cli <command> [args]

Commands:
  up                   Migrate the DB to the most recent version available
  up-by-one            Migrate the DB up by 1
  up-to VERSION        Migrate the DB to a specific VERSION
  down                 Roll back the version by 1
  down-to VERSION      Roll back to a specific VERSION
  redo                 Re-run the latest migration
  reset                Roll back all migrations
  status               Dump the migration status for the current DB
  version              Print the current version of the database
  create NAME [sql|go] Create matching migration files in mysql/ and sqlite/

Environment Variables:
  DB_DRIVER            sqlite (default) | mysql
  SQLITE_PATH          Path to SQLite file (default: ./data/niverwizard.db)
  MYSQL_HOST           MySQL host (default: 127.0.0.1)
  MYSQL_PORT           MySQL port (default: 3306)
  MYSQL_DATABASE       MySQL database name (required when DB_DRIVER=mysql)
  MYSQL_USER           MySQL user (required when DB_DRIVER=mysql)
  MYSQL_PASSWORD       MySQL password`)
}
