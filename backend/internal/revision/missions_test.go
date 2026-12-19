package revision_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
)

// Day 88: the extra daily missions appear only when they can be finished,
// and the matching actions complete them.
func TestDay88MissionsAppearWhenPossibleAndComplete(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "missions88@example.com")

	missions := func() map[string]map[string]any {
		res := s.must(t, 200, "GET", "/me/missions", nil)
		out := map[string]map[string]any{}
		for _, m := range res.Body["items"].([]any) {
			mm := m.(map[string]any)
			out[mm["code"].(string)] = mm
		}
		return out
	}
	// Day 1: no cards, no mistakes, no interview questions yet.
	day1 := missions()
	for _, code := range []string{"review_3", "fix_mistake", "interview_1"} {
		if _, ok := day1[code]; ok {
			t.Fatalf("%s offered although it cannot be finished: %v", code, day1)
		}
	}
	if len(day1) != 4 {
		t.Fatalf("want the 4 core missions, got %v", day1)
	}

	// Add demo cards and interview questions, then start a new day with a mistake.
	ctx := context.Background()
	if err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		_, _, err := devseed.SeedExtras(ctx, tx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a.Clock.Advance(25 * time.Hour)
	topic := a.TopicID("three-phase-system")
	q := firstMCQ(t, a, topic)
	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": mcqAnswer(t, a, q, false), "timeSpentMs": 900})

	day2 := missions()
	codes := make([]string, 0, len(day2))
	for c := range day2 {
		codes = append(codes, c)
	}
	for _, code := range []string{"review_3", "fix_mistake", "interview_1"} {
		if !slices.Contains(codes, code) {
			t.Fatalf("%s missing on day 2: %v", code, codes)
		}
	}

	// Review 3 cards.
	due := s.must(t, 200, "GET", "/me/revision?topicId="+topic, nil)
	items := due.Body["items"].([]any)
	if len(items) < 3 {
		t.Fatalf("want 3 demo cards, got %s", due.Raw)
	}
	for _, it := range items[:3] {
		s.must(t, 200, "POST", "/revision/cards/"+it.(map[string]any)["id"].(string)+"/grade", map[string]any{"grade": "good"})
	}

	// Practise an interview question.
	iq := s.must(t, 200, "GET", "/interview/questions", nil).Body["items"].([]any)[0].(map[string]any)["id"].(string)
	s.must(t, 200, "POST", "/interview/questions/"+iq+"/attempts", map[string]any{"confidence": 2})

	// Defeat the mistake with two correct follow-ups.
	mid := s.must(t, 200, "GET", "/me/mistakes", nil).Body["items"].([]any)[0].(map[string]any)["id"].(string)
	for range 2 {
		next := s.must(t, 200, "GET", "/mistakes/"+mid+"/next", nil)
		fq := next.Body["question"].(map[string]any)["id"].(string)
		s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": fq, "answer": mcqAnswer(t, a, fq, true), "timeSpentMs": 800, "mistakeId": mid})
	}

	after := missions()
	for _, code := range []string{"review_3", "fix_mistake", "interview_1"} {
		if after[code]["completed"] != true {
			t.Fatalf("%s not completed: %v", code, after[code])
		}
	}
}

// A first action of the day that uses up the last open item still gets its
// mission: defeating the only mistake, as the very first thing on a new day.
func TestDay88MistakeMissionWhenDefeatIsFirstAction(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "first88@example.com")
	topic := a.TopicID("three-phase-system")
	q := firstMCQ(t, a, topic)
	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": mcqAnswer(t, a, q, false), "timeSpentMs": 900})
	mid := s.must(t, 200, "GET", "/me/mistakes", nil).Body["items"].([]any)[0].(map[string]any)["id"].(string)
	// One correct follow-up today.
	next := s.must(t, 200, "GET", "/mistakes/"+mid+"/next", nil)
	fq := next.Body["question"].(map[string]any)["id"].(string)
	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": fq, "answer": mcqAnswer(t, a, fq, true), "timeSpentMs": 800, "mistakeId": mid})

	a.Clock.Advance(25 * time.Hour)
	next = s.must(t, 200, "GET", "/mistakes/"+mid+"/next", nil)
	fq = next.Body["question"].(map[string]any)["id"].(string)
	res := s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": fq, "answer": mcqAnswer(t, a, fq, true), "timeSpentMs": 800, "mistakeId": mid})
	if res.Body["mistake"].(map[string]any)["status"] != "defeated" {
		t.Fatalf("want defeated: %s", res.Raw)
	}
	done := res.Body["progress"].(map[string]any)["missionsCompleted"].([]any)
	if !slices.Contains(done, any("Defeat a mistake")) {
		t.Fatalf("Defeat a mistake should complete: %s", res.Raw)
	}
}
