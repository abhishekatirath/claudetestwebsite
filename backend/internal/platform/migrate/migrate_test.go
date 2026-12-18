package migrate_test

import (
	"context"
	"testing"
	"time"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/migrate"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

// Every migration must apply cleanly, roll back cleanly and apply again.
func TestMigrationsRoundTrip(t *testing.T) {
	dsn := testdb.CreateEmpty(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	p, db, err := migrate.Provider(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	up, err := p.Up(ctx)
	if err != nil {
		t.Fatalf("up: %v", err)
	}
	if len(up) == 0 {
		t.Fatal("no migrations applied")
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	v, err := p.GetDBVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v != int64(len(up)) {
		t.Errorf("version = %d, want %d", v, len(up))
	}
}

// Reference data and integrity rules that the rest of the app relies on.
func TestSchemaRules(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	mustCount := func(q string, want int) {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		if n != want {
			t.Errorf("%s = %d, want %d", q, n, want)
		}
	}
	mustCount(`SELECT count(*) FROM roles`, 4)
	mustCount(`SELECT count(*) FROM exams WHERE is_active`, 1)
	mustCount(`SELECT count(*) FROM exam_levels el JOIN exams e ON e.id = el.exam_id WHERE e.code = 'GATE_CE'`, 3)
	mustCount(`SELECT count(*) FROM question_types WHERE is_enabled`, 3)
	mustCount(`SELECT count(*) FROM levels`, 10)
	mustCount(`SELECT count(*) FROM mastery_config WHERE is_active`, 1)

	expectErr := func(name, q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err == nil {
			t.Errorf("%s: expected the database to reject this", name)
		}
	}

	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name) VALUES ('a@example.com', 'x', 'A') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	expectErr("duplicate email (case-insensitive)",
		`INSERT INTO users (email, password_hash, display_name) VALUES ('A@Example.com', 'x', 'B')`)

	// XP ledger is append-only and pays each event once.
	ins := `INSERT INTO xp_transactions (user_id, rule_code, amount, source_type, source_id) VALUES ($1, 'correct_answer', 5, 'response', 'r1')`
	if _, err := pool.Exec(ctx, ins, userID); err != nil {
		t.Fatal(err)
	}
	expectErr("double XP for one event", ins, userID)
	expectErr("editing XP", `UPDATE xp_transactions SET amount = 1000 WHERE user_id = $1`, userID)
	expectErr("deleting XP", `DELETE FROM xp_transactions WHERE user_id = $1`, userID)

	// A question cannot claim to be an official PYQ without year and cleared rights.
	expectErr("unverified official PYQ", `
		INSERT INTO questions (type_code, stem_md, difficulty, source_id, is_official_pyq)
		SELECT 'mcq_single', 'Q', 2, id, true FROM sources LIMIT 1`)
}
