// Command admin runs one-off account tasks against the database.
//
// From the backend folder:
//
//	go run ./cmd/admin grant-role  <email> <student|author|reviewer|admin>
//	go run ./cmd/admin revoke-role <email> <role>
//	go run ./cmd/admin roles       <email>
//	go run ./cmd/admin purge-tutor-logs <days>   delete study-helper logs older than <days> (default policy: 90)
//
// The person must have registered first. Every change is written to the
// audit log.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/config"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

var roles = []string{"student", "author", "reviewer", "admin"}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: admin grant-role|revoke-role <email> <role>, admin roles <email> or admin purge-tutor-logs <days>")
	}
	config.LoadDotEnv(".env", "../.env")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	return Do(ctx, conn, args, os.Stdout)
}

// Do runs a command on an open connection (used by tests too).
func Do(ctx context.Context, conn *pgx.Conn, args []string, out interface{ Write([]byte) (int, error) }) error {
	cmd, email := args[0], strings.ToLower(strings.TrimSpace(args[1]))
	if cmd == "purge-tutor-logs" {
		return purgeTutorLogs(ctx, conn, args[1], out)
	}
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		q := store.New(tx)
		u, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no account for %s (they need to register first)", email)
		}
		if err != nil {
			return err
		}
		switch cmd {
		case "roles":
		case "grant-role", "revoke-role":
			if len(args) != 3 || !slices.Contains(roles, args[2]) {
				return fmt.Errorf("role must be one of %s", strings.Join(roles, ", "))
			}
			role := args[2]
			if cmd == "grant-role" {
				err = q.AddUserRole(ctx, store.AddUserRoleParams{UserID: u.ID, RoleCode: role})
			} else {
				_, err = tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role_id = (SELECT id FROM roles WHERE code = $2)`, u.ID, role)
			}
			if err != nil {
				return err
			}
			diff, _ := json.Marshal(map[string]string{"role": role, "via": "cmd/admin"})
			if err := q.InsertAuditLog(ctx, store.InsertAuditLogParams{
				Action: "user." + strings.TrimSuffix(cmd, "-role") + "_role", Entity: "user",
				EntityID: pgtype.Text{String: u.ID.String(), Valid: true}, Diff: diff, ActorID: uuid.NullUUID{},
			}); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown command %q", cmd)
		}
		rs, err := q.ListUserRoles(ctx, u.ID)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s roles: %s\n(they must log in again for a change to take effect)\n", email, strings.Join(rs, ", "))
		return err
	})
}

// purgeTutorLogs deletes study-helper questions older than the given number of
// days (privacy policy: they are kept for 90 days, docs/13).
func purgeTutorLogs(ctx context.Context, conn *pgx.Conn, daysArg string, out interface{ Write([]byte) (int, error) }) error {
	days, err := strconv.Atoi(daysArg)
	if err != nil || days < 1 {
		return errors.New("days must be a whole number of at least 1")
	}
	n, err := store.New(conn).PurgeTutorQueries(ctx, time.Now().AddDate(0, 0, -days))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "deleted %d study-helper log entries older than %d days\n", n, days)
	return err
}
