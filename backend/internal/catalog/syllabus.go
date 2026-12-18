package catalog

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Day 11 (subjects and topics), Day 19 (subject map) and Day 20 (topic
// details). Anyone can browse the syllabus; a signed-in student also gets
// their mastery and which chapters are unlocked.

// SubjectSummary is a subject in an exam's syllabus.
type SubjectSummary struct {
	ID           uuid.UUID `json:"id"`
	Slug         string    `json:"slug"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	WeightHint   *string   `json:"weightHint"`
	ChapterCount int32     `json:"chapterCount"`
	TopicCount   int32     `json:"topicCount"`
}

// TopicNode is a topic on the subject map.
type TopicNode struct {
	ID       uuid.UUID `json:"id"`
	Slug     string    `json:"slug"`
	Name     string    `json:"name"`
	Mastery  *float64  `json:"mastery"`  // 0..1, only for signed-in users
	Attempts *int32    `json:"attempts"` // only for signed-in users
}

// ChapterNode is a chapter with its topics.
type ChapterNode struct {
	ID              uuid.UUID   `json:"id"`
	Slug            string      `json:"slug"`
	Name            string      `json:"name"`
	Part            string      `json:"part"`
	UnlockThreshold float64     `json:"unlockThreshold"`
	Unlocked        *bool       `json:"unlocked"` // only for signed-in users
	Mastery         *float64    `json:"mastery"`  // average of its topics
	Topics          []TopicNode `json:"topics"`
}

// SubjectMap is a subject with all chapters and topics.
type SubjectMap struct {
	ID          uuid.UUID     `json:"id"`
	Slug        string        `json:"slug"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Chapters    []ChapterNode `json:"chapters"`
}

// LessonSummary lists a published lesson.
type LessonSummary struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	LearningLevel string    `json:"learningLevel"`
	Difficulty    int16     `json:"difficulty"`
	EstMinutes    int32     `json:"estMinutes"`
}

// TopicDetail is everything the topic page needs.
type TopicDetail struct {
	ID                 uuid.UUID       `json:"id"`
	Slug               string          `json:"slug"`
	Name               string          `json:"name"`
	LearningObjectives []string        `json:"learningObjectives"`
	ExpectedTimeSec    int32           `json:"expectedTimeSec"`
	Chapter            ref             `json:"chapter"`
	Subject            ref             `json:"subject"`
	Lessons            []LessonSummary `json:"lessons"`
	PublishedQuestions int32           `json:"publishedQuestions"`
	Mastery            *float64        `json:"mastery"`
	Attempts           *int32          `json:"attempts"`
	Unlocked           *bool           `json:"unlocked"`
}

type ref struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

func (h *Handler) listExamSubjects(w http.ResponseWriter, r *http.Request) {
	e, ok := h.examBySlug(w, r)
	if !ok {
		return
	}
	rows, err := store.New(h.pool).ListExamSubjects(r.Context(), e.ID)
	if err != nil {
		h.fail(w, "list exam subjects", err)
		return
	}
	out := make([]SubjectSummary, 0, len(rows))
	for _, s := range rows {
		out = append(out, SubjectSummary{ID: s.ID, Slug: s.Slug, Name: s.Name, Description: s.Description,
			WeightHint: textPtr(s.WeightHint), ChapterCount: s.ChapterCount, TopicCount: s.TopicCount})
	}
	httpx.JSON(w, http.StatusOK, list[SubjectSummary]{Items: out})
}

