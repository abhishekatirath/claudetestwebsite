package assessment_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type student struct {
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

func newStudent(t *testing.T, a *testapp.App, email string) student {
	t.Helper()
	tok, res := a.Register(email, "student-password-1", "Student")
	id := res.Body["user"].(map[string]any)["id"].(string)
	a.Exec(`INSERT INTO student_profiles (user_id, exam_id) SELECT $1, id FROM exams WHERE code = 'GATE_CE'
		ON CONFLICT (user_id) DO UPDATE SET exam_id = EXCLUDED.exam_id`, id)
	return student{a, tok, id}
}

func (s student) do(method, path string, body any) *testapp.Response {
	return s.a.Do(testapp.Request{Method: method, Path: "/api/v1" + path, Token: s.token, Body: body})
}

func (s student) must(t *testing.T, code int, method, path string, body any) *testapp.Response {
	t.Helper()
	res := s.do(method, path, body)
	if res.Code != code {
		t.Fatalf("%s %s: status %d, want %d; body %s", method, path, res.Code, code, res.Raw)
	}
	return res
}

// answer builds a correct (or wrong) answer from the database key.
func answer(t *testing.T, a *testapp.App, qid string, correct bool) map[string]any {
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
		v := (lo + hi) / 2
		if !correct {
			v = hi + 100
		}
		return map[string]any{"value": v}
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

func questionsOfType(t *testing.T, a *testapp.App, topic, typ string) []string {
	t.Helper()
	rows, err := a.Pool.Query(context.Background(), `SELECT q.id::text FROM questions q JOIN question_topics qt ON qt.question_id = q.id
		WHERE qt.topic_id = $1 AND q.type_code = $2 ORDER BY q.difficulty, q.id`, topic, typ)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func progressOf(res *testapp.Response) map[string]any {
	p, _ := res.Body["progress"].(map[string]any)
	return p
}

func TestPracticeNextHidesAnswers(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "next@example.com")
	topic := a.TopicID("three-phase-system")
	res := s.must(t, http.StatusOK, "GET", "/practice/topics/"+topic+"/next", nil)
	if res.Body["question"] == nil || res.Body["reason"] != "adaptive" {
		t.Fatalf("want an adaptive question, got %s", res.Raw)
	}
	raw := string(res.Raw)
	for _, leak := range []string{"isCorrect", "is_correct", "explanation", "minValue", "numericMin"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("next question leaks %q: %s", leak, raw)
		}
	}
	// A locked region cannot be practised yet.
	locked := a.TopicID("one-dimensional-flow")
	if r := s.do("GET", "/practice/topics/"+locked+"/next", nil); r.Code != http.StatusForbidden || r.ErrorCode() != "chapter_locked" {
		t.Fatalf("locked topic: %d %s", r.Code, r.Raw)
	}
	// No sign-in, no practice.
	if r := a.Do(testapp.Request{Method: "GET", Path: "/api/v1/practice/topics/" + topic + "/next"}); r.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", r.Code)
	}
}

