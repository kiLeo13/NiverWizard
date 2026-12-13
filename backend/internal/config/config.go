package config

import "time"

type Config struct {
	Environment string

	Sess      SessionConfig
	HTTP      HTTPConfig
	Database  DatabaseConfig
	BlobStore BlobStoreConfig
	Places    PlacesConfig
	IDs       IDConfig
	Logging   LoggingConfig
}

type SessionConfig struct {
	// Expiration is the sliding expiration (idle timeout) of a session.
	// It is extended whenever the session is renewed, provided the
	// HardExpiration limit has not been reached.
	Expiration time.Duration

	// HardExpiration is the absolute maximum lifetime of a session,
	// measured from its creation time. Unlike Expiration, it is never
	// extended, regardless of session activity.
	HardExpiration time.Duration

	TokenPepper    []byte
	SlideThreshold time.Duration
}

type PlacesConfig struct {
	APIKey  string
	Timeout time.Duration
}

type HTTPConfig struct {
	Addr                  string
	CDNBaseURL            string
	StaticBasePath        string
	MaxTextBodyBytes      int64
	MaxMultipartBodyBytes int64
	ReadHeaderTimeout     time.Duration
	ReadTimeout           time.Duration
	WriteTimeout          time.Duration
	IdleTimeout           time.Duration
}

type DatabaseConfig struct {
	Driver     string
	SQLitePath string
	Host       string
	Port       string
	Name       string
	User       string
	Password   string
}

type BlobStoreConfig struct {
	LocalPath string

	S3Bucket string
	S3Region string
}

type IDConfig struct {
	SnowflakeNodeID int64
	SnowflakeEpoch  int64
}

type LoggingConfig struct {
	Level string
}
