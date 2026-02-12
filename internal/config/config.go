package config

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

type Config struct {
	Port      string
	Host      string
	ConnStrDB string
	JwtSecret string

	// SMTP settings (used for email verification codes).
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	// Background processing settings.
	BookingCleanupInterval time.Duration
	BookingPendingTTL      time.Duration
}

func NewConfig() *Config {
	cleanupInterval := getDurationEnv("BOOKING_CLEANUP_INTERVAL", 1*time.Minute)
	pendingTTL := getDurationEnv("BOOKING_PENDING_TTL", 15*time.Minute)

	return &Config{
		Port:                   os.Getenv("PORT"),
		Host:                   os.Getenv("HOST"),
		ConnStrDB:              os.Getenv("DATABASE_URL"),
		JwtSecret:              os.Getenv("JWT_SECRET"),
		SMTPHost:               os.Getenv("SMTP_HOST"),
		SMTPPort:               os.Getenv("SMTP_PORT"),
		SMTPUser:               os.Getenv("SMTP_USER"),
		SMTPPass:               os.Getenv("SMTP_PASS"),
		SMTPFrom:               os.Getenv("SMTP_FROM"),
		BookingCleanupInterval: cleanupInterval,
		BookingPendingTTL:      pendingTTL,
	}
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return fallback
	}
	return d
}

func (c *Config) Connect(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("postgres", c.ConnStrDB)
	if err != nil {
		return nil, fmt.Errorf("error connecting to database: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return db, nil
}
