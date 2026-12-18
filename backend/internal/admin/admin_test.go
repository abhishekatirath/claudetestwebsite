package admin_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/admin"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

// The question texts below are placeholders for testing the plumbing only;
// they are not technical content.

type user struct {
	a     *testapp.App
	token string
}

func (u user) do(method, path string, body any) *testapp.Response {
	return u.a.Do(testapp.Request{Method: method, Path: "/api/v1" + path, Token: u.token, Body: body})
}

func (u user) must(t *testing.T, code int, method, path string, body any) *testapp.Response {
	t.Helper()
	res := u.do(method, path, body)
	if res.Code != code {
		t.Fatalf("%s %s: status %d, want %d; body %s", method, path, res.Code, code, res.Raw)
	}
	return res
}

func staff(t *testing.T, a *testapp.App, email, role string) user {
	tok, _ := a.UserWithRole(email, role)
	return user{a, tok}
}

func student(t *testing.T, a *testapp.App, email string) user {
	tok, _ := a.Register(email, "student-password-1", "Student "+strings.Split(email, "@")[0])
	return user{a, tok}
}

func question(topic string, explanation string) map[string]any {
	return map[string]any{
		"type": "mcq_single", "stemMd": "Placeholder question for the review queue tests.",
		"options": []map[string]any{
			{"bodyMd": "Option one", "isCorrect": false},
			{"bodyMd": "Option two", "isCorrect": true},
		},
		"explanationMd": explanation, "topicIds": []string{topic},
		"difficulty": 2, "learningLevel": "gate",
	}
}

func TestAccessMatrix(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	s := student(t, a, "s@example.com")
	author := staff(t, a, "author@example.com", "author")
	reviewer := staff(t, a, "reviewer@example.com", "reviewer")
	adm := staff(t, a, "admin@example.com", "admin")
	anon := user{a, ""}

	adminPaths := []string{"/admin/game-rules", "/admin/users", "/admin/settings", "/admin/invites", "/admin/analytics",
		"/admin/reports", "/admin/coverage?subject=geotechnical-engineering", "/admin/question-quality"}
	for _, p := range adminPaths {
		anon.must(t, 401, "GET", p, nil)
		s.must(t, 403, "GET", p, nil)
		author.must(t, 403, "GET", p, nil)
		reviewer.must(t, 403, "GET", p, nil)
		adm.must(t, 200, "GET", p, nil)
	}
	s.must(t, 403, "GET", "/review/queue", nil)
	author.must(t, 403, "GET", "/review/queue", nil)
	reviewer.must(t, 200, "GET", "/review/queue", nil)
	adm.must(t, 200, "GET", "/review/queue", nil)
	// Reviewers read authoring lists but cannot write.
	reviewer.must(t, 403, "POST", "/author/interview", map[string]any{})
}

