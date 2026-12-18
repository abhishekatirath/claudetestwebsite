package httpserver

import (
	"net/http"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
)

func writeJSON(w http.ResponseWriter, status int, v any) { httpx.JSON(w, status, v) }

// WriteError sends a consistent JSON error without leaking internal details.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	httpx.Error(w, status, code, message)
}
