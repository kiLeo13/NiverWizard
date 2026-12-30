package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func Load() (*Config, error) {
	dbCfg, err := LoadDatabase()
	if err != nil {
		return nil, err
	}

	return &Config{
		Environment: reqEnv("GO_ENV"),

		Sess: SessionConfig{
			Expiration:     time.Duration(mapEnv("SESSION_EXP_MINS", strconv.Atoi)) * time.Minute,
			HardExpiration: time.Duration(mapEnv("SESSION_HARD_EXP_MINS", strconv.Atoi)) * time.Minute,
			TokenPepper:    []byte(getEnv("SESSION_TOKEN_PEPPER", "")),
			SlideThreshold: time.Duration(mapEnv("SESSION_SLIDE_THRESHOLD", strconv.Atoi)) * time.Minute,
		},

		HTTP: HTTPConfig{
			Addr:             getEnv("HTTP_ADDR", ":8080"),
			CDNBaseURL:       reqEnv("CDN_BASE_URL"),
			StaticBasePath:   getEnv("STATIC_BASE_PATH", "./.local/static"),
			MaxTextBodyBytes: 1024 * 16, // 16 KiB

			// Set to 22 MiB; the frontend will enforce 20 MiB limit.
			// This leaves some room for HTTP multipart overhead.
			MaxMultipartBodyBytes: 1024 * 1024 * 22,

			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},

		Database: dbCfg,

		BlobStore: BlobStoreConfig{
			LocalPath: getEnv("BLOBSTORE_LOCAL_PATH", "./.local/static"),
			S3Bucket:  getEnv("S3_BUCKET", ""),
			S3Region:  getEnv("S3_REGION", ""),
		},

		Places: PlacesConfig{
			APIKey:  reqEnv("API_PLACES_TOKEN"),
			Timeout: 5 * time.Second,
		},

		IDs: IDConfig{
			SnowflakeNodeID: 1,
			SnowflakeEpoch:  time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC).UnixMilli(),
		},

		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "INFO"),
		},
	}, nil
}

// LoadDatabase loads only database-related environment variables.
func LoadDatabase() (DatabaseConfig, error) {
	driver := strings.ToLower(getEnv("DB_DRIVER", "sqlite"))

	switch driver {
	case "sqlite", "sqlite3":
		return DatabaseConfig{
			Driver:     "sqlite",
			SQLitePath: getEnv("SQLITE_PATH", "./.local/data/niverwizard.db"),
		}, nil

	case "mysql":
		cfg := DatabaseConfig{
			Driver:   "mysql",
			Host:     getEnv("MYSQL_HOST", "127.0.0.1"),
			Port:     getEnv("MYSQL_PORT", "3306"),
			Name:     reqEnv("MYSQL_DATABASE"),
			User:     reqEnv("MYSQL_USER"),
			Password: reqEnv("MYSQL_PASSWORD"),
		}
		if cfg.Name == "" || cfg.User == "" {
			return DatabaseConfig{}, fmt.Errorf("MYSQL_DATABASE and MYSQL_USER are required when DB_DRIVER=mysql")
		}
		return cfg, nil

	default:
		return DatabaseConfig{}, fmt.Errorf("unsupported DB_DRIVER %q: must be sqlite or mysql", driver)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func reqEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		log.Fatalf("missing required env var %s", key)
	}
	return value
}

func mapEnv[T any](key string, mapper func(string) (T, error)) T {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		var zero T
		return zero
	}

	mapped, err := mapper(value)
	if err != nil {
		log.Fatalf("failed mapping %s to %s", value, key)
	}
	return mapped
}
