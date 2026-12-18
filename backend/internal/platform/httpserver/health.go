package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Pinger is anything that can check a dependency is reachable, such as the
// database pool. Using an interface lets tests swap in a fake.
type Pinger interface {
	Ping(ctx context.Context) error
}

// BuildInfo describes the running build, shown by the health endpoints.
type BuildInfo struct {
	Version string `json:"version"`
	Env     string `json:"env"`
}

type healthResponse struct {
	Status  string            `json:"status"`
	Version string            `json:"version"`
	Env     string            `json:"env"`
	Time    string            `json:"time"`
	Checks  map[string]string `json:"checks,omitempty"`
}

// liveness answers "is the process running?". It never touches the database,
// so a database outage does not make the platform restart the API.
func liveness(info BuildInfo, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, healthResponse{
			Status:  "ok",
			Version: info.Version,
			Env:     info.Env,
			Time:    now().UTC().Format(time.RFC3339),
		})
	}
}

// readiness answers "can the API serve requests?" by pinging the database.
// It returns 503 when a dependency is down. Error details are logged, not
// sent to the client.
func readiness(info BuildInfo, db Pinger, log *slog.Logger, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := healthResponse{
			Status:  "ok",
			Version: info.Version,
			Env:     info.Env,
			Time:    now().UTC().Format(time.RFC3339),
			Checks:  map[string]string{"database": "ok"},
		}
		code := http.StatusOK
		if err := db.Ping(ctx); err != nil {
			log.Warn("readiness check failed", "check", "database", "err", err)
			resp.Status = "unavailable"
			resp.Checks["database"] = "unavailable"
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, resp)
	}
}
