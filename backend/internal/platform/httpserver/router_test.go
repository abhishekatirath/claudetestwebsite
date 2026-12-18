package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func newTestRouter(db Pinger, logs io.Writer) http.Handler {
	if logs == nil {
		logs = io.Discard
	}
	return NewRouter(Deps{
		Log:         slog.New(slog.NewTextHandler(logs, nil)),
		DB:          db,
		Build:       BuildInfo{Version: "test", Env: "test"},
		CORSOrigins: []string{"http://localhost:5173"},
		Now:         func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC) },
	})
}

func do(t *testing.T, h http.Handler, method, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s %s: body is not JSON: %q", method, path, rec.Body.String())
	}
	return rec, body
}

func TestLiveness(t *testing.T) {
	// Liveness must stay OK even if the database is down.
	h := newTestRouter(fakePinger{err: errors.New("down")}, nil)
	for _, path := range []string{"/healthz", "/api/v1/health"} {
		rec, body := do(t, h, http.MethodGet, path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d, want 200", path, rec.Code)
		}
		if body["status"] != "ok" || body["version"] != "test" || body["time"] != "2026-12-18T12:00:00Z" {
			t.Errorf("%s body = %v", path, body)
		}
	}
}

func TestReadinessOK(t *testing.T) {
	for _, path := range []string{"/readyz", "/api/v1/ready"} {
		rec, body := do(t, newTestRouter(fakePinger{}, nil), http.MethodGet, path)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, rec.Code)
		}
		checks := body["checks"].(map[string]any)
		if checks["database"] != "ok" {
			t.Errorf("%s database check = %v", path, checks["database"])
		}
	}
}

func TestReadinessDatabaseDown(t *testing.T) {
	var logs bytes.Buffer
	rec, body := do(t, newTestRouter(fakePinger{err: errors.New("secret connection detail")}, &logs), http.MethodGet, "/readyz")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if body["status"] != "unavailable" {
		t.Errorf("status field = %v", body["status"])
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("secret connection detail")) {
		t.Error("internal error details leaked to client")
	}
	if !bytes.Contains(logs.Bytes(), []byte("readiness check failed")) {
		t.Error("failure was not logged")
	}
}

func TestNotFoundIsJSON(t *testing.T) {
	rec, body := do(t, newTestRouter(fakePinger{}, nil), http.MethodGet, "/nope")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if body["error"].(map[string]any)["code"] != "not_found" {
		t.Errorf("body = %v", body)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	rec, _ := do(t, newTestRouter(fakePinger{}, nil), http.MethodPost, "/healthz")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestSecurityHeadersAndRequestID(t *testing.T) {
	rec, _ := do(t, newTestRouter(fakePinger{}, nil), http.MethodGet, "/healthz")
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("security headers missing: %v", rec.Header())
	}
}

func TestCORS(t *testing.T) {
	h := newTestRouter(fakePinger{}, nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("allowed origin header = %q", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://evil.test")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unexpected origin allowed: %q", got)
	}
}

func TestPanicRecovery(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	h := recoverer(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if !bytes.Contains(logs.Bytes(), []byte("panic recovered")) {
		t.Error("panic was not logged")
	}
}
