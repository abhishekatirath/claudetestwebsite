package learner_test

import (
	"testing"
	"time"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type R = testapp.Request

func ids(t *testing.T, app *testapp.App) (exam, btech, diploma, track, inactiveExam string) {
	t.Helper()
	q := func(sql string) string {
		var s string
		if err := app.Pool.QueryRow(t.Context(), sql).Scan(&s); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return s
	}
	return q("SELECT id::text FROM exams WHERE code = 'GATE_CE'"),
		q("SELECT id::text FROM education_levels WHERE code = 'btech'"),
		q("SELECT id::text FROM education_levels WHERE code = 'diploma'"),
		q("SELECT id::text FROM tracks WHERE slug = 'gate-ce-2027'"),
		q("SELECT id::text FROM exams WHERE code = 'ESE_CE'")
}

func TestOnboardingFlow(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	exam, btech, diploma, track, inactive := ids(t, app)
	tok, _ := app.Register("onboard@example.com", "a-long-password", "O")

	p := app.Do(R{Method: "GET", Path: "/api/v1/me/profile", Token: tok})
	if p.Code != 200 || p.Body["onboardingStep"] != "exam" || p.Body["examId"] != nil {
		t.Fatalf("new profile: %d %s", p.Code, p.Raw)
	}

	patch := func(body map[string]any) *testapp.Response {
		return app.Do(R{Method: "PATCH", Path: "/api/v1/me/profile", Token: tok, Body: body})
	}
	if res := patch(map[string]any{"educationLevelId": btech}); res.Code != 422 {
		t.Errorf("level before exam: %d", res.Code)
	}
	if res := patch(map[string]any{"examId": inactive}); res.Code != 422 {
		t.Errorf("inactive exam: %d", res.Code)
	}

	// Day 17: choose the exam.
	res := patch(map[string]any{"examId": exam})
	if res.Code != 200 || res.Body["examId"] != exam || res.Body["onboardingStep"] != "level" {
		t.Fatalf("choose exam: %d %s", res.Code, res.Raw)
	}
	// Day 18: Diploma is not offered for GATE CE (D-15).
	if res := patch(map[string]any{"educationLevelId": diploma}); res.Code != 422 {
		t.Errorf("diploma for GATE: %d %s", res.Code, res.Raw)
	}
	next := time.Now().AddDate(1, 0, 0).Format(time.DateOnly)
	res = patch(map[string]any{"educationLevelId": btech, "trackId": track, "targetExamDate": next, "dailyMinutes": 45})
	if res.Code != 200 || res.Body["onboardingStep"] != "done" || res.Body["trackId"] != track || res.Body["dailyMinutes"] != 45.0 {
		t.Fatalf("choose level: %d %s", res.Code, res.Raw)
	}

	for name, body := range map[string]map[string]any{
		"past date":       {"targetExamDate": "2001-01-01"},
		"bad date":        {"targetExamDate": "soon"},
		"too few minutes": {"dailyMinutes": 1},
		"unknown track":   {"trackId": "00000000-0000-0000-0000-000000000000"},
		"xp field":        {"totalXp": 99999},
	} {
		if res := patch(body); res.Code != 422 && res.Code != 400 {
			t.Errorf("%s: %d %s", name, res.Code, res.Raw)
		}
	}

	// Re-sending the same exam keeps the level.
	if res := patch(map[string]any{"examId": exam}); res.Body["educationLevelId"] != btech {
		t.Errorf("same exam cleared level: %s", res.Raw)
	}

	// /me shows the same profile.
	me := app.Do(R{Method: "GET", Path: "/api/v1/me", Token: tok})
	if me.Body["profile"].(map[string]any)["onboardingStep"] != "done" {
		t.Errorf("me profile = %v", me.Body["profile"])
	}
}

func TestProgressIsReadOnly(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	tok, _ := app.Register("xp@example.com", "a-long-password", "X")

	res := app.Do(R{Method: "GET", Path: "/api/v1/me/progress", Token: tok})
	if res.Code != 200 || res.Body["totalXp"] != 0.0 || res.Body["level"] != 1.0 || res.Body["levelTitle"] != "Site Trainee" {
		t.Fatalf("progress: %d %s", res.Code, res.Raw)
	}
	if res.Body["nextLevelXp"].(float64) <= 0 {
		t.Errorf("next level xp = %v", res.Body["nextLevelXp"])
	}
	for _, m := range []string{"PATCH", "PUT", "POST"} {
		if res := app.Do(R{Method: m, Path: "/api/v1/me/progress", Token: tok, Body: map[string]any{"totalXp": 5000}}); res.Code != 405 {
			t.Errorf("%s progress: %d", m, res.Code)
		}
	}
	for _, p := range []string{"/api/v1/me/progress", "/api/v1/me/profile"} {
		if res := app.Do(R{Method: "GET", Path: p}); res.Code != 401 {
			t.Errorf("anonymous %s: %d", p, res.Code)
		}
	}
}
