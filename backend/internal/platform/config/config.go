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

	JWTSecret       string        // signs access tokens; at least 32 characters
	AccessTokenTTL  time.Duration // lifetime of an access token
	RefreshTokenTTL time.Duration // lifetime of a refresh token (session length)
	CookieSecure    bool          // send cookies only over HTTPS (true outside development)

	// RegistrationMode is open (anyone can sign up) or invite (an invite code
	// is needed; used for the closed pilot, Day 60).
	RegistrationMode string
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

// Parse reads the configuration through get (used by the release preflight).
func Parse(get func(string) string) (Config, error) {
	return parse(get)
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

	cfg.JWTSecret = get("JWT_SECRET")
	if len(cfg.JWTSecret) < 32 || strings.HasPrefix(cfg.JWTSecret, "replace-with") {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be a random string of at least 32 characters"))
	}
	cfg.AccessTokenTTL, err = time.ParseDuration(orDefault(get("ACCESS_TOKEN_TTL"), "15m"))
	if err != nil || cfg.AccessTokenTTL < time.Minute || cfg.AccessTokenTTL > time.Hour {
		errs = append(errs, fmt.Errorf("ACCESS_TOKEN_TTL must be between 1m and 1h"))
	}
	cfg.RefreshTokenTTL, err = time.ParseDuration(orDefault(get("REFRESH_TOKEN_TTL"), "720h"))
	if err != nil || cfg.RefreshTokenTTL < time.Hour {
		errs = append(errs, fmt.Errorf("REFRESH_TOKEN_TTL must be at least 1h"))
	}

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

	cfg.CookieSecure = cfg.Env != "development" && cfg.Env != "test"
	if v := get("COOKIE_SECURE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("COOKIE_SECURE must be true or false"))
		}
		cfg.CookieSecure = b
	}
	if cfg.IsProduction() && !cfg.CookieSecure {
		errs = append(errs, fmt.Errorf("COOKIE_SECURE cannot be false in production"))
	}

	cfg.RegistrationMode = get("REGISTRATION_MODE")
	if cfg.RegistrationMode == "" {
		cfg.RegistrationMode = "open"
	}
	if cfg.RegistrationMode != "open" && cfg.RegistrationMode != "invite" {
		errs = append(errs, fmt.Errorf("REGISTRATION_MODE must be open or invite"))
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
