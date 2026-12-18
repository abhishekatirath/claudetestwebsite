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
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/admin"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/assessment"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/catalog"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/interview"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/learner"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpserver"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/ratelimit"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/revision"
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
	// Clock controls the time seen by XP, streak, mission and test rules.
	Clock *Clock
}

// Clock is a test clock: the real time plus an offset.
type Clock struct {
	mu     sync.Mutex
	offset time.Duration
}

// Now returns the shifted time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().Add(c.offset)
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	c.offset += d
	c.mu.Unlock()
}

// Options tweak the app for a test.
type Options struct {
	// Limiter for register/login/refresh; nil means effectively unlimited.
	Limiter *ratelimit.Limiter
	// InviteOnly turns on invite-only registration (Day 60).
	InviteOnly bool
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
	svc.InviteOnly = opt.InviteOnly
	lim := opt.Limiter
	if lim == nil {
		lim = ratelimit.New(time.Millisecond, 1000)
	}
	log := slog.New(slog.NewTextHandler(testLog{t}, &slog.HandlerOptions{Level: slog.LevelError}))
	clock := &Clock{}
	tracker := &progress.Tracker{Now: clock.Now}
	h := httpserver.NewRouter(httpserver.Deps{
		Log: log, DB: pool, Build: httpserver.BuildInfo{Version: "test", Env: "test"},
		CORSOrigins: []string{"http://localhost:5173"}, Tokens: tokens,
		Modules: []httpserver.Module{
			auth.NewHandler(svc, log, false, lim),
			catalog.NewHandler(pool, log),
			content.NewHandler(pool, log),
			learner.NewHandler(pool, log),
			assessment.NewHandler(pool, log, tracker),
			progress.NewHandler(pool, log, tracker),
			revision.NewHandler(pool, log, tracker),
			admin.NewHandler(pool, log),
			interview.NewHandler(pool, log, tracker),
		},
	})
	return &App{T: t, Pool: pool, Handler: h, Tokens: tokens, Clock: clock}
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
	return a.UserWithRole(email, auth.RoleAdmin)
}

// UserWithRole registers a user, grants an extra role (author, reviewer or
// admin) and logs in again so the token carries it.
func (a *App) UserWithRole(email, role string) (string, uuid.UUID) {
	a.T.Helper()
	const pw = "staff-password-123"
	_, res := a.Register(email, pw, "Staff")
	id := uuid.MustParse(res.Body["user"].(map[string]any)["id"].(string))
	if _, err := a.Pool.Exec(context.Background(),
		"INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE code = $2", id, role); err != nil {
		a.T.Fatalf("grant %s: %v", role, err)
	}
	res = a.Do(Request{Method: http.MethodPost, Path: "/api/v1/auth/login",
		Body: map[string]string{"email": email, "password": pw}})
	if res.Code != http.StatusOK {
		a.T.Fatalf("staff login: status %d body %s", res.Code, res.Raw)
	}
	return res.Body["accessToken"].(string), id
}

// TopicID returns the id of a seeded topic by slug.
func (a *App) TopicID(slug string) string {
	a.T.Helper()
	var id string
	if err := a.Pool.QueryRow(context.Background(), "SELECT id::text FROM topics WHERE slug = $1", slug).Scan(&id); err != nil {
		a.T.Fatalf("topic %s: %v", slug, err)
	}
	return id
}

// Exec runs SQL directly (for test setup only).
func (a *App) Exec(sql string, args ...any) {
	a.T.Helper()
	if _, err := a.Pool.Exec(context.Background(), sql, args...); err != nil {
		a.T.Fatalf("exec %q: %v", sql, err)
	}
}

// testLog sends server error logs to the test output, so a 500 shows its cause.
type testLog struct{ t testing.TB }

func (l testLog) Write(p []byte) (int, error) {
	l.t.Log(string(bytes.TrimSpace(p)))
	return len(p), nil
}
