// Command preflight runs the automated release checks (Day 89) against the
// environment and database the API will use. It changes nothing.
//
// From the backend folder (or /app/preflight inside the API image):
//
//	go run ./cmd/preflight
//
// It prints PASS, WARN or FAIL for each check and exits with status 1 if
// anything failed. WARN lines need a person to look but do not block.
// The manual checks are in docs/15-release-checklist.md.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/release"
)

func main() {
	config.LoadDotEnv(".env", "../.env")
	if !run(os.Stdout) {
		os.Exit(1)
	}
}

func run(out io.Writer) bool {
	report, cfg := release.Config(os.Getenv)
	if cfg.DatabaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			report = append(report, release.Result{Status: release.Fail, Name: "database", Detail: err.Error()})
		} else {
			defer pool.Close()
			report = append(report, release.Database(ctx, cfg.DatabaseURL, pool)...)
		}
	}
	Print(out, report)
	return !report.Failed()
}

// Print writes the report as aligned lines and a summary.
func Print(out io.Writer, r release.Report) {
	for _, x := range r {
		fmt.Fprintf(out, "%-4s  %-22s %s\n", x.Status, x.Name, x.Detail)
	}
	fmt.Fprintf(out, "\n%d passed, %d warnings, %d failed.\n", r.Count(release.Pass), r.Count(release.Warn), r.Count(release.Fail))
	if r.Failed() {
		fmt.Fprintln(out, "Not ready: fix every FAIL line, then run preflight again.")
	} else {
		fmt.Fprintln(out, "Automated checks passed. Finish the manual checks in docs/15-release-checklist.md.")
	}
}
