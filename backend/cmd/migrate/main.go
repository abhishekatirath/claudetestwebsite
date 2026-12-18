// Command migrate manages the database schema.
//
// From the backend folder:
//
//	go run ./cmd/migrate up        apply all pending migrations
//	go run ./cmd/migrate down      roll back the most recent migration
//	go run ./cmd/migrate status    list migrations and whether they are applied
//	go run ./cmd/migrate version   print the current schema version
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/migrate"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: migrate up|down|status|version")
	}
	config.LoadDotEnv(".env", "../.env")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	p, db, err := migrate.Provider(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	switch args[0] {
	case "up":
		res, err := p.Up(ctx)
		for _, r := range res {
			fmt.Printf("applied %s (%s)\n", r.Source.Path, r.Duration.Round(time.Millisecond))
		}
		if err != nil {
			return err
		}
		if len(res) == 0 {
			fmt.Println("already up to date")
		}
	case "down":
		r, err := p.Down(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("rolled back %s\n", r.Source.Path)
	case "status":
		st, err := p.Status(ctx)
		if err != nil {
			return err
		}
		for _, s := range st {
			fmt.Printf("%-9s %s\n", s.State, s.Source.Path)
		}
	case "version":
		v, err := p.GetDBVersion(ctx)
		if err != nil {
			return err
		}
		fmt.Println(v)
	default:
		return fmt.Errorf("unknown command %q; use up, down, status or version", args[0])
	}
	return nil
}