func TestPracticeAnswerTypes(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "answer@example.com")
	topic := a.TopicID("three-phase-system")
	single := questionsOfType(t, a, topic, "mcq_single")[0]
	multi := questionsOfType(t, a, topic, "mcq_multi")[0]
	num := questionsOfType(t, a, topic, "numeric")[0]

	// Day 24: single-answer MCQ.
	res := s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": single, "answer": answer(t, a, single, true), "timeSpentMs": 20000})
	if res.Body["isCorrect"] != true || res.Body["explanationMd"] == "" || res.Body["correctOptionIds"] == nil {
		t.Fatalf("correct single: %s", res.Raw)
	}
	p := progressOf(res)
	if p["xpAwarded"].(float64) <= 0 || p["streak"].(float64) != 1 {
		t.Fatalf("progress: %v", p)
	}
	if !strings.Contains(string(res.Raw), `"first_steps"`) {
		t.Fatalf("expected First Steps badge: %s", res.Raw)
	}
	// The same question again within 72 hours pays no XP.
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": single, "answer": answer(t, a, single, true), "timeSpentMs": 1000})
	if progressOf(res)["xpAwarded"].(float64) != 0 {
		t.Fatalf("repeat answer paid XP: %s", res.Raw)
	}

	// Day 25: multiple-answer MCQ needs the exact set.
	ans := answer(t, a, multi, true)
	partial := map[string]any{"optionIds": ans["optionIds"].([]string)[:1]}
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": multi, "answer": partial, "timeSpentMs": 1000})
	if res.Body["isCorrect"] != false {
		t.Fatalf("partial MSQ counted correct: %s", res.Raw)
	}
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": multi, "answer": ans, "timeSpentMs": 1000})
	if res.Body["isCorrect"] != true {
		t.Fatalf("full MSQ: %s", res.Raw)
	}

	// Day 26: numerical answer in range.
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": num, "answer": answer(t, a, num, true), "timeSpentMs": 1000})
	if res.Body["isCorrect"] != true || res.Body["numericMin"] == nil {
		t.Fatalf("numeric: %s", res.Raw)
	}
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": num, "answer": answer(t, a, num, false), "timeSpentMs": 1000})
	if res.Body["isCorrect"] != false {
		t.Fatalf("wrong numeric: %s", res.Raw)
	}

	// Invalid answers are rejected, not marked wrong.
	two := answer(t, a, multi, true) // two options for a single-answer question
	for name, body := range map[string]map[string]any{
		"two options for single": {"questionId": single, "answer": two},
		"number for mcq":         {"questionId": single, "answer": map[string]any{"value": 3}},
		"option for numeric":     {"questionId": num, "answer": answer(t, a, single, true)},
		"empty":                  {"questionId": single, "answer": map[string]any{}},
		"unknown field":          {"questionId": single, "answer": answer(t, a, single, true), "isCorrect": true},
	} {
		if r := s.do("POST", "/practice/answers", body); r.Code != http.StatusUnprocessableEntity && r.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d %s", name, r.Code, r.Raw)
		}
	}

	// Wrong answers are stored as mistakes; mastery and ratings are kept.
	var mistakes, attempts int
	var rating float64
	ctx := context.Background()
	_ = a.Pool.QueryRow(ctx, "SELECT count(*) FROM mistake_records WHERE user_id = $1", s.id).Scan(&mistakes)
	_ = a.Pool.QueryRow(ctx, "SELECT attempts FROM topic_mastery WHERE user_id = $1 AND topic_id = $2", s.id, topic).Scan(&attempts)
	_ = a.Pool.QueryRow(ctx, "SELECT rating FROM student_topic_ratings WHERE user_id = $1 AND topic_id = $2", s.id, topic).Scan(&rating)
	if mistakes != 2 || attempts != 6 || rating == 1000 {
		t.Fatalf("mistakes %d attempts %d rating %v", mistakes, attempts, rating)
	}
}

func TestAdaptiveReviewsMistakes(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "adaptive@example.com")
	topic := a.TopicID("three-phase-system")
	q := questionsOfType(t, a, topic, "mcq_single")[0]
	s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": answer(t, a, q, false), "timeSpentMs": 1000})
	// Straight away, something else is picked.
	res := s.must(t, 200, "GET", "/practice/topics/"+topic+"/next", nil)
	if res.Body["question"].(map[string]any)["id"] == q {
		t.Fatalf("missed question repeated immediately")
	}
	// An hour later, the missed question comes back for review.
	a.Clock.Advance(61 * time.Minute)
	res = s.must(t, 200, "GET", "/practice/topics/"+topic+"/next", nil)
	if res.Body["reason"] != "review" || res.Body["question"].(map[string]any)["id"] != q {
		t.Fatalf("want review of missed question, got %s", res.Raw)
	}
}

func TestLessonStartAndComplete(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "lesson@example.com")
	var lesson string
	if err := a.Pool.QueryRow(context.Background(), "SELECT id::text FROM lessons WHERE slug = 'demo-three-phase-system'").Scan(&lesson); err != nil {
		t.Fatal(err)
	}
	if r := s.do("POST", "/lessons/"+lesson+"/complete", nil); r.ErrorCode() != "lesson_not_started" {
		t.Fatalf("complete before start: %d %s", r.Code, r.Raw)
	}
	res := s.must(t, 200, "POST", "/lessons/"+lesson+"/start", nil)
	if res.Body["completedAt"] != nil || res.Body["lesson"] == nil {
		t.Fatalf("start: %s", res.Raw)
	}
	if r := s.do("POST", "/lessons/"+lesson+"/complete", nil); r.ErrorCode() != "lesson_too_quick" {
		t.Fatalf("complete too quickly: %d %s", r.Code, r.Raw)
	}
	a.Clock.Advance(10 * time.Second)
	res = s.must(t, 200, "POST", "/lessons/"+lesson+"/complete", nil)
	if res.Body["completedAt"] == nil || progressOf(res)["xpAwarded"].(float64) < 20 {
		t.Fatalf("complete: %s", res.Raw)
	}
	if !strings.Contains(string(res.Raw), "bookworm") {
		t.Fatalf("expected Bookworm badge: %s", res.Raw)
	}
	// Completing again changes nothing.
	res = s.must(t, 200, "POST", "/lessons/"+lesson+"/complete", nil)
	if res.Body["progress"] != nil {
		t.Fatalf("second complete paid again: %s", res.Raw)
	}
}

