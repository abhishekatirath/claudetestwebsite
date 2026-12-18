package migrate_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/migrate"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

// Day 14: each migration can be undone and redone on its own, so a bad
// deployment can be rolled back one step at a time.
func TestEachMigrationStepsDownAndUp(t *testing.T) {
	dsn := testdb.CreateEmpty(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	p, db, err := migrate.Provider(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := p.Up(ctx); err != nil {
		t.Fatal(err)
	}
	top, _ := p.GetDBVersion(ctx)
	for v := top; v > 0; v-- {
		if _, err := p.Down(ctx); err != nil {
			t.Fatalf("down from %d: %v", v, err)
		}
		if _, err := p.UpByOne(ctx); err != nil {
			t.Fatalf("up to %d again: %v", v, err)
		}
		if _, err := p.Down(ctx); err != nil {
			t.Fatalf("down from %d (second time): %v", v, err)
		}
	}
	if v, _ := p.GetDBVersion(ctx); v != 0 {
		t.Fatalf("version after full rollback = %d", v)
	}
	// Nothing of ours is left behind.
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'goose_db_version'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d tables left after rolling everything back", n)
	}
}

func TestDatabaseOperations(t *testing.T) {
	pool := testdb.New(t)
	ctx := t.Context()
	exec := func(sql string, args ...any) error {
		_, err := pool.Exec(ctx, sql, args...)
		return err
	}
	code := func(err error) string {
		var pg *pgconn.PgError
		if errors.As(err, &pg) {
			return pg.Code
		}
		return ""
	}

	// Two sign-ups with the same email at the same moment: exactly one wins.
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = exec(`INSERT INTO users (email, password_hash, display_name) VALUES ('race@example.com', 'x', 'R')`)
		}(i)
	}
	wg.Wait()
	ok := 0
	for _, e := range errs {
		if e == nil {
			ok++
		} else if code(e) != "23505" {
			t.Errorf("unexpected error: %v", e)
		}
	}
	if ok != 1 {
		t.Errorf("%d concurrent sign-ups succeeded, want 1", ok)
	}

	// Deleting a user removes their private data (profile, roles, sessions,
	// mastery) but keeps audit history with the actor cleared.
	if err := exec(`INSERT INTO student_profiles (user_id) SELECT id FROM users WHERE email = 'race@example.com'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`INSERT INTO user_roles (user_id, role_id) SELECT u.id, r.id FROM users u, roles r WHERE u.email = 'race@example.com' AND r.code = 'student'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at) SELECT id, gen_random_uuid(), '\x01', now() + interval '1 day' FROM users WHERE email = 'race@example.com'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`INSERT INTO topic_mastery (user_id, topic_id) SELECT u.id, t.id FROM users u, topics t WHERE u.email = 'race@example.com' LIMIT 3`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`INSERT INTO audit_log (actor_id, action, entity) SELECT id, 'test', 'user' FROM users WHERE email = 'race@example.com'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`DELETE FROM users WHERE email = 'race@example.com'`); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	var left int
	_ = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM student_profiles) + (SELECT count(*) FROM user_roles)
	                       + (SELECT count(*) FROM refresh_tokens) + (SELECT count(*) FROM topic_mastery)`).Scan(&left)
	if left != 0 {
		t.Errorf("%d private rows left after deleting user", left)
	}
	var audits int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'test' AND actor_id IS NULL`).Scan(&audits)
	if audits != 1 {
		t.Errorf("audit history not kept: %d", audits)
	}

	// Data rules the database enforces.
	setup := []string{
		`INSERT INTO users (id, email, password_hash, display_name) VALUES ('00000000-0000-0000-0000-0000000000a1', 'ops@example.com', 'x', 'O')`,
		`INSERT INTO questions (id, type_code, stem_md, difficulty, source_id) SELECT '00000000-0000-0000-0000-0000000000b1', 'numeric', 'placeholder', 2, id FROM sources LIMIT 1`,
		`INSERT INTO tests (id, title, kind) VALUES ('00000000-0000-0000-0000-0000000000c1', 'Placeholder test', 'topic')`,
	}
	for _, s := range setup {
		if err := exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	rules := []struct {
		name, sql, want string
	}{
		{"numeric range min > max", `INSERT INTO question_numeric_answers (question_id, min_value, max_value) VALUES ('00000000-0000-0000-0000-0000000000b1', 2, 1)`, "23514"},
		{"difficulty out of range", `UPDATE questions SET difficulty = 9`, "23514"},
		{"mastery above 1", `INSERT INTO topic_mastery (user_id, topic_id, mastery_score) SELECT '00000000-0000-0000-0000-0000000000a1', id, 1.5 FROM topics LIMIT 1`, "23514"},
		{"correct more than attempts", `INSERT INTO topic_mastery (user_id, topic_id, attempts, correct) SELECT '00000000-0000-0000-0000-0000000000a1', id, 1, 2 FROM topics LIMIT 1`, "23514"},
		{"bad exam slug", `INSERT INTO exams (code, slug, name, short_name) VALUES ('OK_CODE', 'Bad Slug', 'x', 'x')`, "23514"},
	}
	for _, r := range rules {
		if err := exec(r.sql); code(err) != r.want {
			t.Errorf("%s: err %v, want code %s", r.name, err, r.want)
		}
	}

	// One open attempt per student per test.
	attempt := `INSERT INTO test_attempts (user_id, test_id) VALUES ('00000000-0000-0000-0000-0000000000a1', '00000000-0000-0000-0000-0000000000c1')`
	if err := exec(attempt); err != nil {
		t.Fatal(err)
	}
	if code(exec(attempt)) != "23505" {
		t.Error("second open attempt allowed")
	}
	if err := exec(`UPDATE test_attempts SET status = 'submitted'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(attempt); err != nil {
		t.Errorf("new attempt after submitting: %v", err)
	}
}
