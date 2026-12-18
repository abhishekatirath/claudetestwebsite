// Package logging creates the structured logger used across the backend.
//
// Logs are key=value text in development (easy to read in a terminal) and
// JSON in other environments (easy for log tools to search).
package logging

import (
	"io"
	"log/slog"
)

// New returns a slog.Logger for the given environment and level.
func New(w io.Writer, env, level string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}
	var h slog.Handler
	if env == "development" || env == "test" {
		h = slog.NewTextHandler(w, opts)
	} else {
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(h).With("service", "engineering-quest-api")
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
