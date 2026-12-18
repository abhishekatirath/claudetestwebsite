package content_test

import (
	"strings"
	"testing"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type R = testapp.Request

// The question text used here is a placeholder for testing the plumbing
// only; it is not technical content.
func mcq(topic string) map[string]any {
	return map[string]any{
		"type": "mcq_single", "stemMd": "Placeholder question used by automated tests.",
		"options": []map[string]any{
			{"bodyMd": "Option one", "isCorrect": false},
			{"bodyMd": "SECRET-CORRECT-OPTION", "isCorrect": true},
			{"bodyMd": "Option three", "isCorrect": false},
		},
		"explanationMd": "SECRET-EXPLANATION", "topicIds": []string{topic},
		"difficulty": 2, "learningLevel": "gate", "marksHint": 1,
	}
}

func TestQuestionLifecycleAndAnswerSecrecy(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	topic := app.TopicID("compaction-of-soils")
	author, _ := app.UserWithRole("author@example.com", auth.RoleAuthor)
	student, _ := app.Register("student@example.com", "a-long-password", "S")

	created := app.Do(R{Method: "POST", Path: "/api/v1/author/questions", Token: author, Body: mcq(topic)})
	if created.Code != 201 || created.Body["reviewStatus"] != "draft" || created.Body["isOfficialPyq"] != false {
		t.Fatalf("create: %d %s", created.Code, created.Raw)
	}
	id := created.Body["id"].(string)
	opts := created.Body["options"].([]any)
	if opts[1].(map[string]any)["label"] != "B" || opts[1].(map[string]any)["isCorrect"] != true {
		t.Errorf("options = %v", opts)
	}

	// Drafts are invisible to students.
	if res := app.Do(R{Method: "GET", Path: "/api/v1/questions/" + id, Token: student}); res.Code != 404 {
		t.Errorf("student saw draft: %d", res.Code)
	}
	// Students cannot use author endpoints.
	if res := app.Do(R{Method: "GET", Path: "/api/v1/author/questions/" + id, Token: student}); res.Code != 403 {
		t.Errorf("student author view: %d", res.Code)
	}

	// Submit for review, after which the author cannot edit.
	sub := app.Do(R{Method: "POST", Path: "/api/v1/author/questions/" + id + "/submit", Token: author})
	if sub.Code != 200 || sub.Body["reviewStatus"] != "in_review" {
		t.Fatalf("submit: %d %s", sub.Code, sub.Raw)
	}
	if res := app.Do(R{Method: "PUT", Path: "/api/v1/author/questions/" + id, Token: author, Body: mcq(topic)}); res.Code != 409 {
		t.Errorf("edit in review: %d", res.Code)
	}

	// Once published (reviewer workflow is Day 51) students see it without
	// any answer information.
	app.Exec("UPDATE questions SET review_status = 'published' WHERE id = $1", id)
	res := app.Do(R{Method: "GET", Path: "/api/v1/questions/" + id, Token: student})
	if res.Code != 200 || len(res.Body["options"].([]any)) != 3 {
		t.Fatalf("student view: %d %s", res.Code, res.Raw)
	}
	body := string(res.Raw)
	for _, leak := range []string{"isCorrect", "SECRET-EXPLANATION", "explanation", "numericAnswer"} {
		if strings.Contains(body, leak) {
			t.Errorf("student view leaks %q: %s", leak, body)
		}
	}
	// It still lists the option text (the correct one is just not marked).
	if !strings.Contains(body, "SECRET-CORRECT-OPTION") {
		t.Error("option text missing")
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/questions/" + id}); res.Code != 401 {
		t.Errorf("anonymous question: %d", res.Code)
	}
}

func TestQuestionValidation(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	topic := app.TopicID("compaction-of-soils")
	author, _ := app.UserWithRole("author@example.com", auth.RoleAuthor)

	with := func(change func(m map[string]any)) map[string]any {
		m := mcq(topic)
		change(m)
		return m
	}
	twoCorrect := []map[string]any{{"bodyMd": "a", "isCorrect": true}, {"bodyMd": "b", "isCorrect": true}}
	cases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"single with two correct", with(func(m map[string]any) { m["options"] = twoCorrect }), "options"},
		{"multi with none correct", with(func(m map[string]any) {
			m["type"] = "mcq_multi"
			m["options"] = []map[string]any{{"bodyMd": "a"}, {"bodyMd": "b"}}
		}), "options"},
		{"one option", with(func(m map[string]any) { m["options"] = twoCorrect[:1] }), "options"},
		{"numeric without range", with(func(m map[string]any) { m["type"] = "numeric"; delete(m, "options") }), "numericAnswer"},
		{"numeric min above max", with(func(m map[string]any) {
			m["type"] = "numeric"
			delete(m, "options")
			m["numericAnswer"] = map[string]any{"min": 2, "max": 1}
		}), "numericAnswer"},
		{"disabled type", with(func(m map[string]any) { m["type"] = "match" }), "type"},
		{"unknown topic", with(func(m map[string]any) { m["topicIds"] = []string{"00000000-0000-0000-0000-000000000000"} }), "topicIds"},
		{"no topic", with(func(m map[string]any) { m["topicIds"] = []string{} }), "topicIds"},
		{"bad difficulty", with(func(m map[string]any) { m["difficulty"] = 9 }), "difficulty"},
	}
	for _, c := range cases {
		res := app.Do(R{Method: "POST", Path: "/api/v1/author/questions", Token: author, Body: c.body})
		fields, _ := res.Body["error"].(map[string]any)["fields"].(map[string]any)
		if res.Code != 422 || fields[c.field] == nil {
			t.Errorf("%s: %d %s", c.name, res.Code, res.Raw)
		}
	}

	// Authors cannot set the official previous-year flag.
	pyq := with(func(m map[string]any) { m["isOfficialPyq"] = true })
	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/questions", Token: author, Body: pyq}); res.Code != 400 {
		t.Errorf("isOfficialPyq accepted: %d %s", res.Code, res.Raw)
	}

	// A numeric question works and keeps its range for staff.
	num := with(func(m map[string]any) {
		m["type"] = "numeric"
		delete(m, "options")
		m["numericAnswer"] = map[string]any{"min": 1.25, "max": 1.35, "units": "kN", "decimalPlaces": 2}
	})
	res := app.Do(R{Method: "POST", Path: "/api/v1/author/questions", Token: author, Body: num})
	na, _ := res.Body["numericAnswer"].(map[string]any)
	if res.Code != 201 || na["min"] != 1.25 || na["max"] != 1.35 || na["units"] != "kN" {
		t.Errorf("numeric: %d %s", res.Code, res.Raw)
	}
}

