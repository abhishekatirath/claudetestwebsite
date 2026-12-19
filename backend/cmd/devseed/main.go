// Command devseed adds or removes clearly labelled "[DEMO]" lessons and
// questions so the practice, test and game screens can be tried locally.
// The demo content is simple arithmetic, not engineering content.
//
// From the backend folder:
//
//	go run ./cmd/devseed          add (or refresh) demo content
//	go run ./cmd/devseed remove   delete all demo content
//
// It refuses to run when APP_ENV is production.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	config.LoadDotEnv(".env", "../.env")
	if os.Getenv("APP_ENV") == "production" {
		return errors.New("devseed must never run in production")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if len(args) > 0 && args[0] == "remove" {
			if err := devseed.Remove(ctx, tx); err != nil {
				return err
			}
			fmt.Println("Demo content removed.")
			return nil
		}
		if len(args) > 0 {
			return fmt.Errorf("unknown command %q (use no argument to add, or \"remove\")", args[0])
		}
		l, q, err := devseed.Seed(ctx, tx)
		if err != nil {
			return err
		}
		c, iq, err := devseed.SeedExtras(ctx, tx)
		if err != nil {
			return err
		}
		fmt.Printf("Added %d demo lessons, %d demo questions, %d demo revision cards and %d demo interview questions (labelled [DEMO], not real content).\n", l, q, c, iq)
		return nil
	})
}
