// Package httpserver builds the HTTP router, middleware and server.
package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
)

// Module is a feature area that adds its routes under /api/v1.
type Module interface {
	Mount(r chi.Router)
}

// Deps are the things the router needs from the rest of the application.
type Deps struct {
	Log         *slog.Logger
	DB          Pinger
	Build       BuildInfo
	CORSOrigins []string
	Now         func() time.Time
	// Tokens checks access tokens; when set, a valid Bearer token attaches the
	// signed-in user to every request.
	Tokens  *auth.TokenIssuer
	Modules []Module
}

// NewRouter returns the API's HTTP handler with all middleware and routes.
func NewRouter(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLogger(d.Log))
	r.Use(recoverer(d.Log))
	r.Use(securityHeaders)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   d.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health checks for hosting platforms and monitoring.
	r.Get("/healthz", liveness(d.Build, d.Now))
	r.Get("/readyz", readiness(d.Build, d.DB, d.Log, d.Now))

	// Versioned API. Feature modules mount their routes here.
	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", liveness(d.Build, d.Now))
		api.Get("/ready", readiness(d.Build, d.DB, d.Log, d.Now))
		api.Group(func(api chi.Router) {
			if d.Tokens != nil {
				api.Use(auth.Authenticate(d.Tokens))
			}
			for _, m := range d.Modules {
				m.Mount(api)
			}
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, http.StatusNotFound, "not_found", "The requested resource was not found.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "This method is not allowed here.")
	})
	return r
}
