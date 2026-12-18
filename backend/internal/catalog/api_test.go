package catalog_test

import (
	"context"
	"testing"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

type R = testapp.Request

func items(t *testing.T, res *testapp.Response) []map[string]any {
	t.Helper()
	raw, ok := res.Body["items"].([]any)
	if !ok {
		t.Fatalf("no items in %s", res.Raw)
	}
	out := make([]map[string]any, len(raw))
	for i, v := range raw {
		out[i] = v.(map[string]any)
	}
	return out
}

func TestPublicCatalogue(t *testing.T) {
	app := testapp.New(t, testapp.Options{})

	// Anyone can read the catalogue (needed before sign-up).
	levels := app.Do(R{Method: "GET", Path: "/api/v1/education-levels"})
	if levels.Code != 200 || len(items(t, levels)) != 4 {
		t.Fatalf("education levels: %d %s", levels.Code, levels.Raw)
	}

	exams := items(t, app.Do(R{Method: "GET", Path: "/api/v1/exams"}))
	if len(exams) != 1 || exams[0]["slug"] != "gate-ce" || exams[0]["isActive"] != true {
		t.Fatalf("active exams = %v", exams)
	}
	all := items(t, app.Do(R{Method: "GET", Path: "/api/v1/exams?include=coming-soon"}))
	if len(all) != 3 {
		t.Fatalf("with coming soon = %d exams, want 3", len(all))
	}

	detail := app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-ce"})
	if detail.Code != 200 || detail.Body["code"] != "GATE_CE" {
		t.Fatalf("detail: %d %s", detail.Code, detail.Raw)
	}
	if n := len(detail.Body["tracks"].([]any)); n != 2 {
		t.Errorf("tracks = %d, want 2", n)
	}
	if n := len(detail.Body["levels"].([]any)); n == 0 {
		t.Error("no education levels on exam")
	}
	syl := detail.Body["syllabus"].(map[string]any)
	// The seeded syllabus must be marked unverified until checked against the
	// official PDF (decision D-07).
	if syl["version"] != "2027" || syl["verified"] != false {
		t.Errorf("syllabus = %v", syl)
	}

	for _, p := range []string{"/levels", "/tracks"} {
		if res := app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-ce" + p}); res.Code != 200 || len(items(t, res)) == 0 {
			t.Errorf("%s: %d %s", p, res.Code, res.Raw)
		}
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-ce/syllabus"}); res.Code != 200 || res.Body["verified"] != false {
		t.Errorf("syllabus: %d %s", res.Code, res.Raw)
	}
}

func TestInactiveOrMissingExamIs404(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	var inactive string
	for _, e := range items(t, app.Do(R{Method: "GET", Path: "/api/v1/exams?include=coming-soon"})) {
		if e["isActive"] == false {
			inactive = e["slug"].(string)
			break
		}
	}
	if inactive == "" {
		t.Fatal("no inactive exam seeded")
	}
	for _, p := range []string{"/api/v1/exams/" + inactive, "/api/v1/exams/" + inactive + "/tracks", "/api/v1/exams/no-such-exam"} {
		if res := app.Do(R{Method: "GET", Path: p}); res.Code != 404 || res.ErrorCode() != "exam_not_found" {
			t.Errorf("%s: %d %s", p, res.Code, res.Raw)
		}
	}
}

func TestAdminExamAccess(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	student, _ := app.Register("student@example.com", "a-long-password", "Student")

	if res := app.Do(R{Method: "GET", Path: "/api/v1/admin/exams"}); res.Code != 401 {
		t.Errorf("anonymous admin list: %d", res.Code)
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/admin/exams", Token: student}); res.Code != 403 {
		t.Errorf("student admin list: %d", res.Code)
	}
	if res := app.Do(R{Method: "PATCH", Path: "/api/v1/admin/exams/00000000-0000-0000-0000-000000000000", Token: student, Body: map[string]any{"isActive": true}}); res.Code != 403 {
		t.Errorf("student admin update: %d", res.Code)
	}
}

func TestAdminCreateAndUpdateExam(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	admin, adminID := app.Admin("admin@example.com")

	list := app.Do(R{Method: "GET", Path: "/api/v1/admin/exams", Token: admin})
	if list.Code != 200 || len(items(t, list)) != 3 {
		t.Fatalf("admin list: %d %s", list.Code, list.Raw)
	}

	body := map[string]any{"code": "gate_me", "slug": "GATE-ME", "name": "GATE Mechanical Engineering", "shortName": "GATE ME"}
	created := app.Do(R{Method: "POST", Path: "/api/v1/admin/exams", Token: admin, Body: body})
	if created.Code != 201 || created.Body["code"] != "GATE_ME" || created.Body["slug"] != "gate-me" || created.Body["isActive"] != false {
		t.Fatalf("create: %d %s", created.Code, created.Raw)
	}
	id := created.Body["id"].(string)

	// New exams start hidden from students.
	if res := app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-me"}); res.Code != 404 {
		t.Errorf("inactive new exam visible: %d", res.Code)
	}

	if res := app.Do(R{Method: "POST", Path: "/api/v1/admin/exams", Token: admin, Body: body}); res.Code != 409 || res.ErrorCode() != "already_exists" {
		t.Errorf("duplicate: %d %s", res.Code, res.Raw)
	}
	bad := map[string]any{"code": "BAD CODE!", "slug": "ok-slug", "name": "Bad", "shortName": "Bad"}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/admin/exams", Token: admin, Body: bad}); res.Code != 422 {
		t.Errorf("bad code: %d %s", res.Code, res.Raw)
	}
	if res := app.Do(R{Method: "POST", Path: "/api/v1/admin/exams", Token: admin, Body: map[string]any{"code": "X1"}}); res.Code != 422 {
		t.Errorf("missing fields: %d %s", res.Code, res.Raw)
	}

	upd := app.Do(R{Method: "PATCH", Path: "/api/v1/admin/exams/" + id, Token: admin, Body: map[string]any{"isActive": true, "name": "GATE ME"}})
	if upd.Code != 200 || upd.Body["isActive"] != true || upd.Body["name"] != "GATE ME" || upd.Body["shortName"] != "GATE ME" {
		t.Fatalf("update: %d %s", upd.Code, upd.Raw)
	}
	if res := app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-me"}); res.Code != 200 {
		t.Errorf("activated exam not public: %d", res.Code)
	}
	if res := app.Do(R{Method: "PATCH", Path: "/api/v1/admin/exams/00000000-0000-0000-0000-000000000000", Token: admin, Body: map[string]any{"isActive": true}}); res.Code != 404 {
		t.Errorf("update missing: %d", res.Code)
	}
	if res := app.Do(R{Method: "PATCH", Path: "/api/v1/admin/exams/not-a-uuid", Token: admin, Body: map[string]any{}}); res.Code != 404 {
		t.Errorf("update bad id: %d", res.Code)
	}

	// Every admin change is audited with who made it.
	var n int
	if err := app.Pool.QueryRow(context.Background(),
		"SELECT count(*) FROM audit_log WHERE actor_id = $1 AND entity = 'exam' AND action IN ('exam.create', 'exam.update')", adminID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("audit rows = %d, want 2", n)
	}
}
