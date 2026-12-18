package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var fastPw = PasswordParams{Memory: 64, Iterations: 1, Parallelism: 1, SaltLen: 16, KeyLen: 32}

const testSecret = "unit-test-secret-that-is-at-least-32-chars"

func TestPasswordHashAndVerify(t *testing.T) {
	h, err := HashPassword("correct horse battery", fastPw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("unexpected hash format: %s", h)
	}
	if strings.Contains(h, "correct horse") {
		t.Error("hash contains the password")
	}
	ok, err := VerifyPassword("correct horse battery", h)
	if err != nil || !ok {
		t.Errorf("correct password rejected: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword("wrong horse battery", h)
	if err != nil || ok {
		t.Errorf("wrong password accepted: ok=%v err=%v", ok, err)
	}
	h2, _ := HashPassword("correct horse battery", fastPw)
	if h == h2 {
		t.Error("same password gave the same hash; salt is not random")
	}
}

func TestVerifyPasswordRejectsBadHash(t *testing.T) {
	for _, bad := range []string{"", "plain", "$argon2i$v=19$m=64,t=1,p=1$c2FsdA$aGFzaA", "$argon2id$v=19$m=x$a$b"} {
		if ok, err := VerifyPassword("pw", bad); ok || err == nil {
			t.Errorf("hash %q: ok=%v err=%v, want error", bad, ok, err)
		}
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	ti := NewTokenIssuer(testSecret, 15*time.Minute, nil)
	id := uuid.New()
	tok, exp, err := ti.Issue(id, []string{RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Until(exp); d < 14*time.Minute || d > 16*time.Minute {
		t.Errorf("expiry %v not about 15 minutes away", d)
	}
	c, err := ti.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := c.UserID(); got != id || len(c.Roles) != 1 || c.Roles[0] != RoleStudent {
		t.Errorf("claims = %+v", c)
	}
}

func TestAccessTokenRejected(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	ti := NewTokenIssuer(testSecret, 15*time.Minute, func() time.Time { return now })
	tok, _, _ := ti.Issue(uuid.New(), nil)

	later := NewTokenIssuer(testSecret, 15*time.Minute, func() time.Time { return now.Add(16 * time.Minute) })
	if _, err := later.Parse(tok); err == nil {
		t.Error("expired token accepted")
	}
	other := NewTokenIssuer("a-completely-different-secret-of-32+chars", 15*time.Minute, func() time.Time { return now })
	if _, err := other.Parse(tok); err == nil {
		t.Error("token signed with another secret accepted")
	}
	if _, err := ti.Parse(tok[:len(tok)-2] + "xx"); err == nil {
		t.Error("tampered token accepted")
	}

	// "none" algorithm and wrong audience must be rejected.
	claims := jwt.RegisteredClaims{Issuer: tokenIssuer, Audience: jwt.ClaimStrings{tokenAudience}, Subject: uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := ti.Parse(none); err == nil {
		t.Error("alg=none token accepted")
	}
	claims.Audience = jwt.ClaimStrings{"someone-else"}
	wrongAud, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if _, err := ti.Parse(wrongAud); err == nil {
		t.Error("token for another audience accepted")
	}
}

func TestRefreshTokens(t *testing.T) {
	a, ha, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _, _ := NewRefreshToken()
	if a == b || len(a) < 40 {
		t.Errorf("refresh tokens not random/long enough: %q %q", a, b)
	}
	if string(HashRefreshToken(a)) != string(ha) {
		t.Error("hash does not match")
	}
}

func TestMiddleware(t *testing.T) {
	ti := NewTokenIssuer(testSecret, time.Minute, nil)
	student, _, _ := ti.Issue(uuid.New(), []string{RoleStudent})
	admin, _, _ := ti.Issue(uuid.New(), []string{RoleStudent, RoleAdmin})

	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	authOnly := Authenticate(ti)(RequireAuth(ok))
	adminOnly := Authenticate(ti)(RequireRole(RoleAdmin)(ok))
	public := Authenticate(ti)(ok)

	cases := []struct {
		name   string
		h      http.Handler
		header string
		want   int
	}{
		{"public anonymous", public, "", 200},
		{"public bad token", public, "Bearer nope", 401},
		{"public wrong scheme", public, "Basic abc", 401},
		{"auth anonymous", authOnly, "", 401},
		{"auth student", authOnly, "Bearer " + student, 200},
		{"admin anonymous", adminOnly, "", 401},
		{"admin as student", adminOnly, "Bearer " + student, 403},
		{"admin as admin", adminOnly, "Bearer " + admin, 200},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.header != "" {
			r.Header.Set("Authorization", c.header)
		}
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, r)
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
	}
}
