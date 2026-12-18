package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

func TestGrantAndRevokeRole(t *testing.T) {
	pool := testdb.New(t)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, `INSERT INTO users (email, password_hash, display_name) VALUES ('expert@example.com', 'x', 'E')`); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	var out bytes.Buffer
	if err := Do(ctx, conn, []string{"grant-role", "Expert@Example.com", "reviewer"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "roles: reviewer") {
		t.Errorf("output = %q", out.String())
	}
	out.Reset()
	if err := Do(ctx, conn, []string{"revoke-role", "expert@example.com", "reviewer"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "roles: \n") {
		t.Errorf("after revoke = %q", out.String())
	}
	for _, bad := range [][]string{
		{"grant-role", "expert@example.com", "superuser"},
		{"grant-role", "nobody@example.com", "admin"},
		{"explode", "expert@example.com"},
	} {
		if err := Do(ctx, conn, bad, &out); err == nil {
			t.Errorf("%v: no error", bad)
		}
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action IN ('user.grant_role', 'user.revoke_role')`).Scan(&n)
	if n != 2 {
		t.Errorf("audit rows = %d", n)
	}
}

func TestPurgeTutorLogs(t *testing.T) {
	pool := testdb.New(t)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, `INSERT INTO tutor_queries (question, created_at) VALUES ('old', now() - interval '100 days'), ('new', now())`); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var out bytes.Buffer
	if err := Do(ctx, conn, []string{"purge-tutor-logs", "90"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "deleted 1 ") {
		t.Errorf("output = %q", out.String())
	}
	if err := Do(ctx, conn, []string{"purge-tutor-logs", "zero"}, &out); err == nil {
		t.Error("bad days accepted")
	}
}
