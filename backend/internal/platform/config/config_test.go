package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestParseDefaults(t *testing.T) {
	cfg, err := parse(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != "development" || cfg.Port != 8080 || cfg.LogLevel != "info" {
		t.Errorf("unexpected defaults: %+v", cfg)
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
		"CORS_ALLOWED_ORIGINS": "http://a.test, http://b.test ,",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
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
	for _, want := range []string{"API_PORT", "APP_ENV", "LOG_LEVEL", "DATABASE_URL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}
