package revision_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type user struct {
	a     *testapp.App
	token string
	id    string
}

func setup(t *testing.T) *testapp.App {
	t.Helper()
	a := testapp.New(t, testapp.Options{})
	ctx := context.Background()
	if err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		_, _, err := devseed.Seed(ctx, tx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return a
}

func newStudent(t *testing.T, a *testapp.App, email string) user {
	t.Helper()
	tok, res := a.Register(email, "student-password-1", "Student")
	id := res.Body["user"].(map[string]any)["id"].(string)
	a.Exec(`INSERT INTO student_profiles (user_id, exam_id) SELECT $1, id FROM exams WHERE code = 'GATE_CE'
		ON CONFLICT (user_id) DO UPDATE SET exam_id = EXCLUDED.exam_id`, id)
	return user{a, tok, id}
}

func (u user) must(t *testing.T, code int, method, path string, body any) *testapp.Response {
	t.Helper()
	res := u.a.Do(testapp.Request{Method: method, Path: "/api/v1" + path, Token: u.token, Body: body})
	if res.Code != code {
		t.Fatalf("%s %s: status %d, want %d; body %s", method, path, res.Code, code, res.Raw)
	}
	return res
}

// mcqAnswer builds a correct or wrong answer of any type from the database key.
func mcqAnswer(t *testing.T, a *testapp.App, qid string, correct bool) map[string]any {
	t.Helper()
	ctx := context.Background()
	var typ string
	if err := a.Pool.QueryRow(ctx, "SELECT type_code FROM questions WHERE id = $1", qid).Scan(&typ); err != nil {
		t.Fatal(err)
	}
	if typ == "numeric" {
		var lo, hi float64
		if err := a.Pool.QueryRow(ctx, "SELECT min_value::float8, max_value::float8 FROM question_numeric_answers WHERE question_id = $1", qid).Scan(&lo, &hi); err != nil {
			t.Fatal(err)
		}
		if correct {
			return map[string]any{"value": (lo + hi) / 2}
		}
		return map[string]any{"value": hi + 100}
	}
	rows, err := a.Pool.Query(ctx, "SELECT id::text FROM question_options WHERE question_id = $1 AND is_correct = $2 ORDER BY sort_order", qid, correct)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if !correct || typ == "mcq_single" {
		ids = ids[:1]
	}
	return map[string]any{"optionIds": ids}
}

func firstMCQ(t *testing.T, a *testapp.App, topic string) string {
	t.Helper()
	var id string
	if err := a.Pool.QueryRow(context.Background(), `SELECT q.id::text FROM questions q JOIN question_topics qt ON qt.question_id = q.id
		WHERE qt.topic_id = $1 AND q.type_code = 'mcq_single' ORDER BY q.difficulty, q.id LIMIT 1`, topic).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestMistakeLibraryFollowUpDefeatsMistake(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "mistakes@example.com")
	other := newStudent(t, a, "other@example.com")
	topic := a.TopicID("three-phase-system")
	q := firstMCQ(t, a, topic)

	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": mcqAnswer(t, a, q, false), "timeSpentMs": 900})
	list := s.must(t, 200, "GET", "/me/mistakes", nil)
	items := list.Body["items"].([]any)
	if len(items) != 1 || list.Body["open"].(float64) != 1 {
		t.Fatalf("want 1 open mistake, got %s", list.Raw)
	}
	mid := items[0].(map[string]any)["id"].(string)

	// Only the owner can see it.
	other.must(t, 404, "GET", "/mistakes/"+mid, nil)
	detail := s.must(t, 200, "GET", "/mistakes/"+mid, nil)
	if len(detail.Body["correctOptionIds"].([]any)) != 1 || detail.Body["yourAnswer"] == nil {
		t.Fatalf("detail should show the key after the mistake: %s", detail.Raw)
	}
	s.must(t, 422, "PATCH", "/mistakes/"+mid, map[string]any{"category": "bad-luck"})
	s.must(t, 200, "PATCH", "/mistakes/"+mid, map[string]any{"category": "calculation"})

	// Two correct follow-ups defeat it; a wrong one in between resets the count.
	follow := func(correct bool) map[string]any {
		next := s.must(t, 200, "GET", "/mistakes/"+mid+"/next", nil)
		fq := next.Body["question"].(map[string]any)
		if _, leaked := fq["isCorrect"]; leaked {
			t.Fatalf("follow-up question leaks the key: %s", next.Raw)
		}
		res := s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": fq["id"],
			"answer": mcqAnswer(t, a, fq["id"].(string), correct), "timeSpentMs": 800, "mistakeId": mid})
		return res.Body["mistake"].(map[string]any)
	}
	if m := follow(true); m["followupsCorrect"].(float64) != 1 {
		t.Fatalf("after one correct: %v", m)
	}
	if m := follow(false); m["followupsCorrect"].(float64) != 0 {
		t.Fatalf("wrong answer should reset: %v", m)
	}
	follow(true)
	if m := follow(true); m["status"] != "defeated" {
		t.Fatalf("want defeated, got %v", m)
	}
	var xp int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM xp_transactions WHERE user_id = $1 AND rule_code = 'mistake_defeated'", s.id).Scan(&xp)
	if xp != 1 {
		t.Fatalf("mistake_defeated XP rows = %d", xp)
	}
	// Follow-up answers must not create new mistakes.
	var n int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM mistake_records WHERE user_id = $1", s.id).Scan(&n)
	if n != 1 {
		t.Fatalf("mistake rows = %d, want 1", n)
	}
	// Someone else's mistake id is refused.
	other.must(t, 404, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": mcqAnswer(t, a, q, true), "timeSpentMs": 800, "mistakeId": mid})
}

