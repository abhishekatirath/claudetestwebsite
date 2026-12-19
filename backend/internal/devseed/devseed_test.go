package devseed_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testdb"
)

func TestSeedTwiceThenRemove(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	for range 2 {
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			l, q, err := devseed.Seed(ctx, tx)
			if err == nil && (l != 3 || q != 24) {
				t.Errorf("seeded %d lessons, %d questions", l, q)
			}
			if err != nil {
				return err
			}
			c, iq, err := devseed.SeedExtras(ctx, tx)
			if err == nil && (c != 9 || iq != 2) {
				t.Errorf("seeded %d cards, %d interview questions", c, iq)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	var n, notDemo, pyq int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM questions").Scan(&n)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM questions WHERE stem_md NOT LIKE '%[DEMO%'").Scan(&notDemo)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM questions WHERE is_official_pyq").Scan(&pyq)
	if n != 24 || notDemo != 0 || pyq != 0 {
		t.Fatalf("questions %d, unlabelled %d, pyq %d", n, notDemo, pyq)
	}
	var cards, unlabelled, interviews int
	_ = pool.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE title NOT LIKE '[DEMO]%') FROM revision_cards").Scan(&cards, &unlabelled)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM interview_questions").Scan(&interviews)
	if cards != 9 || unlabelled != 0 || interviews != 2 {
		t.Fatalf("cards %d (unlabelled %d), interview questions %d; running twice must not double them", cards, unlabelled, interviews)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return devseed.Remove(ctx, tx) }); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM questions) + (SELECT count(*) FROM lessons) + (SELECT count(*) FROM revision_cards) + (SELECT count(*) FROM interview_questions)").Scan(&n)
	if n != 0 {
		t.Fatalf("%d demo rows left", n)
	}
}