func (h *Handler) getSubject(w http.ResponseWriter, r *http.Request) {
	m, err := h.subjectMap(r, chi.URLParam(r, "slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "subject_not_found", "Subject not found.")
		return
	}
	if err != nil {
		h.fail(w, "get subject", err)
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}

// subjectMap builds the chapter/topic tree, adding mastery and unlock state
// for a signed-in user.
func (h *Handler) subjectMap(r *http.Request, slug string) (*SubjectMap, error) {
	ctx := r.Context()
	q := store.New(h.pool)
	s, err := q.GetSubjectBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	chapters, err := q.ListChaptersBySubject(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	topics, err := q.ListTopicsBySubject(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	p, signedIn := auth.FromContext(ctx)
	mastery := map[uuid.UUID]store.ListTopicMasteryForSubjectRow{}
	if signedIn {
		rows, err := q.ListTopicMasteryForSubject(ctx, store.ListTopicMasteryForSubjectParams{UserID: p.UserID, SubjectID: s.ID})
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			mastery[m.TopicID] = m
		}
	}

	byChapter := map[uuid.UUID][]TopicNode{}
	for _, t := range topics {
		n := TopicNode{ID: t.ID, Slug: t.Slug, Name: t.Name}
		if signedIn {
			m := mastery[t.ID]
			v, a := num(m.MasteryScore), m.Attempts
			n.Mastery, n.Attempts = &v, &a
		}
		byChapter[t.ChapterID] = append(byChapter[t.ChapterID], n)
	}

	out := &SubjectMap{ID: s.ID, Slug: s.Slug, Name: s.Name, Description: s.Description, Chapters: make([]ChapterNode, 0, len(chapters))}
	prevMastery := 0.0
	for i, c := range chapters {
		ts := byChapter[c.ID]
		if ts == nil {
			ts = []TopicNode{}
		}
		node := ChapterNode{ID: c.ID, Slug: c.Slug, Name: c.Name, Part: c.Description,
			UnlockThreshold: num(c.UnlockMasteryThreshold), Topics: ts}
		if signedIn {
			avg := averageMastery(ts)
			// The first chapter is always open; each later chapter opens when
			// the previous one reaches this chapter's mastery threshold (D-10).
			unlocked := i == 0 || prevMastery >= node.UnlockThreshold
			node.Mastery, node.Unlocked = &avg, &unlocked
			prevMastery = avg
		}
		out.Chapters = append(out.Chapters, node)
	}
	return out, nil
}

func averageMastery(ts []TopicNode) float64 {
	if len(ts) == 0 {
		return 0
	}
	sum := 0.0
	for _, t := range ts {
		if t.Mastery != nil {
			sum += *t.Mastery
		}
	}
	return sum / float64(len(ts))
}

func (h *Handler) getTopic(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "topic_not_found", "Topic not found.")
		return
	}
	ctx := r.Context()
	q := store.New(h.pool)
	t, err := q.GetTopicDetail(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "topic_not_found", "Topic not found.")
		return
	}
	if err != nil {
		h.fail(w, "get topic", err)
		return
	}
	lessons, err := q.ListPublishedLessonsByTopic(ctx, id)
	if err != nil {
		h.fail(w, "list lessons", err)
		return
	}
	out := TopicDetail{ID: t.ID, Slug: t.Slug, Name: t.Name, LearningObjectives: t.LearningObjectives,
		ExpectedTimeSec: t.ExpectedTimeSec, PublishedQuestions: t.PublishedQuestions,
		Chapter: ref{ID: t.ChapterID, Slug: t.ChapterSlug, Name: t.ChapterName},
		Subject: ref{ID: t.SubjectID, Slug: t.SubjectSlug, Name: t.SubjectName},
		Lessons: make([]LessonSummary, 0, len(lessons))}
	if out.LearningObjectives == nil {
		out.LearningObjectives = []string{}
	}
	for _, l := range lessons {
		out.Lessons = append(out.Lessons, LessonSummary{ID: l.ID, Slug: l.Slug, Title: l.Title,
			LearningLevel: l.LearningLevel, Difficulty: l.Difficulty, EstMinutes: l.EstMinutes})
	}
	if _, signedIn := auth.FromContext(ctx); signedIn {
		m, err := h.subjectMap(r, t.SubjectSlug)
		if err != nil {
			h.fail(w, "topic mastery", err)
			return
		}
		for _, c := range m.Chapters {
			if c.ID != t.ChapterID {
				continue
			}
			out.Unlocked = c.Unlocked
			for _, tn := range c.Topics {
				if tn.ID == t.ID {
					out.Mastery, out.Attempts = tn.Mastery, tn.Attempts
				}
			}
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func num(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}
