// Package config loads application settings from environment variables.
//
// All configuration (ports, database address, secrets) comes from the
// environment so that the same binary runs locally, in staging and in
// production. For local development a .env file is read if present; it is
// never committed to git.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every setting the API server needs.
type Config struct {
	Env             string        // development, test, staging or production
	Port            int           // HTTP port the API listens on
	LogLevel        string        // debug, info, warn or error
	DatabaseURL     string        // PostgreSQL connection string
	CORSOrigins     []string      // browser origins allowed to call the API
	ShutdownTimeout time.Duration // how long to wait for requests to finish on stop
}

// IsProduction reports whether the server runs in production.
func (c Config) IsProduction() bool { return c.Env == "production" }

// LoadDotEnv reads .env files for local development. Missing files are
// ignored. Values already set in the real environment always win.
func LoadDotEnv(paths ...string) {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
		}
	}
}

// FromEnv builds a Config from environment variables and validates it.
func FromEnv() (Config, error) {
	return parse(os.Getenv)
}

func parse(get func(string) string) (Config, error) {
	var errs []error

	cfg := Config{
		Env:         orDefault(get("APP_ENV"), "development"),
		LogLevel:    strings.ToLower(orDefault(get("LOG_LEVEL"), "info")),
		DatabaseURL: get("DATABASE_URL"),
		CORSOrigins: splitList(get("CORS_ALLOWED_ORIGINS")),
	}

	port, err := strconv.Atoi(orDefault(get("API_PORT"), "8080"))
	if err != nil || port < 1 || port > 65535 {
		errs = append(errs, fmt.Errorf("API_PORT must be a number between 1 and 65535"))
	}
	cfg.Port = port

	timeout, err := time.ParseDuration(orDefault(get("SHUTDOWN_TIMEOUT"), "15s"))
	if err != nil || timeout <= 0 {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration such as 15s"))
	}
	cfg.ShutdownTimeout = timeout

	switch cfg.Env {
	case "development", "test", "staging", "production":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be development, test, staging or production"))
	}

	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error"))
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, fmt.Errorf("DATABASE_URL is required"))
	}

	return cfg, errors.Join(errs...)
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
