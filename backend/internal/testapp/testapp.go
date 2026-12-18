// Package testapp builds the full API router on a fresh test database, so
// integration tests exercise the same wiring as cmd/api.
package testapp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/catalog"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpserver"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/ratelimit"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

// Secret is the JWT secret used in tests only.
const Secret = "test-only-secret-that-is-at-least-32-characters"

// FastPasswords keeps hashing quick in tests. Never use outside tests.
var FastPasswords = auth.PasswordParams{Memory: 64, Iterations: 1, Parallelism: 1, SaltLen: 16, KeyLen: 32}

// App is a running API backed by its own database.
type App struct {
	T       testing.TB
	Pool    *pgxpool.Pool
	Handler http.Handler
	Tokens  *auth.TokenIssuer
}

// Options tweak the app for a test.
type Options struct {
	// Limiter for register/login/refresh; nil means effectively unlimited.
	Limiter *ratelimit.Limiter
}

// New builds the app, skipping the test when TEST_DATABASE_URL is unset.
func New(t testing.TB, opt Options) *App {
	t.Helper()
	pool := testdb.New(t)
	tokens := auth.NewTokenIssuer(Secret, 15*time.Minute, nil)
	svc, err := auth.NewService(pool, tokens, 24*time.Hour, FastPasswords)
	if err != nil {
		t.Fatal(err)
	}
	lim := opt.Limiter
	if lim == nil {
		lim = ratelimit.New(time.Millisecond, 1000)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := httpserver.NewRouter(httpserver.Deps{
		Log: log, DB: pool, Build: httpserver.BuildInfo{Version: "test", Env: "test"},
		CORSOrigins: []string{"http://localhost:5173"}, Tokens: tokens,
		Modules: []httpserver.Module{
			auth.NewHandler(svc, log, false, lim),
			catalog.NewHandler(pool, log),
		},
	})
	return &App{T: t, Pool: pool, Handler: h, Tokens: tokens}
}

// Request is one call to the API.
type Request struct {
	Method string
	Path   string
	Body   any
	Token  string
	Cookie *http.Cookie
	Raw    string // sent as-is when set (for bad-JSON tests)
}

// Response is what the API sent back.
type Response struct {
	Code   int
	Header http.Header
	Body   map[string]any
	Raw    []byte
	rec    *httptest.ResponseRecorder
}

// Cookie returns a response cookie by name.
func (r *Response) Cookie(name string) *http.Cookie {
	for _, c := range r.rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// ErrorCode returns error.code from an error response.
func (r *Response) ErrorCode() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

// Do sends a request.
func (a *App) Do(req Request) *Response {
	a.T.Helper()
	var body io.Reader
	switch {
	case req.Raw != "":
		body = bytes.NewBufferString(req.Raw)
	case req.Body != nil:
		b, err := json.Marshal(req.Body)
		if err != nil {
			a.T.Fatal(err)
		}
		body = bytes.NewReader(b)
	}
	r := httptest.NewRequest(req.Method, req.Path, body)
	r.RemoteAddr = "192.0.2.10:1234"
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if req.Token != "" {
		r.Header.Set("Authorization", "Bearer "+req.Token)
	}
	if req.Cookie != nil {
		r.AddCookie(req.Cookie)
	}
	rec := httptest.NewRecorder()
	a.Handler.ServeHTTP(rec, r)
	out := &Response{Code: rec.Code, Header: rec.Header(), Raw: rec.Body.Bytes(), rec: rec}
	if len(out.Raw) > 0 {
		_ = json.Unmarshal(out.Raw, &out.Body)
	}
	return out
}

// Register signs up a student and returns the access token and response.
func (a *App) Register(email, password, name string) (string, *Response) {
	a.T.Helper()
	res := a.Do(Request{Method: http.MethodPost, Path: "/api/v1/auth/register",
		Body: map[string]string{"email": email, "password": password, "displayName": name}})
	if res.Code != http.StatusCreated {
		a.T.Fatalf("register %s: status %d body %s", email, res.Code, res.Raw)
	}
	return res.Body["accessToken"].(string), res
}

// Admin registers a user, grants the admin role and returns a fresh token.
func (a *App) Admin(email string) (string, uuid.UUID) {
	a.T.Helper()
	_, res := a.Register(email, "admin-password-123", "Admin")
	id := uuid.MustParse(res.Body["user"].(map[string]any)["id"].(string))
	if _, err := a.Pool.Exec(context.Background(),
		"INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE code = 'admin'", id); err != nil {
		a.T.Fatalf("grant admin: %v", err)
	}
	// Log in again so the new role comes from the database into the token.
	res = a.Do(Request{Method: http.MethodPost, Path: "/api/v1/auth/login",
		Body: map[string]string{"email": email, "password": "admin-password-123"}})
	if res.Code != http.StatusOK {
		a.T.Fatalf("admin login: status %d body %s", res.Code, res.Raw)
	}
	return res.Body["accessToken"].(string), id
}
