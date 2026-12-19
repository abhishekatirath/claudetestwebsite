package release_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/release"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func find(r release.Report, name string) []release.Result {
	var out []release.Result
	for _, x := range r {
		if x.Name == name {
			out = append(out, x)
		}
	}
	return out
}

func status(t *testing.T, r release.Report, name string, want release.Status) {
	t.Helper()
	got := find(r, name)
	if len(got) == 0 {
		t.Fatalf("no %q check in %v", name, r)
	}
	for _, g := range got {
		if g.Status != want {
			t.Fatalf("%s = %s (%s), want %s", name, g.Status, g.Detail, want)
		}
	}
}

const secret = "a-real-looking-secret-0123456789abcdefghijkl"

func TestConfigProductionReady(t *testing.T) {
	r, _ := release.Config(env(map[string]string{
		"APP_ENV": "production", "DATABASE_URL": "postgres://x", "JWT_SECRET": secret,
		"CORS_ALLOWED_ORIGINS": "https://engineeringquest.in", "REGISTRATION_MODE": "open",
	}))
	if r.Failed() || r.Count(release.Warn) != 0 {
		t.Fatalf("want all pass: %v", r)
	}
}

func TestConfigCatchesUnsafeSettings(t *testing.T) {
	r, _ := release.Config(env(map[string]string{
		"APP_ENV": "development", "DATABASE_URL": "postgres://x", "JWT_SECRET": "generate-a-long-random-string",
		"CORS_ALLOWED_ORIGINS": "http://localhost:5173,https://staging.example.in",
	}))
	status(t, r, "configuration", release.Fail) // secret too short
	status(t, r, "APP_ENV", release.Fail)
	status(t, r, "JWT_SECRET", release.Fail)
	status(t, r, "CORS_ALLOWED_ORIGINS", release.Fail)
	if len(find(r, "CORS_ALLOWED_ORIGINS")) != 2 {
		t.Fatalf("each origin is checked: %v", r)
	}

	r, _ = release.Config(env(map[string]string{
		"APP_ENV": "staging", "DATABASE_URL": "postgres://x", "JWT_SECRET": secret,
		"CORS_ALLOWED_ORIGINS": "https://staging.engineeringquest.in", "REGISTRATION_MODE": "invite",
	}))
	if r.Failed() {
		t.Fatalf("staging pilot setup should not fail: %v", r)
	}
	status(t, r, "APP_ENV", release.Warn)
	status(t, r, "REGISTRATION_MODE", release.Warn)
}

func TestDatabaseChecks(t *testing.T) {
	dsn := testdb.CreateEmpty(t)
	pool := testdb.New(t) // a migrated database
	ctx := context.Background()

	// An empty, unmigrated database fails the migration check.
	empty, err := pgxPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	status(t, release.Database(ctx, dsn, empty), "migrations", release.Fail)

	// Fresh migrated database: no admin, no content, unverified syllabus.
	migratedDSN := pool.Config().ConnString()
	r := release.Database(ctx, migratedDSN, pool)
	status(t, r, "migrations", release.Pass)
	status(t, r, "demo content", release.Pass)
	status(t, r, "admin account", release.Fail)
	status(t, r, "reviewer account", release.Warn)
	status(t, r, "published content", release.Warn)
	status(t, r, "study helper", release.Pass)

	// Demo content blocks the release; an admin fixes the admin check.
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, _, err := devseed.Seed(ctx, tx); err != nil {
			return err
		}
		_, _, err := devseed.SeedExtras(ctx, tx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (email, password_hash, display_name) VALUES ('boss@example.com', 'x', 'Boss')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT u.id, r.id FROM users u, roles r WHERE u.email = 'boss@example.com' AND r.code = 'admin'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app_settings SET value = 'true' WHERE key = 'tutor_enabled'`); err != nil {
		t.Fatal(err)
	}
	r = release.Database(ctx, migratedDSN, pool)
	status(t, r, "demo content", release.Fail)
	status(t, r, "admin account", release.Pass)
	status(t, r, "study helper", release.Warn)
	if d := find(r, "demo content")[0].Detail; !strings.Contains(d, "[DEMO]") {
		t.Fatalf("detail should say what was found: %s", d)
	}
}

func pgxPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) { return pgxpool.New(ctx, dsn) }
