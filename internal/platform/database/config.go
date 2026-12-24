package database

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultDBPort          = "5432"
	defaultSSLMode         = "disable"
	defaultTimeZone        = "UTC"
	defaultMaxOpenConns    = 25
	defaultMaxIdleConns    = 10
	defaultConnMaxLifetime = 5 * time.Minute
	defaultConnMaxIdleTime = 1 * time.Minute
	defaultLogLevel        = "warn"
	defaultMaxRetries      = 5
)

// Config holds PostgreSQL connection, pool, and retry settings.
type Config struct {
	DSN             string
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	SSLRootCert     string
	TimeZone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	LogLevel        string
	MaxRetries      int
}

// LoadConfigFromEnv builds a Config from environment variables with sensible defaults.
func LoadConfigFromEnv() Config {
	cfg := Config{
		DSN:             strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Host:            getEnvOrDefault("DB_HOST", "localhost"),
		Port:            getEnvOrDefault("DB_PORT", defaultDBPort),
		User:            strings.TrimSpace(os.Getenv("DB_USER")),
		Password:        os.Getenv("DB_PASSWORD"),
		DBName:          strings.TrimSpace(os.Getenv("DB_NAME")),
		SSLMode:         getEnvOrDefault("DB_SSLMODE", defaultSSLMode),
		SSLRootCert:     strings.TrimSpace(os.Getenv("DB_SSLROOTCERT")),
		TimeZone:        getEnvOrDefault("DB_TIMEZONE", defaultTimeZone),
		MaxOpenConns:    getEnvIntOrDefault("DB_MAX_OPEN_CONNS", defaultMaxOpenConns),
		MaxIdleConns:    getEnvIntOrDefault("DB_MAX_IDLE_CONNS", defaultMaxIdleConns),
		ConnMaxLifetime: getEnvDurationOrDefault("DB_CONN_MAX_LIFETIME", defaultConnMaxLifetime),
		ConnMaxIdleTime: getEnvDurationOrDefault("DB_CONN_MAX_IDLE_TIME", defaultConnMaxIdleTime),
		LogLevel:        getEnvOrDefault("DB_LOG_LEVEL", defaultLogLevel),
		MaxRetries:      getEnvIntOrDefault("DB_MAX_RETRIES", defaultMaxRetries),
	}
	return cfg
}

// WithDefaults returns a copy of Config with zero-value pool/retry fields populated.
func (c Config) WithDefaults() Config {
	if c.Port == "" {
		c.Port = defaultDBPort
	}
	if c.SSLMode == "" {
		c.SSLMode = defaultSSLMode
	}
	if c.TimeZone == "" {
		c.TimeZone = defaultTimeZone
	}
	if c.MaxOpenConns <= 0 {
		c.MaxOpenConns = defaultMaxOpenConns
	}
	if c.MaxIdleConns <= 0 {
		c.MaxIdleConns = defaultMaxIdleConns
	}
	if c.ConnMaxLifetime <= 0 {
		c.ConnMaxLifetime = defaultConnMaxLifetime
	}
	if c.ConnMaxIdleTime <= 0 {
		c.ConnMaxIdleTime = defaultConnMaxIdleTime
	}
	if c.LogLevel == "" {
		c.LogLevel = defaultLogLevel
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = defaultMaxRetries
	}
	return c
}

// Validate checks that either DSN or required PostgreSQL connection fields are provided.
func (c Config) Validate() error {
	if strings.TrimSpace(c.DSN) != "" {
		return nil
	}
	if strings.TrimSpace(c.Host) == "" {
		return errors.New("database config: host or DSN is required")
	}
	if strings.TrimSpace(c.User) == "" {
		return errors.New("database config: user or DSN is required")
	}
	if strings.TrimSpace(c.DBName) == "" {
		return errors.New("database config: dbname or DSN is required")
	}
	return nil
}

// EffectiveDSN returns DSN if set, or constructs a PostgreSQL DSN from individual fields.
func (c Config) EffectiveDSN() (string, error) {
	if err := c.Validate(); err != nil {
		return "", err
	}
	if strings.TrimSpace(c.DSN) != "" {
		return strings.TrimSpace(c.DSN), nil
	}

	c = c.WithDefaults()
	parts := []string{
		fmt.Sprintf("host=%s", c.Host),
		fmt.Sprintf("port=%s", c.Port),
		fmt.Sprintf("user=%s", c.User),
		fmt.Sprintf("dbname=%s", c.DBName),
		fmt.Sprintf("sslmode=%s", c.SSLMode),
		fmt.Sprintf("TimeZone=%s", c.TimeZone),
	}
	if c.Password != "" {
		parts = append(parts, fmt.Sprintf("password=%s", c.Password))
	}
	if c.SSLRootCert != "" {
		parts = append(parts, fmt.Sprintf("sslrootcert=%s", c.SSLRootCert))
	}
	return strings.Join(parts, " "), nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvIntOrDefault(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getEnvDurationOrDefault(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
