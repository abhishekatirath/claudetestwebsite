package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

const secret = "0123456789abcdef0123456789abcdef"

func TestParseDefaults(t *testing.T) {
	cfg, err := parse(env(map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": secret}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != "development" || cfg.Port != 8080 || cfg.LogLevel != "info" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if cfg.AccessTokenTTL != 15*time.Minute || cfg.RefreshTokenTTL != 720*time.Hour || cfg.CookieSecure {
		t.Errorf("unexpected auth defaults: %+v", cfg)
	}
	if cfg.ShutdownTimeout != 15*time.Second {
		t.Errorf("shutdown timeout = %v, want 15s", cfg.ShutdownTimeout)
	}
}

func TestParseValues(t *testing.T) {
	cfg, err := parse(env(map[string]string{
		"APP_ENV":              "production",
		"API_PORT":             "9090",
		"LOG_LEVEL":            "WARN",
		"DATABASE_URL":         "postgres://x",
		"JWT_SECRET":           secret,
		"CORS_ALLOWED_ORIGINS": "http://a.test, http://b.test ,",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.CookieSecure {
		t.Error("cookies must be secure in production")
	}
	if !cfg.IsProduction() || cfg.Port != 9090 || cfg.LogLevel != "warn" {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[1] != "http://b.test" {
		t.Errorf("CORS origins = %v", cfg.CORSOrigins)
	}
}

func TestParseErrors(t *testing.T) {
	_, err := parse(env(map[string]string{
		"APP_ENV":   "moon",
		"API_PORT":  "abc",
		"LOG_LEVEL": "loud",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"API_PORT", "APP_ENV", "LOG_LEVEL", "DATABASE_URL", "JWT_SECRET"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

func TestPlaceholderSecretRejected(t *testing.T) {
	_, err := parse(env(map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "replace-with-a-long-random-string-xxxxxxxx"}))
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %v", err)
	}
}

func TestInsecureCookiesRejectedInProduction(t *testing.T) {
	_, err := parse(env(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x", "JWT_SECRET": secret, "COOKIE_SECURE": "false"}))
	if err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("expected COOKIE_SECURE error, got %v", err)
	}
}