func TestQuestionEditingRules(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	topic := app.TopicID("compaction-of-soils")
	a1, _ := app.UserWithRole("a1@example.com", auth.RoleAuthor)
	a2, _ := app.UserWithRole("a2@example.com", auth.RoleAuthor)
	reviewer, _ := app.UserWithRole("rev@example.com", auth.RoleReviewer)
	admin, _ := app.Admin("admin@example.com")

	noExpl := mcq(topic)
	noExpl["explanationMd"] = ""
	q := app.Do(R{Method: "POST", Path: "/api/v1/author/questions", Token: a1, Body: noExpl})
	id := q.Body["id"].(string)

	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/questions/" + id + "/submit", Token: a1}); res.Code != 422 {
		t.Errorf("submit without explanation: %d", res.Code)
	}
	if res := app.Do(R{Method: "PUT", Path: "/api/v1/author/questions/" + id, Token: a2, Body: mcq(topic)}); res.Code != 403 {
		t.Errorf("other author edit: %d", res.Code)
	}
	if res := app.Do(R{Method: "PUT", Path: "/api/v1/author/questions/" + id, Token: reviewer, Body: mcq(topic)}); res.Code != 403 {
		t.Errorf("reviewer edit: %d", res.Code)
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/author/questions/" + id, Token: reviewer}); res.Code != 200 {
		t.Errorf("reviewer read: %d", res.Code)
	}
	upd := app.Do(R{Method: "PUT", Path: "/api/v1/author/questions/" + id, Token: admin, Body: mcq(topic)})
	if upd.Code != 200 || upd.Body["explanationMd"] != "SECRET-EXPLANATION" {
		t.Fatalf("admin edit: %d %s", upd.Code, upd.Raw)
	}
	changeType := mcq(topic)
	changeType["type"] = "mcq_multi"
	if res := app.Do(R{Method: "PUT", Path: "/api/v1/author/questions/" + id, Token: a1, Body: changeType}); res.Code != 422 {
		t.Errorf("type change: %d", res.Code)
	}

	list := app.Do(R{Method: "GET", Path: "/api/v1/author/questions?mine=true", Token: a1})
	if n := len(list.Body["items"].([]any)); n != 1 {
		t.Errorf("mine = %d", n)
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/author/questions?status=bogus", Token: a1}); res.Code != 422 {
		t.Errorf("bad status filter: %d", res.Code)
	}

	// Every write is audited.
	var n int
	_ = app.Pool.QueryRow(t.Context(), "SELECT count(*) FROM audit_log WHERE entity = 'question'").Scan(&n)
	if n != 2 {
		t.Errorf("audit rows = %d, want 2", n)
	}
}

