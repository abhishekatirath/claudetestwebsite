// Package release runs the automated part of the release checklist (Day 89):
// configuration and database checks that must pass before students are let
// in. The manual part lives in docs/15-release-checklist.md.
package release

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/migrate"
)

// Status of one check.
type Status string

const (
	Pass Status = "PASS"
	Warn Status = "WARN" // allowed, but a person should look at it
	Fail Status = "FAIL" // blocks the release
)

// Result is one line of the preflight report.
type Result struct {
	Status Status
	Name   string
	Detail string
}

// Report is the full list of results.
type Report []Result

// Failed reports whether any check failed.
func (r Report) Failed() bool {
	for _, x := range r {
		if x.Status == Fail {
			return true
		}
	}
	return false
}

// Count returns how many results have the status.
func (r Report) Count(s Status) int {
	n := 0
	for _, x := range r {
		if x.Status == s {
			n++
		}
	}
	return n
}

// Config checks the environment the API will run with.
func Config(get func(string) string) (Report, config.Config) {
	var r Report
	cfg, err := config.Parse(get)
	if err != nil {
		r = append(r, Result{Fail, "configuration", strings.ReplaceAll(err.Error(), "\n", "; ")})
	} else {
		r = append(r, Result{Pass, "configuration", "all settings are valid"})
	}
	switch cfg.Env {
	case "production":
		r = append(r, Result{Pass, "APP_ENV", "production"})
	case "staging":
		r = append(r, Result{Warn, "APP_ENV", "staging (fine for the pilot; use production at public launch)"})
	default:
		r = append(r, Result{Fail, "APP_ENV", fmt.Sprintf("%q: must be production (or staging for the pilot)", cfg.Env)})
	}
	if s := get("JWT_SECRET"); s == "generate-a-long-random-string" || strings.Contains(s, "ci-only") || strings.Contains(s, "change-me") {
		r = append(r, Result{Fail, "JWT_SECRET", "still the example value; generate one with: openssl rand -base64 48"})
	}
	if len(cfg.CORSOrigins) == 0 {
		r = append(r, Result{Fail, "CORS_ALLOWED_ORIGINS", "empty; set PUBLIC_ORIGIN to the address students open"})
	}
	for _, o := range cfg.CORSOrigins {
		u, err := url.Parse(o)
		switch {
		case err != nil || u.Host == "":
			r = append(r, Result{Fail, "CORS_ALLOWED_ORIGINS", fmt.Sprintf("%q is not a web address", o)})
		case u.Scheme != "https":
			r = append(r, Result{Fail, "CORS_ALLOWED_ORIGINS", fmt.Sprintf("%q must start with https://", o)})
		case strings.Contains(u.Host, "example."), strings.HasPrefix(u.Host, "localhost"), strings.HasPrefix(u.Host, "127."):
			r = append(r, Result{Fail, "CORS_ALLOWED_ORIGINS", fmt.Sprintf("%q is a placeholder or local address", o)})
		default:
			r = append(r, Result{Pass, "CORS_ALLOWED_ORIGINS", o})
		}
	}
	if cfg.RegistrationMode == "invite" {
		r = append(r, Result{Warn, "REGISTRATION_MODE", "invite: only people with an invite code can sign up (right for the pilot; switch to open at public launch)"})
	} else if cfg.RegistrationMode == "open" {
		r = append(r, Result{Pass, "REGISTRATION_MODE", "open: anyone can sign up"})
	}
	return r, cfg
}