func TestRevisionCardsAuthorToStudent(t *testing.T) {
	a := setup(t)
	authorTok, _ := a.UserWithRole("author@example.com", "author")
	author := user{a, authorTok, ""}
	s := newStudent(t, a, "cards@example.com")
	topic := a.TopicID("three-phase-system")

	// Students cannot author.
	s.must(t, 403, "POST", "/author/cards", map[string]any{})
	// A graph card needs a graph.
	author.must(t, 422, "POST", "/author/cards", map[string]any{"topicId": topic, "kind": "graph", "title": "Curve", "frontMd": "Sketch it", "backMd": "Like this"})
	card := author.must(t, 201, "POST", "/author/cards", map[string]any{
		"topicId": topic, "kind": "graph", "title": "[DEMO] straight line", "frontMd": "What does y = 2x look like?", "backMd": "A line through the origin.",
		"graph": map[string]any{"xLabel": "x", "yLabel": "y", "logX": false, "series": []any{map[string]any{"name": "y=2x", "points": [][2]float64{{0, 0}, {1, 2}, {2, 4}}}}},
	})
	cid := card.Body["id"].(string)

	// Drafts are invisible to students.
	if due := s.must(t, 200, "GET", "/me/revision", nil); len(due.Body["items"].([]any)) != 0 {
		t.Fatalf("draft card visible: %s", due.Raw)
	}
	author.must(t, 200, "POST", "/author/cards/"+cid+"/submit", nil)
	author.must(t, 409, "PUT", "/author/cards/"+cid, map[string]any{"topicId": topic, "kind": "concept", "title": "x", "frontMd": "x", "backMd": "x"})
	// Publishing goes through the review queue; here we publish directly.
	a.Exec("UPDATE revision_cards SET review_status = 'published', published_at = now() WHERE id = $1", cid)

	// New cards appear for topics the student has started, or when asked by topic.
	if due := s.must(t, 200, "GET", "/me/revision", nil); len(due.Body["items"].([]any)) != 0 {
		t.Fatalf("card from an untouched topic offered: %s", due.Raw)
	}
	due := s.must(t, 200, "GET", "/me/revision?topicId="+topic, nil)
	if len(due.Body["items"].([]any)) != 1 || due.Body["items"].([]any)[0].(map[string]any)["new"] != true {
		t.Fatalf("want one new card, got %s", due.Raw)
	}
	s.must(t, 422, "POST", "/revision/cards/"+cid+"/grade", map[string]any{"grade": "perfect"})
	g := s.must(t, 200, "POST", "/revision/cards/"+cid+"/grade", map[string]any{"grade": "good"})
	if g.Body["intervalDays"].(float64) != 1 {
		t.Fatalf("first good review should be 1 day: %s", g.Raw)
	}
	if due := s.must(t, 200, "GET", "/me/revision?topicId="+topic, nil); len(due.Body["items"].([]any)) != 0 {
		t.Fatalf("card still due after review: %s", due.Raw)
	}
	a.Clock.Advance(25 * time.Hour)
	if due := s.must(t, 200, "GET", "/me/revision", nil); len(due.Body["items"].([]any)) != 1 || due.Body["dueCount"].(float64) != 1 {
		t.Fatalf("card should be due tomorrow: %s", due.Raw)
	}
	g = s.must(t, 200, "POST", "/revision/cards/"+cid+"/grade", map[string]any{"grade": "good"})
	if g.Body["intervalDays"].(float64) != 3 {
		t.Fatalf("second good review should be 3 days: %s", g.Raw)
	}
}

func TestRecommendationsFollowWeakness(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "recs@example.com")
	res := s.must(t, 200, "GET", "/me/recommendations?subject=geotechnical-engineering", nil)
	items := res.Body["items"].([]any)
	if len(items) == 0 {
		t.Fatalf("new student should get a starting suggestion: %s", res.Raw)
	}
	topic := a.TopicID("three-phase-system")
	q := firstMCQ(t, a, topic)
	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": mcqAnswer(t, a, q, false), "timeSpentMs": 900})
	res = s.must(t, 200, "GET", "/me/recommendations?subject=geotechnical-engineering", nil)
	first := res.Body["items"].([]any)[0].(map[string]any)
	if first["kind"] != "mistakes" || first["topicId"] != topic {
		t.Fatalf("open mistake should come first: %s", res.Raw)
	}
}
