package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds application configuration loaded from the environment.
type Config struct {
	HTTPPort string
	Log      LogConfig
	DB       DBConfig
	JWT      JWTConfig
}

// LogConfig configures structured logging.
type LogConfig struct {
	// Level: debug | info | warn | error
	Level string
	// Format: text (dev-friendly) | json (production)
	Format string
}

// DBConfig configures the database adapter.
type DBConfig struct {
	// Driver selects the store implementation: "postgres" (default).
	// Future: "mysql", "supabase", etc.
	Driver   string
	DSN      string
	MaxConns int
}

// JWTConfig configures access token signing and lifetime.
type JWTConfig struct {
	Secret   string
	Issuer   string
	TTL      time.Duration
	Audience string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	ttlHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "24"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_TTL_HOURS: %w", err)
	}
	maxConns, err := strconv.Atoi(getEnv("DB_MAX_CONNS", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_CONNS: %w", err)
	}

	cfg := &Config{
		HTTPPort: getEnv("HTTP_PORT", "8080"),
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "text"),
		},
		DB: DBConfig{
			Driver:   getEnv("DB_DRIVER", "postgres"),
			DSN:      getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/boilerplate?sslmode=disable"),
			MaxConns: maxConns,
		},
		JWT: JWTConfig{
			Secret:   getEnv("JWT_SECRET", "change-me-in-production"),
			Issuer:   getEnv("JWT_ISSUER", "goa-boilerplate"),
			TTL:      time.Duration(ttlHours) * time.Hour,
			Audience: getEnv("JWT_AUDIENCE", "goa-boilerplate"),
		},
	}

	if cfg.JWT.Secret == "" || cfg.JWT.Secret == "change-me-in-production" {
		// Allow default in development; warn via empty check only if truly empty.
		if cfg.JWT.Secret == "" {
			return nil, fmt.Errorf("JWT_SECRET is required")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