// Database checks the schema and the data. dsn is used for the migration
// check; pool for everything else.
func Database(ctx context.Context, dsn string, pool *pgxpool.Pool) Report {
	var r Report
	if err := pool.Ping(ctx); err != nil {
		return Report{{Fail, "database", "cannot connect: " + err.Error()}}
	}
	r = append(r, Result{Pass, "database", "connected"})

	if p, db, err := migrate.Provider(dsn); err != nil {
		r = append(r, Result{Fail, "migrations", err.Error()})
	} else {
		pending, err := p.HasPending(ctx)
		db.Close()
		switch {
		case err != nil:
			r = append(r, Result{Fail, "migrations", err.Error()})
		case pending:
			r = append(r, Result{Fail, "migrations", "some migrations are not applied; run migrate up"})
		default:
			r = append(r, Result{Pass, "migrations", "schema is up to date"})
		}
	}

	count := func(sql string, args ...any) int {
		var n int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			r = append(r, Result{Fail, "query", err.Error()})
			return -1
		}
		return n
	}

	demo := count(`SELECT (SELECT count(*) FROM sources WHERE name = $1)
		+ (SELECT count(*) FROM questions WHERE stem_md LIKE '%[DEMO%')
		+ (SELECT count(*) FROM lessons WHERE title LIKE '[DEMO]%')
		+ (SELECT count(*) FROM revision_cards WHERE title LIKE '[DEMO]%')
		+ (SELECT count(*) FROM interview_questions WHERE question_md LIKE '**[DEMO]**%')`, devseed.SourceName)
	switch {
	case demo > 0:
		r = append(r, Result{Fail, "demo content", fmt.Sprintf("%d [DEMO] rows found; run devseed remove (on a copy of the data, never with APP_ENV=production) or delete them in the staff area", demo)})
	case demo == 0:
		r = append(r, Result{Pass, "demo content", "none"})
	}

	admins := count(`SELECT count(*) FROM user_roles ur JOIN roles ro ON ro.id = ur.role_id JOIN users u ON u.id = ur.user_id
		WHERE ro.code = 'admin' AND u.status = 'active'`)
	switch {
	case admins == 0:
		r = append(r, Result{Fail, "admin account", "nobody has the admin role; register, then run admin grant-role <email> admin"})
	case admins > 0:
		r = append(r, Result{Pass, "admin account", fmt.Sprintf("%d active admin(s)", admins)})
	}
	reviewers := count(`SELECT count(*) FROM user_roles ur JOIN roles ro ON ro.id = ur.role_id WHERE ro.code = 'reviewer'`)
	if reviewers == 0 {
		r = append(r, Result{Warn, "reviewer account", "no reviewer yet; grant Abhilasha the reviewer role so content can be approved"})
	} else if reviewers > 0 {
		r = append(r, Result{Pass, "reviewer account", fmt.Sprintf("%d reviewer(s)", reviewers)})
	}

	unverified := count(`SELECT count(*) FROM syllabi WHERE is_current AND verified_at IS NULL`)
	if unverified > 0 {
		r = append(r, Result{Warn, "syllabus", fmt.Sprintf("%d current syllabus version(s) not verified against the official source", unverified)})
	} else if unverified == 0 {
		r = append(r, Result{Pass, "syllabus", "current syllabus versions are verified"})
	}

	var qs, ls int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM questions WHERE review_status = 'published')::int,
		(SELECT count(*) FROM lessons WHERE review_status = 'published')::int`).Scan(&qs, &ls); err != nil {
		r = append(r, Result{Fail, "query", err.Error()})
	} else if qs == 0 || ls == 0 {
		r = append(r, Result{Warn, "published content", fmt.Sprintf("%d published questions, %d published lessons: students will find empty topics", qs, ls)})
	} else {
		r = append(r, Result{Pass, "published content", fmt.Sprintf("%d questions, %d lessons", qs, ls)})
	}

	var tutor bool
	if err := pool.QueryRow(ctx, `SELECT coalesce((SELECT value = 'true'::jsonb FROM app_settings WHERE key = 'tutor_enabled'), false)`).Scan(&tutor); err != nil {
		r = append(r, Result{Fail, "query", err.Error()})
	} else if tutor {
		r = append(r, Result{Warn, "study helper", "switched on; make sure the safety review in docs/13 was done"})
	} else {
		r = append(r, Result{Pass, "study helper", "off"})
	}
	return r
}
