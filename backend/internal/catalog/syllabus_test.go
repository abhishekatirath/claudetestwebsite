package catalog_test

import (
	"testing"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/testapp"
)

func TestExamSubjectsAndSubjectMap(t *testing.T) {
	app := testapp.New(t, testapp.Options{})

	subs := items(t, app.Do(R{Method: "GET", Path: "/api/v1/exams/gate-ce/subjects"}))
	if len(subs) != 1 || subs[0]["slug"] != "geotechnical-engineering" || subs[0]["chapterCount"] != 12.0 || subs[0]["topicCount"] != 35.0 {
		t.Fatalf("subjects = %v", subs)
	}

	// Anonymous: the outline, without mastery or lock state.
	anon := app.Do(R{Method: "GET", Path: "/api/v1/subjects/geotechnical-engineering"})
	if anon.Code != 200 {
		t.Fatalf("subject: %d %s", anon.Code, anon.Raw)
	}
	chs := anon.Body["chapters"].([]any)
	first := chs[0].(map[string]any)
	if len(chs) != 12 || first["slug"] != "soil-properties" || first["unlocked"] != nil || first["part"] != "Soil mechanics" {
		t.Errorf("anonymous chapters = %v", first)
	}
	if n := len(first["topics"].([]any)); n != 3 {
		t.Errorf("first chapter topics = %d", n)
	}

	// Signed in: first chapter open, the rest locked until mastery (D-10).
	tok, _ := app.Register("map@example.com", "a-long-password", "Map")
	res := app.Do(R{Method: "GET", Path: "/api/v1/subjects/geotechnical-engineering", Token: tok})
	chs = res.Body["chapters"].([]any)
	if chs[0].(map[string]any)["unlocked"] != true || chs[1].(map[string]any)["unlocked"] != false {
		t.Fatalf("unlock state wrong: %v / %v", chs[0], chs[1])
	}
	if chs[0].(map[string]any)["topics"].([]any)[0].(map[string]any)["mastery"] != 0.0 {
		t.Error("new student mastery should be 0")
	}

	// Reaching the threshold in chapter 1 opens chapter 2.
	app.Exec(`INSERT INTO topic_mastery (user_id, topic_id, attempts, correct, mastery_score)
	          SELECT u.id, t.id, 10, 8, 0.8 FROM users u, topics t JOIN chapters c ON c.id = t.chapter_id
	          WHERE u.email = 'map@example.com' AND c.slug = 'soil-properties'`)
	res = app.Do(R{Method: "GET", Path: "/api/v1/subjects/geotechnical-engineering", Token: tok})
	chs = res.Body["chapters"].([]any)
	if chs[1].(map[string]any)["unlocked"] != true || chs[2].(map[string]any)["unlocked"] != false {
		t.Errorf("after mastery: ch2 %v ch3 %v", chs[1].(map[string]any)["unlocked"], chs[2].(map[string]any)["unlocked"])
	}

	if res := app.Do(R{Method: "GET", Path: "/api/v1/subjects/nope"}); res.Code != 404 || res.ErrorCode() != "subject_not_found" {
		t.Errorf("missing subject: %d %s", res.Code, res.Raw)
	}
}

func TestTopicDetail(t *testing.T) {
	app := testapp.New(t, testapp.Options{})
	id := app.TopicID("index-properties")

	res := app.Do(R{Method: "GET", Path: "/api/v1/topics/" + id})
	if res.Code != 200 || res.Body["name"] != "Index properties" {
		t.Fatalf("topic: %d %s", res.Code, res.Raw)
	}
	if res.Body["chapter"].(map[string]any)["slug"] != "soil-properties" || res.Body["subject"].(map[string]any)["slug"] != "geotechnical-engineering" {
		t.Errorf("breadcrumb = %v %v", res.Body["chapter"], res.Body["subject"])
	}
	if len(res.Body["lessons"].([]any)) != 0 || res.Body["publishedQuestions"] != 0.0 || res.Body["mastery"] != nil {
		t.Errorf("empty topic = %s", res.Raw)
	}

	// Only published lessons and questions count.
	app.Exec(`INSERT INTO lessons (topic_id, slug, title, body_md, review_status) VALUES
	          ($1, 'draft-one', 'Draft', 'x', 'draft'), ($1, 'live-one', 'Live', 'x', 'published')`, id)
	tok, _ := app.Register("topic@example.com", "a-long-password", "T")
	res = app.Do(R{Method: "GET", Path: "/api/v1/topics/" + id, Token: tok})
	ls := res.Body["lessons"].([]any)
	if len(ls) != 1 || ls[0].(map[string]any)["title"] != "Live" {
		t.Errorf("lessons = %v", ls)
	}
	if res.Body["unlocked"] != true || res.Body["mastery"] != 0.0 {
		t.Errorf("signed-in state = %v %v", res.Body["unlocked"], res.Body["mastery"])
	}

	locked := app.Do(R{Method: "GET", Path: "/api/v1/topics/" + app.TopicID("pile-load-test"), Token: tok})
	if locked.Body["unlocked"] != false {
		t.Errorf("deep foundations should be locked for a new student")
	}
	for _, p := range []string{"/api/v1/topics/not-a-uuid", "/api/v1/topics/00000000-0000-0000-0000-000000000000"} {
		if res := app.Do(R{Method: "GET", Path: p}); res.Code != 404 {
			t.Errorf("%s: %d", p, res.Code)
		}
	}
}
