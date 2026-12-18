package auth_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/ratelimit"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type R = testapp.Request

func TestRegisterLoginMe(t *testing.T) {
	app := testapp.New(t, testapp.Options{})

	tok, res := app.Register("Asha@Example.com", "a-long-password", "  Asha  ")
	user := res.Body["user"].(map[string]any)
	if user["email"] != "asha@example.com" || user["displayName"] != "Asha" {
		t.Errorf("user = %v", user)
	}
	if roles := user["roles"].([]any); len(roles) != 1 || roles[0] != "student" {
		t.Errorf("roles = %v", roles)
	}
	if strings.Contains(string(res.Raw), "password") || strings.Contains(string(res.Raw), "argon2") {
		t.Error("response leaks password data")
	}
	c := res.Cookie(auth.RefreshCookie)
	if c == nil || !c.HttpOnly || c.Path != "/api/v1/auth" || c.SameSite != http.SameSiteStrictMode || c.Value == "" {
		t.Fatalf("refresh cookie = %+v", c)
	}

	// The stored refresh token is a hash, never the raw cookie value.
	var n int
	_ = app.Pool.QueryRow(context.Background(), "SELECT count(*) FROM refresh_tokens WHERE token_hash = convert_to($1, 'UTF8')", c.Value).Scan(&n)
	if n != 0 {
		t.Error("raw refresh token stored in database")
	}

	me := app.Do(R{Method: "GET", Path: "/api/v1/me", Token: tok})
	if me.Code != 200 {
		t.Fatalf("me: %d %s", me.Code, me.Raw)
	}
	prof := me.Body["profile"].(map[string]any)
	if prof["onboardingStep"] == "" || prof["timeZone"] != "Asia/Kolkata" {
		t.Errorf("profile = %v", prof)
	}

	// Login is case-insensitive on email.
	login := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": "ASHA@example.com", "password": "a-long-password"}})
	if login.Code != 200 || login.Body["accessToken"] == "" {
		t.Fatalf("login: %d %s", login.Code, login.Raw)
	}

	// Register writes an audit entry.
	_ = app.Pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_log WHERE action = 'user.register'").Scan(&n)
	if n != 1 {
		t.Errorf("audit rows = %d, want 1", n)
	}
}

func TestMeRequiresLogin(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	if res := app.Do(R{Method: "GET", Path: "/api/v1/me"}); res.Code != 401 || res.ErrorCode() != "unauthenticated" {
		t.Errorf("anonymous me: %d %s", res.Code, res.Raw)
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/me", Token: "garbage"}); res.Code != 401 || res.ErrorCode() != "invalid_token" {
		t.Errorf("bad token me: %d %s", res.Code, res.Raw)
	}
}

func TestRegisterValidation(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	app.Register("taken@example.com", "a-long-password", "First")

	cases := []struct {
		name string
		req  R
		code int
		err  string
	}{
		{"duplicate email any case", R{Body: map[string]string{"email": "TAKEN@example.com", "password": "a-long-password", "displayName": "X"}}, 409, "email_taken"},
		{"bad email", R{Body: map[string]string{"email": "not-an-email", "password": "a-long-password", "displayName": "X"}}, 422, "validation_failed"},
		{"short password", R{Body: map[string]string{"email": "a@example.com", "password": "short", "displayName": "X"}}, 422, "validation_failed"},
		{"blank password", R{Body: map[string]string{"email": "a@example.com", "password": "            ", "displayName": "X"}}, 422, "validation_failed"},
		{"blank name", R{Body: map[string]string{"email": "a@example.com", "password": "a-long-password", "displayName": "   "}}, 422, "validation_failed"},
		{"unknown field", R{Body: map[string]any{"email": "a@example.com", "password": "a-long-password", "displayName": "X", "roles": []string{"admin"}}}, 400, "invalid_json"},
		{"broken json", R{Raw: "{"}, 400, "invalid_json"},
	}
	for _, c := range cases {
		c.req.Method, c.req.Path = "POST", "/api/v1/auth/register"
		res := app.Do(c.req)
		if res.Code != c.code || res.ErrorCode() != c.err {
			t.Errorf("%s: %d %s, want %d %s", c.name, res.Code, res.Raw, c.code, c.err)
		}
	}
}

