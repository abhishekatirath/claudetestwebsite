// Command api runs the Engineering Quest HTTP API server.
//
// Run locally from the backend folder:
//
//	go run ./cmd/api
//
// Settings come from environment variables or the repository's .env file.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/admin"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/assessment"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/catalog"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/interview"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/learner"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/database"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpserver"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/logging"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/migrate"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/revision"
)

// version is set at build time with: go build -ldflags "-X main.version=1.2.3"
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	// Local development: read .env from the backend folder or the repo root.
	config.LoadDotEnv(".env", "../.env")

	cfg, err := config.FromEnv()
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	log := logging.New(os.Stdout, cfg.Env, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// In development, keep the schema current automatically. Elsewhere run
	// `go run ./cmd/migrate up` as a deliberate deployment step.
	if cfg.Env == "development" {
		n, err := migrate.Up(ctx, cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("migrate database (is it running? try: docker compose up -d db): %w", err)
		}
		log.Info("database migrations checked", "applied", n)
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database (is it running? try: docker compose up -d db): %w", err)
	}
	defer pool.Close()
	log.Info("database connected")

	tokens := auth.NewTokenIssuer(cfg.JWTSecret, cfg.AccessTokenTTL, nil)
	authSvc, err := auth.NewService(pool, tokens, cfg.RefreshTokenTTL, auth.PasswordParams{})
	if err != nil {
		return err
	}
	authSvc.InviteOnly = cfg.RegistrationMode == "invite"

	tracker := progress.New()
	router := httpserver.NewRouter(httpserver.Deps{
		Log:         log,
		DB:          pool,
		Build:       httpserver.BuildInfo{Version: version, Env: cfg.Env},
		CORSOrigins: cfg.CORSOrigins,
		Tokens:      tokens,
		Modules: []httpserver.Module{
			auth.NewHandler(authSvc, log, cfg.CookieSecure, nil),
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

	return httpserver.Run(ctx, log, cfg.Port, router, cfg.ShutdownTimeout)
}