func TestReviewQueueFlow(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	topic := a.TopicID("three-phase-system")
	author := staff(t, a, "author@example.com", "author")
	reviewer := staff(t, a, "reviewer@example.com", "reviewer")
	s := student(t, a, "s@example.com")

	// A formula with an unbalanced $ fails the automatic check.
	badQ := question(topic, "Placeholder explanation.")
	badQ["stemMd"] = "Placeholder question where $x is broken."
	bad := author.must(t, 201, "POST", "/author/questions", badQ).Body["id"].(string)
	author.must(t, 200, "POST", "/author/questions/"+bad+"/submit", nil)
	chk := reviewer.must(t, 200, "GET", "/review/question/"+bad+"/check", nil)
	if chk.Body["errors"].(float64) < 1 {
		t.Fatalf("missing explanation not flagged: %s", chk.Raw)
	}
	reviewer.must(t, 422, "POST", "/review/question/"+bad+"/decision", map[string]any{"decision": "approved"})
	reviewer.must(t, 422, "POST", "/review/question/"+bad+"/decision", map[string]any{"decision": "changes_requested"})
	reviewer.must(t, 200, "POST", "/review/question/"+bad+"/decision", map[string]any{"decision": "changes_requested", "comments": "Fix the formula."})

	id := author.must(t, 201, "POST", "/author/questions", question(topic, "Placeholder explanation.")).Body["id"].(string)
	// Not yet submitted: cannot be decided or published.
	reviewer.must(t, 409, "POST", "/review/question/"+id+"/decision", map[string]any{"decision": "approved"})
	author.must(t, 200, "POST", "/author/questions/"+id+"/submit", nil)
	q := reviewer.must(t, 200, "GET", "/review/queue", nil)
	if len(q.Body["items"].([]any)) != 1 {
		t.Fatalf("queue: %s", q.Raw)
	}
	reviewer.must(t, 409, "POST", "/review/question/"+id+"/publish", nil)
	s.must(t, 404, "GET", "/questions/"+id, nil)

	// An author who is also a reviewer still cannot approve their own work.
	a.Exec(`INSERT INTO user_roles (user_id, role_id) SELECT u.id, r.id FROM users u, roles r WHERE u.email = 'author@example.com' AND r.code = 'reviewer'`)
	both := user{a, login(t, a, "author@example.com")}
	both.must(t, 403, "POST", "/review/question/"+id+"/decision", map[string]any{"decision": "approved"})

	reviewer.must(t, 200, "POST", "/review/question/"+id+"/decision", map[string]any{"decision": "approved", "comments": "Fine."})
	reviewer.must(t, 200, "POST", "/review/question/"+id+"/publish", nil)
	stu := s.must(t, 200, "GET", "/questions/"+id, nil)
	if strings.Contains(string(stu.Raw), "isCorrect") || strings.Contains(string(stu.Raw), "Placeholder explanation") {
		t.Fatalf("student view leaks the key: %s", stu.Raw)
	}
	var snaps int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM question_versions WHERE question_id = $1", id).Scan(&snaps)
	if snaps != 1 {
		t.Fatalf("snapshots = %d", snaps)
	}
	hist := reviewer.must(t, 200, "GET", "/review/question/"+id+"/history", nil)
	if len(hist.Body["items"].([]any)) != 1 {
		t.Fatalf("history: %s", hist.Raw)
	}
	reviewer.must(t, 422, "POST", "/review/question/"+id+"/unpublish", map[string]any{"reason": ""})
	reviewer.must(t, 200, "POST", "/review/question/"+id+"/unpublish", map[string]any{"reason": "Student report"})
	s.must(t, 404, "GET", "/questions/"+id, nil)
	reviewer.must(t, 404, "GET", "/review/bogus/"+id+"/check", nil)
}