func attemptQuestions(res *testapp.Response) []map[string]any {
	var out []map[string]any
	for _, q := range res.Body["questions"].([]any) {
		out = append(out, q.(map[string]any))
	}
	return out
}

func qid(q map[string]any) string { return q["question"].(map[string]any)["id"].(string) }
func qtype(q map[string]any) string {
	return q["question"].(map[string]any)["type"].(string)
}

func TestTopicTestFlow(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "test@example.com")
	other := newStudent(t, a, "other@example.com")
	topic := a.TopicID("three-phase-system")

	res := s.must(t, http.StatusCreated, "POST", "/topics/"+topic+"/tests", nil)
	id := res.Body["id"].(string)
	qs := attemptQuestions(res)
	if len(qs) != 8 || res.Body["deadlineAt"] == nil || res.Body["status"] != "in_progress" {
		t.Fatalf("start: %s", res.Raw)
	}
	if strings.Contains(string(res.Raw), "isCorrect") || strings.Contains(string(res.Raw), "explanation") {
		t.Fatalf("attempt leaks answers: %s", res.Raw)
	}
	// Starting again resumes the same attempt.
	if again := s.must(t, 200, "POST", "/topics/"+topic+"/tests", nil); again.Body["id"] != id {
		t.Fatalf("did not resume")
	}

	// Answer: one MCQ right, one MCQ wrong (negative marks), one NAT wrong (no negative), rest blank.
	var right, wrong, natWrong map[string]any
	for _, q := range qs {
		switch {
		case qtype(q) == "mcq_single" && right == nil:
			right = q
		case qtype(q) == "mcq_single" && wrong == nil:
			wrong = q
		case qtype(q) == "numeric" && natWrong == nil:
			natWrong = q
		}
	}
	path := func(q map[string]any) string { return "/attempts/" + id + "/answers/" + qid(q) }
	s.must(t, 200, "PUT", path(right), map[string]any{"answer": answer(t, a, qid(right), true), "timeSpentMs": 5000})
	s.must(t, 200, "PUT", path(wrong), map[string]any{"answer": answer(t, a, qid(wrong), false), "markedForReview": true, "timeSpentMs": 5000})
	s.must(t, 200, "PUT", path(natWrong), map[string]any{"answer": answer(t, a, qid(natWrong), false), "timeSpentMs": 5000})
	// Save and clear works too.
	var blank map[string]any
	for _, q := range qs {
		if q["question"] != nil && qid(q) != qid(right) && qid(q) != qid(wrong) && qid(q) != qid(natWrong) {
			blank = q
			break
		}
	}
	s.must(t, 200, "PUT", path(blank), map[string]any{"answer": answer(t, a, qid(blank), true)})
	s.must(t, 200, "PUT", path(blank), map[string]any{"answer": nil})
	// Bad answers and other people are refused.
	if r := s.do("PUT", path(right), map[string]any{"answer": map[string]any{"value": 1}}); r.Code != 422 {
		t.Fatalf("bad saved answer: %d", r.Code)
	}
	if r := other.do("GET", "/attempts/"+id, nil); r.Code != 404 {
		t.Fatalf("other student saw attempt: %d", r.Code)
	}
	if r := other.do("PUT", path(right), map[string]any{"answer": nil}); r.Code != 404 {
		t.Fatalf("other student saved: %d", r.Code)
	}

	view := s.must(t, 200, "GET", "/attempts/"+id, nil)
	answered, marked := 0, 0
	for _, q := range attemptQuestions(view) {
		if q["answer"] != nil {
			answered++
		}
		if q["markedForReview"] == true {
			marked++
		}
	}
	if answered != 3 || marked != 1 {
		t.Fatalf("answered %d marked %d", answered, marked)
	}
	if r := s.do("GET", "/attempts/"+id+"/result", nil); r.ErrorCode() != "attempt_in_progress" {
		t.Fatalf("result before submit: %s", r.Raw)
	}

	res = s.must(t, 200, "POST", "/attempts/"+id+"/submit", nil)
	rm, wm := right["marks"].(float64), wrong["marks"].(float64)
	want := rm - roundTo(wm*0.3333, 2)
	if got := res.Body["score"].(float64); fmt.Sprintf("%.2f", got) != fmt.Sprintf("%.2f", want) {
		t.Fatalf("score %v want %v (%s)", got, want, res.Raw)
	}
	if res.Body["correct"].(float64) != 1 || res.Body["wrong"].(float64) != 2 || res.Body["unanswered"].(float64) != 5 {
		t.Fatalf("counts: %s", res.Raw)
	}
	if res.Body["passed"] != nil || progressOf(res) == nil {
		t.Fatalf("topic test result: %s", res.Raw)
	}
	for _, q := range res.Body["questions"].([]any) {
		if q.(map[string]any)["explanationMd"] == "" {
			t.Fatalf("result review lacks explanation")
		}
	}
	if r := s.do("POST", "/attempts/"+id+"/submit", nil); r.ErrorCode() != "attempt_closed" {
		t.Fatalf("double submit: %s", r.Raw)
	}
	if r := s.do("PUT", path(right), map[string]any{"answer": nil}); r.ErrorCode() != "attempt_closed" {
		t.Fatalf("save after submit: %s", r.Raw)
	}
	s.must(t, 200, "GET", "/attempts/"+id+"/result", nil)
}

