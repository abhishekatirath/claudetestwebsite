package auth

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
)

// Role codes (match the roles table).
const (
	RoleStudent  = "student"
	RoleAuthor   = "author"
	RoleReviewer = "reviewer"
	RoleAdmin    = "admin"
)

type ctxKey struct{}

// Principal is the signed-in user attached to a request.
type Principal struct {
	UserID uuid.UUID
	Roles  []string
}

// HasRole reports whether the user has any of the given roles.
func (p Principal) HasRole(roles ...string) bool {
	for _, r := range roles {
		if slices.Contains(p.Roles, r) {
			return true
		}
	}
	return false
}

// FromContext returns the signed-in user, if any.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// WithPrincipal attaches a user to a context (used by middleware and tests).
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// Authenticate reads an optional "Authorization: Bearer <token>" header. A
// valid token attaches the user; a missing token continues anonymously; an
// invalid token is rejected with 401.
func Authenticate(tokens *TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" {
				next.ServeHTTP(w, r)
				return
			}
			raw, ok := strings.CutPrefix(h, "Bearer ")
			if !ok || raw == "" {
				httpx.Error(w, http.StatusUnauthorized, "invalid_token", "Your session is not valid. Please log in again.")
				return
			}
			c, err := tokens.Parse(raw)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "invalid_token", "Your session has expired. Please log in again.")
				return
			}
			id, _ := c.UserID()
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), Principal{UserID: id, Roles: c.Roles})))
		})
	}
}

// RequireAuth rejects anonymous requests with 401.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := FromContext(r.Context()); !ok {
			httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Please log in to continue.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRole allows only users with at least one of the roles (401 if not
// signed in, 403 if signed in without the role).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := FromContext(r.Context())
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Please log in to continue.")
				return
			}
			if !p.HasRole(roles...) {
				httpx.Error(w, http.StatusForbidden, "forbidden", "You do not have permission to do this.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
