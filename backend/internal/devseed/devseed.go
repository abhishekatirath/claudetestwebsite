// Package devseed adds clearly labelled demo content so the practice, test
// and game screens can be tried before real content exists.
//
// The demo content is deliberately NOT engineering content: it is simple
// arithmetic and game questions marked "[DEMO]". Real Geotechnical questions
// and lessons must be written by authors and reviewed by the subject expert
// (decision D-08) before they are published. Never run this in production.
package devseed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// SourceName marks every demo row so it can be found and removed.
const SourceName = "Development demo (not real content)"

// Subject is the subject that gets demo content (its first chapter only).
const Subject = "geotechnical-engineering"

type option struct {
	body    string
	correct bool
}

type question struct {
	typ        string
	stem       string
	difficulty int
	options    []option
	min, max   float64
	units      string
	explain    string
}

// questions are placeholders, not exam content. Each topic gets all of them.
var questions = []question{
	{typ: "mcq_single", stem: "What is 6 + 7?", difficulty: 1,
		options: []option{{"12", false}, {"13", true}, {"14", false}, {"15", false}},
		explain: "6 + 7 = 13. This is a demo question used to try the practice screen."},
	{typ: "mcq_single", stem: "Which of these is an even number?", difficulty: 2,
		options: []option{{"7", false}, {"9", false}, {"10", true}, {"11", false}},
		explain: "10 can be divided by 2 with nothing left over."},
	{typ: "mcq_single", stem: "What is 12 × 12?", difficulty: 3,
		options: []option{{"124", false}, {"144", true}, {"142", false}, {"154", false}},
		explain: "12 × 12 = 144."},
	{typ: "mcq_multi", stem: "Select every number greater than 5.", difficulty: 2,
		options: []option{{"3", false}, {"6", true}, {"8", true}, {"5", false}},
		explain: "6 and 8 are greater than 5; 5 is equal, not greater."},
	{typ: "mcq_multi", stem: "Select every multiple of 3.", difficulty: 3,
		options: []option{{"9", true}, {"10", false}, {"12", true}, {"14", false}},
		explain: "9 = 3 × 3 and 12 = 3 × 4."},
	{typ: "numeric", stem: "Type the value of 2.5 × 4.", difficulty: 2, min: 10, max: 10,
		explain: "2.5 × 4 = 10."},
	{typ: "numeric", stem: "Oscar walks 3 m, then 4.5 m more. How far did Oscar walk in total?", difficulty: 3,
		min: 7.49, max: 7.51, units: "m", explain: "3 + 4.5 = 7.5 m. Answers from 7.49 to 7.51 are accepted."},
	{typ: "numeric", stem: "Type the value of 100 ÷ 8.", difficulty: 4, min: 12.49, max: 12.51,
		explain: "100 ÷ 8 = 12.5."},
}

const lessonBody = `> **[DEMO] Placeholder lesson — not real content.**
> Real lessons for this topic will be written and reviewed by the subject expert.

## How lessons work

1. Read the lesson. The **Mark complete** button unlocks after a short reading time.
2. Completing a lesson earns XP and counts towards today's missions.
3. Then try the practice questions for this topic.

Formulas will appear like this: $a^2 + b^2 = c^2$

| Step | What you do |
| --- | --- |
| Learn | Read the lesson |
| Practise | Answer questions |
| Test | Take the timed topic test |
`