func roundTo(f float64, places int) float64 {
	p := 1.0
	for range places {
		p *= 10
	}
	return float64(int(f*p+0.5)) / p
}

func TestTestTimeUpSubmitsAutomatically(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "late@example.com")
	topic := a.TopicID("index-properties")
	res := s.must(t, 201, "POST", "/topics/"+topic+"/tests", nil)
	id := res.Body["id"].(string)
	q := attemptQuestions(res)[0]
	s.must(t, 200, "PUT", "/attempts/"+id+"/answers/"+qid(q), map[string]any{"answer": answer(t, a, qid(q), true)})
	a.Clock.Advance(3 * time.Hour)
	if r := s.do("PUT", "/attempts/"+id+"/answers/"+qid(q), map[string]any{"answer": nil}); r.ErrorCode() != "attempt_closed" {
		t.Fatalf("late save: %d %s", r.Code, r.Raw)
	}
	res = s.must(t, 200, "GET", "/attempts/"+id+"/result", nil)
	if res.Body["status"] != "expired" || res.Body["correct"].(float64) != 1 {
		t.Fatalf("expired result: %s", res.Raw)
	}
	// A new start makes a new attempt.
	if r := s.must(t, 201, "POST", "/topics/"+topic+"/tests", nil); r.Body["id"] == id {
		t.Fatalf("reused expired attempt")
	}
}

func TestBossChallenge(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "boss@example.com")
	var chapter string
	if err := a.Pool.QueryRow(context.Background(), "SELECT id::text FROM chapters WHERE slug = 'soil-properties'").Scan(&chapter); err != nil {
		t.Fatal(err)
	}
	res := s.must(t, 201, "POST", "/chapters/"+chapter+"/boss", nil)
	id := res.Body["id"].(string)
	qs := attemptQuestions(res)
	if len(qs) != 15 || res.Body["kind"] != "boss" {
		t.Fatalf("boss: %d questions, %s", len(qs), res.Body["kind"])
	}
	for _, q := range qs {
		s.must(t, 200, "PUT", "/attempts/"+id+"/answers/"+qid(q), map[string]any{"answer": answer(t, a, qid(q), true)})
	}
	res = s.must(t, 200, "POST", "/attempts/"+id+"/submit", nil)
	if res.Body["passed"] != true || !strings.Contains(string(res.Raw), "gatekeeper") {
		t.Fatalf("boss result: %s", res.Raw)
	}
	b := s.must(t, 200, "GET", "/me/bosses", nil)
	if len(b.Body["items"].([]any)) != 1 {
		t.Fatalf("bosses: %s", b.Raw)
	}
	// The locked next region has no boss yet.
	var next string
	_ = a.Pool.QueryRow(context.Background(), "SELECT id::text FROM chapters WHERE slug = 'permeability-and-seepage'").Scan(&next)
	if r := s.do("POST", "/chapters/"+next+"/boss", nil); r.ErrorCode() != "chapter_locked" {
		t.Fatalf("locked boss: %s", r.Raw)
	}
}