func login(t *testing.T, a *testapp.App, email string) string {
	t.Helper()
	res := a.Do(testapp.Request{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": email, "password": "staff-password-123"}})
	if res.Code != 200 {
		t.Fatalf("login %s: %d %s", email, res.Code, res.Raw)
	}
	return res.Body["accessToken"].(string)
}

func TestGameRulesAndUsers(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	adm := staff(t, a, "admin@example.com", "admin")
	rules := adm.must(t, 200, "GET", "/admin/game-rules", nil)
	settings := rules.Body["mastery"].(map[string]any)["settings"].(map[string]any)
	if errs := admin.CheckMastery(settings); len(errs) > 0 {
		t.Fatalf("seeded mastery config fails its own check: %v", errs)
	}
	adm.must(t, 200, "PUT", "/admin/game-rules/xp/card_review", map[string]any{"baseXp": 3, "dailyCap": 30, "active": true})
	adm.must(t, 422, "PUT", "/admin/game-rules/xp/card_review", map[string]any{"baseXp": -1, "active": true})
	adm.must(t, 404, "PUT", "/admin/game-rules/xp/nope", map[string]any{"baseXp": 1, "active": true})

	settings["weights"] = map[string]any{"recent_accuracy": 0.5, "overall_accuracy": 0.5, "speed": 0.5}
	adm.must(t, 422, "PUT", "/admin/game-rules/mastery", map[string]any{"settings": settings})
	settings["weights"] = map[string]any{"recent_accuracy": 0.5, "overall_accuracy": 0.3, "speed": 0.2}
	res := adm.must(t, 200, "PUT", "/admin/game-rules/mastery", map[string]any{"settings": settings})
	if res.Body["version"].(float64) != 2 {
		t.Fatalf("new mastery version: %s", res.Raw)
	}

	s := student(t, a, "learner@example.com")
	list := adm.must(t, 200, "GET", "/admin/users?q=learner", nil)
	items := list.Body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("user search: %s", list.Raw)
	}
	sid := items[0].(map[string]any)["id"].(string)
	adm.must(t, 422, "PUT", "/admin/users/"+sid+"/roles", map[string]any{"roles": []string{"superuser"}})
	r := adm.must(t, 200, "PUT", "/admin/users/"+sid+"/roles", map[string]any{"roles": []string{"author"}})
	if len(r.Body["roles"].([]any)) != 2 {
		t.Fatalf("roles: %s", r.Raw)
	}
	adm.must(t, 200, "PATCH", "/admin/users/"+sid, map[string]any{"status": "suspended"})
	login := a.Do(testapp.Request{Method: "POST", Path: "/api/v1/auth/login", Body: map[string]string{"email": "learner@example.com", "password": "student-password-1"}})
	if login.Code == http.StatusOK {
		t.Fatalf("suspended user could log in")
	}
	_ = s
	var adminID string
	_ = a.Pool.QueryRow(context.Background(), "SELECT id::text FROM users WHERE email = 'admin@example.com'").Scan(&adminID)
	adm.must(t, 409, "PUT", "/admin/users/"+adminID+"/roles", map[string]any{"roles": []string{}})
	adm.must(t, 409, "PATCH", "/admin/users/"+adminID, map[string]any{"status": "suspended"})
}

func TestSyllabusAndTemplates(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	adm := staff(t, a, "admin@example.com", "admin")
	var subject, exam string
	_ = a.Pool.QueryRow(context.Background(), "SELECT id::text FROM subjects WHERE slug = 'geotechnical-engineering'").Scan(&subject)
	_ = a.Pool.QueryRow(context.Background(), "SELECT id::text FROM exams WHERE code = 'GATE_CE'").Scan(&exam)

	ch := adm.must(t, 201, "POST", "/admin/subjects/"+subject+"/chapters", map[string]any{"slug": "extra-chapter", "name": "Extra chapter", "sortOrder": 99})
	cid := ch.Body["id"].(string)
	adm.must(t, 409, "POST", "/admin/subjects/"+subject+"/chapters", map[string]any{"slug": "extra-chapter", "name": "Again"})
	adm.must(t, 422, "POST", "/admin/subjects/"+subject+"/chapters", map[string]any{"slug": "Bad Slug", "name": "x"})
	adm.must(t, 200, "PATCH", "/admin/chapters/"+cid, map[string]any{"name": "Renamed", "sortOrder": 98, "unlockMasteryThreshold": 0.7})
	tp := adm.must(t, 201, "POST", "/admin/chapters/"+cid+"/topics", map[string]any{"slug": "extra-topic", "name": "Extra topic"})
	adm.must(t, 200, "PATCH", "/admin/topics/"+tp.Body["id"].(string), map[string]any{"name": "Renamed topic", "learningObjectives": []string{"Objective"}})

	clone := adm.must(t, 201, "POST", "/admin/subjects", map[string]any{"slug": "template-copy", "name": "Template copy", "cloneFrom": subject})
	if clone.Body["chaptersCopied"].(float64) < 2 {
		t.Fatalf("clone: %s", clone.Raw)
	}
	var topics int
	_ = a.Pool.QueryRow(context.Background(), `SELECT count(*) FROM topics t JOIN chapters c ON c.id = t.chapter_id JOIN subjects s ON s.id = c.subject_id
		WHERE s.slug = 'template-copy'`).Scan(&topics)
	if topics < 10 {
		t.Fatalf("cloned topics = %d", topics)
	}

	sy := adm.must(t, 201, "POST", "/admin/syllabi", map[string]any{"examId": exam, "versionLabel": "Test 2099"})
	sid := sy.Body["id"].(string)
	adm.must(t, 409, "POST", "/admin/syllabi/"+sid+"/make-current", nil)
	adm.must(t, 422, "POST", "/admin/syllabi/"+sid+"/verify", map[string]any{"sourceUrl": "http://insecure"})
	adm.must(t, 200, "POST", "/admin/syllabi/"+sid+"/verify", map[string]any{"sourceUrl": "https://example.org/syllabus.pdf"})
	adm.must(t, 200, "POST", "/admin/syllabi/"+sid+"/make-current", nil)
	list := adm.must(t, 200, "GET", "/admin/syllabi?examId="+exam, nil)
	current := 0
	for _, x := range list.Body["items"].([]any) {
		if x.(map[string]any)["isCurrent"] == true {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("want exactly one current syllabus: %s", list.Raw)
	}
}

func TestCSVImport(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	adm := staff(t, a, "admin@example.com", "admin")
	csv := "topic,type,difficulty,stem_md,option_a,option_b,correct,numeric_min,numeric_max,explanation_md\n" +
		"three-phase-system,mcq_single,2,Placeholder imported question one,Yes,No,A,,,Placeholder\n" +
		"three-phase-system,numeric,3,Placeholder imported question two,,,,1.5,1.7,Placeholder\n" +
		"no-such-topic,mcq_single,9,Short,Yes,No,,,,\n"
	send := func(dry string) *testapp.Response {
		return a.Do(testapp.Request{Method: "POST", Path: "/api/v1/admin/import/questions?dryRun=" + dry, Token: adm.token, Raw: csv})
	}
	res := send("true")
	if res.Code != 200 || res.Body["valid"].(float64) != 2 || len(res.Body["errors"].([]any)) < 3 {
		t.Fatalf("dry run: %d %s", res.Code, res.Raw)
	}
	// With errors, nothing is saved even when not a dry run.
	res = send("false")
	if res.Body["saved"] != false {
		t.Fatalf("saved despite errors: %s", res.Raw)
	}
	csv = strings.Join(strings.Split(csv, "\n")[:3], "\n") + "\n"
	res = send("false")
	if res.Body["saved"] != true || res.Body["created"].(float64) != 2 {
		t.Fatalf("import: %s", res.Raw)
	}
	var drafts int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM questions WHERE review_status = 'draft' AND NOT is_official_pyq").Scan(&drafts)
	if drafts != 2 {
		t.Fatalf("imported drafts = %d", drafts)
	}
}

func TestInviteOnlyRegistration(t *testing.T) {
	a := testapp.New(t, testapp.Options{InviteOnly: true})
	reg := func(email, code string) *testapp.Response {
		return a.Do(testapp.Request{Method: "POST", Path: "/api/v1/auth/register",
			Body: map[string]string{"email": email, "password": "student-password-1", "displayName": "P", "inviteCode": code}})
	}
	if r := reg("nocode@example.com", ""); r.Code != 422 {
		t.Fatalf("no code: %d %s", r.Code, r.Raw)
	}
	a.Exec("INSERT INTO invite_codes (code, max_uses) VALUES ('PILOT-ONE', 1)")
	if r := reg("first@example.com", "pilot-one"); r.Code != 201 {
		t.Fatalf("valid code: %d %s", r.Code, r.Raw)
	}
	if r := reg("second@example.com", "PILOT-ONE"); r.Code != 422 {
		t.Fatalf("used-up code: %d %s", r.Code, r.Raw)
	}
	var n int
	_ = a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM users WHERE email = 'second@example.com'").Scan(&n)
	if n != 0 {
		t.Fatal("user created with a used-up code")
	}
}

func TestInvitesSettingsReportsAndPYQ(t *testing.T) {
	a := testapp.New(t, testapp.Options{})
	adm := staff(t, a, "admin@example.com", "admin")
	inv := adm.must(t, 201, "POST", "/admin/invites", map[string]any{"note": "Pilot batch 1", "maxUses": 30})
	code := inv.Body["code"].(string)
	if !strings.HasPrefix(code, "EQ-") {
		t.Fatalf("code: %s", code)
	}
	adm.must(t, 422, "POST", "/admin/invites", map[string]any{"code": "bad code!"})
	adm.must(t, 200, "PATCH", "/admin/invites/"+code, map[string]any{"disabled": true})
	adm.must(t, 404, "PUT", "/admin/settings/unknown", map[string]any{"value": true})
	adm.must(t, 200, "PUT", "/admin/settings/tutor_enabled", map[string]any{"value": true})

	// Reports on a published question.
	var qid string
	a.Exec(`INSERT INTO questions (type_code, stem_md, difficulty, source_id, review_status, published_at)
		SELECT 'mcq_single', 'Placeholder published question', 2, id, 'published', now() FROM sources LIMIT 1`)
	_ = a.Pool.QueryRow(context.Background(), "SELECT id::text FROM questions LIMIT 1").Scan(&qid)
	s := student(t, a, "s@example.com")
	s.must(t, 422, "POST", "/questions/"+qid+"/reports", map[string]any{"reason": "boring"})
	s.must(t, 201, "POST", "/questions/"+qid+"/reports", map[string]any{"reason": "typo", "details": "Spelling"})
	s.must(t, 409, "POST", "/questions/"+qid+"/reports", map[string]any{"reason": "typo"})
	reps := adm.must(t, 200, "GET", "/admin/reports?status=open", nil)
	items := reps.Body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("reports: %s", reps.Raw)
	}
	adm.must(t, 200, "PATCH", "/admin/reports/"+items[0].(map[string]any)["id"].(string), map[string]any{"status": "fixed"})
	qq := adm.must(t, 200, "GET", "/admin/question-quality", nil)
	if len(qq.Body["items"].([]any)) != 1 {
		t.Fatalf("quality: %s", qq.Raw)
	}

	adm.must(t, 422, "PUT", "/admin/questions/"+qid+"/pyq", map[string]any{"isOfficialPyq": true, "copyrightStatus": "pending", "examYear": 2024})
	adm.must(t, 200, "PUT", "/admin/questions/"+qid+"/pyq", map[string]any{"isOfficialPyq": true, "copyrightStatus": "cleared", "examYear": 2024})

	an := adm.must(t, 200, "GET", "/admin/analytics?days=7", nil)
	if an.Body["funnel"].(map[string]any)["registered"].(float64) < 1 {
		t.Fatalf("analytics: %s", an.Raw)
	}
	cov := adm.must(t, 200, "GET", "/admin/coverage?subject=geotechnical-engineering", nil)
	if len(cov.Body["topics"].([]any)) < 10 {
		t.Fatalf("coverage: %s", cov.Raw)
	}
}

func TestChecks(t *testing.T) {
	q := content.StaffQuestion{Type: "mcq_single", StemMd: "Find $x when $y = 2", ExplanationMd: "ok",
		Options: []content.StaffOption{{BodyMd: "A", IsCorrect: true}, {BodyMd: "a", IsCorrect: true}}}
	got := map[string]int{}
	for _, f := range admin.CheckQuestion(q) {
		got[f.Field]++
	}
	if got["stemMd"] < 1 || got["options"] < 1 || got["options[1]"] < 1 {
		t.Fatalf("findings: %v", got)
	}
	if !admin.CheckMath(`Cost is \$5 and $x$`) || admin.CheckMath("$x") {
		t.Fatal("CheckMath")
	}
	if len(admin.CheckText("bodyMd", "TODO write this")) == 0 {
		t.Fatal("placeholder not flagged")
	}
}