// Seed adds demo lessons and questions to every topic in the first chapter.
// It is safe to run twice: existing demo content is replaced.
func Seed(ctx context.Context, tx pgx.Tx) (lessons, qs int, err error) {
	if err := Remove(ctx, tx); err != nil {
		return 0, 0, err
	}
	var source string
	if err := tx.QueryRow(ctx, `INSERT INTO sources (kind, name, citation) VALUES ('team', $1, 'Placeholder for development only') RETURNING id`, SourceName).Scan(&source); err != nil {
		return 0, 0, err
	}
	rows, err := tx.Query(ctx, `
		SELECT t.id, t.slug, t.name FROM topics t
		JOIN chapters c ON c.id = t.chapter_id JOIN subjects s ON s.id = c.subject_id
		WHERE s.slug = $1 AND c.sort_order = (SELECT min(c2.sort_order) FROM chapters c2 WHERE c2.subject_id = s.id)
		ORDER BY t.sort_order`, Subject)
	if err != nil {
		return 0, 0, err
	}
	type topic struct{ id, slug, name string }
	var topics []topic
	for rows.Next() {
		var t topic
		if err := rows.Scan(&t.id, &t.slug, &t.name); err != nil {
			return 0, 0, err
		}
		topics = append(topics, t)
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	if len(topics) == 0 {
		return 0, 0, fmt.Errorf("no topics found for %s; run the migrations first", Subject)
	}
	for _, t := range topics {
		if _, err := tx.Exec(ctx, `
			INSERT INTO lessons (topic_id, slug, title, body_md, learning_objective, est_minutes, min_read_seconds, source_id, review_status, published_at)
			VALUES ($1, $2, $3, $4, 'Try the lesson screen', 1, 5, $5, 'published', now())`,
			t.id, "demo-"+t.slug, "[DEMO] "+t.name+" — placeholder lesson", lessonBody, source); err != nil {
			return 0, 0, err
		}
		lessons++
		for _, q := range questions {
			var id string
			var units any
			if q.units != "" {
				units = q.units
			}
			if err := tx.QueryRow(ctx, `
				INSERT INTO questions (type_code, stem_md, marks_hint, difficulty, learning_objective, units, source_id, review_status, published_at)
				VALUES ($1, $2, $3, $4, 'Demo only', $5, $6, 'published', now()) RETURNING id`,
				q.typ, "**[DEMO — not real content]** "+q.stem, marks(q.difficulty), q.difficulty, units, source).Scan(&id); err != nil {
				return 0, 0, err
			}
			for i, o := range q.options {
				if _, err := tx.Exec(ctx, `INSERT INTO question_options (question_id, label, body_md, is_correct, sort_order) VALUES ($1, $2, $3, $4, $5)`,
					id, string(rune('A'+i)), o.body, o.correct, i+1); err != nil {
					return 0, 0, err
				}
			}
			if q.typ == "numeric" {
				if _, err := tx.Exec(ctx, `INSERT INTO question_numeric_answers (question_id, min_value, max_value, units, decimal_places) VALUES ($1, $2, $3, $4, 2)`,
					id, q.min, q.max, units); err != nil {
					return 0, 0, err
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO question_explanations (question_id, body_md) VALUES ($1, $2)`, id, q.explain); err != nil {
				return 0, 0, err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO question_topics (question_id, topic_id, is_primary) VALUES ($1, $2, true)`, id, t.id); err != nil {
				return 0, 0, err
			}
			qs++
		}
	}
	return lessons, qs, nil
}

func marks(difficulty int) float64 {
	if difficulty >= 3 {
		return 2
	}
	return 1
}

// Remove deletes all demo content and everything that refers to it.
func Remove(ctx context.Context, tx pgx.Tx) error {
	stmts := []string{
		`DELETE FROM mistake_records WHERE question_id IN (SELECT q.id FROM questions q JOIN sources s ON s.id = q.source_id WHERE s.name = $1)`,
		`DELETE FROM responses WHERE question_id IN (SELECT q.id FROM questions q JOIN sources s ON s.id = q.source_id WHERE s.name = $1)`,
		`DELETE FROM test_questions WHERE question_id IN (SELECT q.id FROM questions q JOIN sources s ON s.id = q.source_id WHERE s.name = $1)`,
		`DELETE FROM questions WHERE source_id IN (SELECT id FROM sources WHERE name = $1)`,
		`DELETE FROM lesson_progress WHERE lesson_id IN (SELECT l.id FROM lessons l JOIN sources s ON s.id = l.source_id WHERE s.name = $1)`,
		`DELETE FROM lessons WHERE source_id IN (SELECT id FROM sources WHERE name = $1)`,
		`DELETE FROM sources WHERE name = $1`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(ctx, s, SourceName); err != nil {
			return err
		}
	}
	return nil
}