func TestLoginFailures(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	app.Register("ravi@example.com", "a-long-password", "Ravi")

	wrong := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": "ravi@example.com", "password": "not-the-password"}})
	unknown := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": "nobody@example.com", "password": "not-the-password"}})
	for _, res := range []*testapp.Response{wrong, unknown} {
		if res.Code != 401 || res.ErrorCode() != "invalid_credentials" {
			t.Errorf("login: %d %s", res.Code, res.Raw)
		}
	}
	// Same message either way, so emails cannot be discovered.
	if string(wrong.Raw) != string(unknown.Raw) {
		t.Errorf("responses differ: %s vs %s", wrong.Raw, unknown.Raw)
	}

	if _, err := app.Pool.Exec(context.Background(), "UPDATE users SET status = 'suspended' WHERE email = 'ravi@example.com'"); err != nil {
		t.Fatal(err)
	}
	res := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": "ravi@example.com", "password": "a-long-password"}})
	if res.Code != 403 || res.ErrorCode() != "account_disabled" {
		t.Errorf("suspended login: %d %s", res.Code, res.Raw)
	}
}

func TestRefreshRotationAndReuse(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	_, reg := app.Register("meera@example.com", "a-long-password", "Meera")
	first := reg.Cookie(auth.RefreshCookie)

	// Refresh rotates: new access token and new cookie.
	r1 := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh", Cookie: first})
	if r1.Code != 200 {
		t.Fatalf("refresh: %d %s", r1.Code, r1.Raw)
	}
	second := r1.Cookie(auth.RefreshCookie)
	if second == nil || second.Value == first.Value {
		t.Fatal("refresh token was not rotated")
	}
	if me := app.Do(R{Method: "GET", Path: "/api/v1/me", Token: r1.Body["accessToken"].(string)}); me.Code != 200 {
		t.Errorf("new access token rejected: %d", me.Code)
	}

	// Re-using the old token is treated as theft: the whole family is revoked,
	// so the newer token stops working too.
	reuse := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh", Cookie: first})
	if reuse.Code != 401 || reuse.ErrorCode() != "invalid_refresh" {
		t.Fatalf("reuse: %d %s", reuse.Code, reuse.Raw)
	}
	if c := reuse.Cookie(auth.RefreshCookie); c == nil || c.MaxAge >= 0 {
		t.Error("cookie not cleared after failed refresh")
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh", Cookie: second}); res.Code != 401 {
		t.Errorf("family not revoked: second token still works (%d)", res.Code)
	}

	// No cookie or a made-up cookie fails cleanly.
	if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh"}); res.Code != 401 {
		t.Errorf("no cookie: %d", res.Code)
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh", Cookie: &http.Cookie{Name: auth.RefreshCookie, Value: "made-up"}}); res.Code != 401 {
		t.Errorf("made-up cookie: %d", res.Code)
	}
}

func TestLogout(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	_, reg := app.Register("kiran@example.com", "a-long-password", "Kiran")
	c := reg.Cookie(auth.RefreshCookie)

	out := app.Do(R{Method: "POST", Path: "/api/v1/auth/logout", Cookie: c})
	if out.Code != 204 {
		t.Fatalf("logout: %d", out.Code)
	}
	if cleared := out.Cookie(auth.RefreshCookie); cleared == nil || cleared.MaxAge >= 0 {
		t.Error("logout did not clear the cookie")
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh", Cookie: c}); res.Code != 401 {
		t.Errorf("refresh after logout: %d", res.Code)
	}
	// Logging out without a cookie is harmless.
	if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/logout"}); res.Code != 204 {
		t.Errorf("logout without cookie: %d", res.Code)
	}
}

func TestLoginRateLimited(t *testing.T) {
	app := testapp.New(t, testapp.Options{Limiter: ratelimit.New(time.Hour, 3)})
	body := map[string]string{"email": "x@example.com", "password": "whatever-password"}
	for i := range 3 {
		if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: body}); res.Code != 401 {
			t.Fatalf("attempt %d: %d", i+1, res.Code)
		}
	}
	res := app.Do(R{Method: "POST", Path: "/api/v1/auth/login", Body: body})
	if res.Code != 429 || res.ErrorCode() != "rate_limited" || res.Header.Get("Retry-After") == "" {
		t.Errorf("4th attempt: %d %s headers %v", res.Code, res.Raw, res.Header)
	}
	// Page loads refresh the session; that must not be blocked by failed logins.
	for range 10 {
		if res := app.Do(R{Method: "POST", Path: "/api/v1/auth/refresh"}); res.Code != 401 {
			t.Fatalf("refresh after login limit: %d", res.Code)
		}
	}
}

func TestStudentCannotChangeOwnRole(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	tok, _ := app.Register("sneaky@example.com", "a-long-password", "Sneaky")
	res := app.Do(R{Method: "POST", Path: "/api/v1/admin/exams", Token: tok, Body: map[string]any{"code": "X", "slug": "x", "name": "X", "shortName": "X"}})
	if res.Code != 403 || res.ErrorCode() != "forbidden" {
		t.Errorf("student admin call: %d %s", res.Code, res.Raw)
	}
}
