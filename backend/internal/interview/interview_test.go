package interview_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/devseed"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

// Texts here are placeholders for testing the plumbing, not technical content.

type user struct {
	a     *testapp.App
	token string
}

func (u user) must(t *testing.T, code int, method, path string, body any) *testapp.Response {
	t.Helper()
	res := u.a.Do(testapp.Request{Method: method, Path: "/api/v1" + path, Token: u.token, Body: body})
	if res.Code != code {
		t.Fatalf("%s %s: status %d, want %d; body %s", method, path, res.Code, code, res.Raw)
	}
	return res
}

func TestInterviewHall(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	authorTok, _ := a.UserWithRole("author@example.com", "author")
	reviewerTok, _ := a.UserWithRole("reviewer@example.com", "reviewer")
	author, reviewer := user{a, authorTok}, user{a, reviewerTok}
	stTok, _ := a.Register("s@example.com", "student-password-1", "Student")
	s := user{a, stTok}

	author.must(t, 422, "POST", "/author/interview", map[string]any{"questionMd": "x", "modelAnswerMd": "y", "role": "astronaut"})
	q := author.must(t, 201, "POST", "/author/interview", map[string]any{
		"role": "psu", "questionMd": "Placeholder interview question?", "modelAnswerMd": "MODEL-ANSWER-SECRET",
		"keyPoints": []string{"Point one", " ", "Point two"}})
	id := q.Body["id"].(string)
	if len(q.Body["keyPoints"].([]any)) != 2 {
		t.Fatalf("blank key point kept: %s", q.Raw)
	}
	author.must(t, 200, "POST", "/author/interview/"+id+"/submit", nil)
	author.must(t, 409, "PUT", "/author/interview/"+id, map[string]any{"questionMd": "Changed question", "modelAnswerMd": "Changed"})
	reviewer.must(t, 200, "POST", "/review/interview/"+id+"/decision", map[string]any{"decision": "approved"})
	reviewer.must(t, 200, "POST", "/review/interview/"+id+"/publish", nil)

	list := s.must(t, 200, "GET", "/interview/questions?role=psu", nil)
	if strings.Contains(string(list.Raw), "MODEL-ANSWER-SECRET") || len(list.Body["items"].([]any)) != 1 {
		t.Fatalf("list leaks model answer or misses item: %s", list.Raw)
	}
	if strings.Contains(string(s.must(t, 200, "GET", "/interview/questions/"+id, nil).Raw), "MODEL-ANSWER-SECRET") {
		t.Fatal("detail leaks model answer")
	}
	s.must(t, 422, "POST", "/interview/questions/"+id+"/attempts", map[string]any{"confidence": 4})
	res := s.must(t, 200, "POST", "/interview/questions/"+id+"/attempts", map[string]any{"confidence": 2, "notes": "My notes"})
	// 5 XP for the practice + 10 XP for the "Practise an interview question" daily mission (Day 88).
	if res.Body["modelAnswerMd"] != "MODEL-ANSWER-SECRET" || res.Body["progress"].(map[string]any)["xpAwarded"].(float64) != 15 {
		t.Fatalf("attempt: %s", res.Raw)
	}
	// Same question again today: no more XP.
	res = s.must(t, 200, "POST", "/interview/questions/"+id+"/attempts", map[string]any{"confidence": 3})
	if res.Body["progress"].(map[string]any)["xpAwarded"].(float64) != 0 {
		t.Fatalf("XP paid twice: %s", res.Raw)
	}
	list = s.must(t, 200, "GET", "/interview/questions", nil)
	item := list.Body["items"].([]any)[0].(map[string]any)
	if item["tries"].(float64) != 2 || item["bestConfidence"].(float64) != 3 {
		t.Fatalf("progress on list: %s", list.Raw)
	}
}

func TestLeaderboardsAndTutor(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	ctx := context.Background()
	if err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error { _, _, err := devseed.Seed(ctx, tx); return err }); err != nil {
		t.Fatal(err)
	}
	tok1, r1 := a.Register("visible@example.com", "student-password-1", "Visible")
	tok2, r2 := a.Register("hidden@example.com", "student-password-1", "Hidden")
	s1, s2 := user{a, tok1}, user{a, tok2}
	id2 := r2.Body["user"].(map[string]any)["id"].(string)
	_ = r1
	a.Exec("UPDATE student_profiles SET leaderboard_opt_in = false WHERE user_id = $1", id2)
	// Activity today for both.
	for _, u := range []user{s1, s2} {
		u.must(t, 200, "GET", "/me/missions", nil)
	}
	a.Exec("INSERT INTO user_activity_days (user_id, day) SELECT id, current_date FROM users ON CONFLICT DO NOTHING")

	lb := s1.must(t, 200, "GET", "/leaderboards/consistency", nil)
	raw := string(lb.Raw)
	if !strings.Contains(raw, "Visible") || strings.Contains(raw, "Hidden") || strings.Contains(raw, "@example.com") {
		t.Fatalf("leaderboard privacy: %s", raw)
	}
	if lb.Body["me"] == nil {
		t.Fatalf("own rank missing: %s", raw)
	}
	s1.must(t, 200, "GET", "/leaderboards/accuracy", nil)
	s1.must(t, 404, "GET", "/leaderboards/xp", nil)
	a.Exec("UPDATE app_settings SET value = 'false' WHERE key = 'leaderboards_enabled'")
	s1.must(t, 404, "GET", "/leaderboards/consistency", nil)

	// Study helper: off by default.
	st := s1.must(t, 200, "GET", "/tutor/status", nil)
	if st.Body["enabled"] != false {
		t.Fatalf("tutor should start off: %s", st.Raw)
	}
	s1.must(t, 404, "POST", "/tutor/ask", map[string]any{"question": "how do lessons work"})
	a.Exec("UPDATE app_settings SET value = 'true' WHERE key = 'tutor_enabled'")
	s1.must(t, 422, "POST", "/tutor/ask", map[string]any{"question": "x"})
	ans := s1.must(t, 200, "POST", "/tutor/ask", map[string]any{"question": "mark complete button"})
	if len(ans.Body["results"].([]any)) == 0 {
		t.Fatalf("no results from published lessons: %s", ans.Raw)
	}
	none := s1.must(t, 200, "POST", "/tutor/ask", map[string]any{"question": "zzqx unknownword"})
	if len(none.Body["results"].([]any)) != 0 {
		t.Fatalf("unexpected results: %s", none.Raw)
	}
	// A draft lesson is never searched (docs/13).
	a.Exec(`INSERT INTO lessons (topic_id, slug, title, body_md, review_status)
		SELECT topic_id, 'draft-secret', 'Draft secret', 'quixoticdraftword appears only in a draft', 'draft' FROM lessons LIMIT 1`)
	draft := s1.must(t, 200, "POST", "/tutor/ask", map[string]any{"question": "quixoticdraftword"})
	if len(draft.Body["results"].([]any)) != 0 {
		t.Fatalf("draft lesson leaked: %s", draft.Raw)
	}
	var logged int
	_ = a.Pool.QueryRow(ctx, "SELECT count(*) FROM tutor_queries").Scan(&logged)
	if logged != 3 {
		t.Fatalf("logged queries = %d", logged)
	}
}