func TestMissionsStreakAndStats(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "missions@example.com")
	topic := a.TopicID("soil-classification")
	m := s.must(t, 200, "GET", "/me/missions", nil)
	if len(m.Body["items"].([]any)) != 4 {
		t.Fatalf("missions: %s", m.Raw)
	}
	ids := append(questionsOfType(t, a, topic, "mcq_single"), questionsOfType(t, a, topic, "numeric")...)
	var completed []string
	for _, q := range ids[:5] {
		res := s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": answer(t, a, q, true)})
		for _, c := range progressOf(res)["missionsCompleted"].([]any) {
			completed = append(completed, c.(string))
		}
	}
	if len(completed) != 2 {
		t.Fatalf("want answer-5 and correct-3 missions done, got %v", completed)
	}
	m = s.must(t, 200, "GET", "/me/missions", nil)
	done := 0
	for _, it := range m.Body["items"].([]any) {
		if it.(map[string]any)["completed"] == true {
			done++
		}
	}
	if done != 2 {
		t.Fatalf("missions after: %s", m.Raw)
	}

	// Streak: next day continues, a missed day resets.
	a.Clock.Advance(24 * time.Hour)
	res := s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": ids[0], "answer": answer(t, a, ids[0], true)})
	if progressOf(res)["streak"].(float64) != 2 {
		t.Fatalf("streak day 2: %v", progressOf(res))
	}
	a.Clock.Advance(72 * time.Hour)
	res = s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": ids[0], "answer": answer(t, a, ids[0], true)})
	if progressOf(res)["streak"].(float64) != 1 {
		t.Fatalf("streak after gap: %v", progressOf(res))
	}

	st := s.must(t, 200, "GET", "/me/stats?subject=geotechnical-engineering", nil)
	var found bool
	for _, tp := range st.Body["topics"].([]any) {
		tm := tp.(map[string]any)
		if tm["topicId"] == topic {
			found = tm["attempts"].(float64) == 7 && tm["mastery"].(float64) > 0 && tm["rating"].(float64) > 1000
		}
	}
	if !found {
		t.Fatalf("stats: %s", st.Raw)
	}
	x := s.must(t, 200, "GET", "/me/xp", nil)
	if len(x.Body["items"].([]any)) == 0 {
		t.Fatalf("xp history empty")
	}
	bd := s.must(t, 200, "GET", "/me/badges", nil)
	var earned int
	for _, b := range bd.Body["items"].([]any) {
		if b.(map[string]any)["earned"] == true {
			earned++
		}
	}
	if earned == 0 {
		t.Fatalf("badges: %s", bd.Raw)
	}
	// XP cannot be written by students: there is no such endpoint.
	if r := s.do("POST", "/me/xp", map[string]any{"amount": 1000}); r.Code != http.StatusMethodNotAllowed && r.Code != http.StatusNotFound {
		t.Fatalf("xp write: %d", r.Code)
	}
}

func TestMasteryUnlocksNextRegion(t *testing.T) {
	a := setup(t)
	s := newStudent(t, a, "mastery@example.com")
	// Drive mastery of every topic in region 1 high by answering correctly.
	rows, err := a.Pool.Query(context.Background(), `SELECT t.id::text FROM topics t JOIN chapters c ON c.id = t.chapter_id WHERE c.slug = 'soil-properties'`)
	if err != nil {
		t.Fatal(err)
	}
	topics, _ := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, topic := range topics {
		ids := questionsOfType(t, a, topic, "mcq_single")
		for i := range 15 {
			q := ids[i%len(ids)]
			s.must(t, 200, "POST", "/practice/answers", map[string]any{"questionId": q, "answer": answer(t, a, q, true), "timeSpentMs": 1000})
		}
	}
	var mastered int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM topic_mastery WHERE user_id = $1 AND mastered_at IS NOT NULL", s.id).Scan(&mastered)
	if mastered != len(topics) {
		t.Fatalf("mastered %d of %d", mastered, len(topics))
	}
	next := a.TopicID("one-dimensional-flow")
	res := s.must(t, 200, "GET", "/practice/topics/"+next+"/next", nil)
	if res.Body["reason"] != "none" {
		t.Fatalf("next region should be open (no questions there yet): %s", res.Raw)
	}
	var b []byte
	_ = a.Pool.QueryRow(context.Background(), "SELECT to_json(array_agg(rule_code)) FROM xp_transactions WHERE user_id = $1 AND rule_code = 'topic_mastered'", s.id).Scan(&b)
	var rules []string
	_ = json.Unmarshal(b, &rules)
	if len(rules) != len(topics) {
		t.Fatalf("topic_mastered XP: %v", rules)
	}
}
