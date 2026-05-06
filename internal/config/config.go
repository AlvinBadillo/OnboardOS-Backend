package config

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Port             string
	DatabaseURL      string
	AppEnv           string
	StartupSeedMode  StartupSeedMode
	AuthSecret       string
	AuthTokenTTL     time.Duration
	AuthCookieName   string
	AuthCookieSecure bool
	DevAuthEnabled   bool
}

func Load() Config {
	cfg := Config{
		Port:             getenv("PORT", "8080"),
		DatabaseURL:      getenv("DATABASE_URL", ""),
		AppEnv:           getenv("APP_ENV", "development"),
		StartupSeedMode:  parseStartupSeedMode(getenv("STARTUP_SEED_MODE", string(StartupSeedModeFull))),
		AuthSecret:       getenv("AUTH_SECRET", ""),
		AuthCookieName:   getenv("AUTH_COOKIE_NAME", "onboardos_session"),
		AuthCookieSecure: false,
		DevAuthEnabled:   parseBoolEnv("DEV_AUTH_ENABLED", false),
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if raw := getenv("AUTH_TOKEN_TTL", "12h"); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil || ttl <= 0 {
			log.Fatal("AUTH_TOKEN_TTL must be a positive Go duration such as 12h")
		}
		cfg.AuthTokenTTL = ttl
	}
	if _, ok := os.LookupEnv("AUTH_COOKIE_SECURE"); ok {
		cfg.AuthCookieSecure = parseBoolEnv("AUTH_COOKIE_SECURE", false)
	} else {
		cfg.AuthCookieSecure = cfg.AppEnv == "production"
	}
	if cfg.AppEnv == "production" && cfg.AuthSecret == "" {
		log.Fatal("AUTH_SECRET is required when APP_ENV=production")
	}
	if cfg.AuthSecret == "" {
		secret, err := randomDevSecret()
		if err != nil {
			log.Fatalf("generate development auth secret: %v", err)
		}
		cfg.AuthSecret = secret
		log.Println("AUTH_SECRET is not set; generated an ephemeral development secret")
	}

	return cfg
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBoolEnv(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		log.Fatalf("%s must be a boolean value", key)
	}
	return value
}

func randomDevSecret() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func NewDBPool(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	// Sensible defaults; tune later based on load tests
	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("pgxpool new: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db ping: %w", err)
	}

	return pool, nil
}