func TestLessons(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	topic := app.TopicID("compaction-of-soils")
	author, _ := app.UserWithRole("author@example.com", auth.RoleAuthor)
	student, _ := app.Register("s@example.com", "a-long-password", "S")

	body := map[string]any{"topicId": topic, "slug": "Intro", "title": "Placeholder lesson", "bodyMd": "short",
		"learningLevel": "btech", "difficulty": 1, "estMinutes": 10, "minReadSeconds": 60}
	l := app.Do(R{Method: "POST", Path: "/api/v1/author/lessons", Token: author, Body: body})
	if l.Code != 201 || l.Body["slug"] != "intro" || l.Body["reviewStatus"] != "draft" {
		t.Fatalf("create lesson: %d %s", l.Code, l.Raw)
	}
	id := l.Body["id"].(string)
	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/lessons", Token: author, Body: body}); res.Code != 422 {
		t.Errorf("duplicate slug: %d %s", res.Code, res.Raw)
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/lessons/" + id + "/submit", Token: author}); res.Code != 422 {
		t.Errorf("submit near-empty lesson: %d", res.Code)
	}
	body["bodyMd"] = strings.Repeat("Placeholder lesson text for tests. ", 5)
	if res := app.Do(R{Method: "PUT", Path: "/api/v1/author/lessons/" + id, Token: author, Body: body}); res.Code != 200 {
		t.Fatalf("update lesson: %d %s", res.Code, res.Raw)
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/lessons/" + id + "/submit", Token: author}); res.Code != 200 || res.Body["reviewStatus"] != "in_review" {
		t.Errorf("submit lesson: %d %s", res.Code, res.Raw)
	}

	if res := app.Do(R{Method: "GET", Path: "/api/v1/lessons/" + id}); res.Code != 404 {
		t.Errorf("unpublished lesson visible: %d", res.Code)
	}
	app.Exec("UPDATE lessons SET review_status = 'published' WHERE id = $1", id)
	res := app.Do(R{Method: "GET", Path: "/api/v1/lessons/" + id, Token: student})
	if res.Code != 200 || res.Body["reviewStatus"] != nil || res.Body["title"] != "Placeholder lesson" {
		t.Errorf("published lesson: %d %s", res.Code, res.Raw)
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/author/lessons", Token: student, Body: body}); res.Code != 403 {
		t.Errorf("student create lesson: %d", res.Code)
	}
}
