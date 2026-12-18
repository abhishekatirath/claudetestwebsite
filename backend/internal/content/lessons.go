package content

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// LessonInput creates or replaces a draft lesson. The body is Markdown.
type LessonInput struct {
	TopicID           uuid.UUID `json:"topicId" validate:"required"`
	Slug              string    `json:"slug" validate:"required,min=2,max=80"`
	Title             string    `json:"title" validate:"required,min=3,max=160"`
	BodyMd            string    `json:"bodyMd" validate:"max=100000"`
	LearningLevel     string    `json:"learningLevel" validate:"required,oneof=diploma btech mtech gate"`
	Difficulty        int16     `json:"difficulty" validate:"required,min=1,max=5"`
	LearningObjective string    `json:"learningObjective" validate:"max=500"`
	EstMinutes        int32     `json:"estMinutes" validate:"required,min=1,max=240"`
	MinReadSeconds    int32     `json:"minReadSeconds" validate:"min=0,max=3600"`
	SortOrder         int32     `json:"sortOrder"`
}

// Lesson is the lesson view (staff see any status; students only published).
type Lesson struct {
	ID                uuid.UUID  `json:"id"`
	TopicID           uuid.UUID  `json:"topicId"`
	Slug              string     `json:"slug"`
	Title             string     `json:"title"`
	BodyMd            string     `json:"bodyMd"`
	LearningLevel     string     `json:"learningLevel"`
	Difficulty        int16      `json:"difficulty"`
	LearningObjective string     `json:"learningObjective"`
	EstMinutes        int32      `json:"estMinutes"`
	MinReadSeconds    int32      `json:"minReadSeconds"`
	SortOrder         int32      `json:"sortOrder"`
	ReviewStatus      string     `json:"reviewStatus,omitempty"`
	Version           int32      `json:"version"`
	PublishedAt       *time.Time `json:"publishedAt"`
}

// StudentLesson is the student view of a published lesson.
func StudentLesson(l store.Lesson) Lesson { return toLesson(l, false) }

func toLesson(l store.Lesson, staff bool) Lesson {
	out := Lesson{ID: l.ID, TopicID: l.TopicID, Slug: l.Slug, Title: l.Title, BodyMd: l.BodyMd,
		LearningLevel: l.LearningLevel, Difficulty: l.Difficulty, LearningObjective: l.LearningObjective,
		EstMinutes: l.EstMinutes, MinReadSeconds: l.MinReadSeconds, SortOrder: l.SortOrder, Version: l.Version, PublishedAt: l.PublishedAt}
	if staff {
		out.ReviewStatus = string(l.ReviewStatus)
	}
	return out
}

func (in *LessonInput) normalise() {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Title = strings.TrimSpace(in.Title)
	in.LearningObjective = strings.TrimSpace(in.LearningObjective)
}

func (h *Handler) createLesson(w http.ResponseWriter, r *http.Request) {
	var in LessonInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.normalise()
	p, _ := auth.FromContext(r.Context())
	var l store.Lesson
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if n, err := q.TopicsExist(r.Context(), []uuid.UUID{in.TopicID}); err != nil {
			return err
		} else if n != 1 {
			return validationErr{"topicId": "Topic does not exist."}
		}
		src, err := q.GetDefaultSource(r.Context())
		if err != nil {
			return err
		}
		l, err = q.CreateLesson(r.Context(), store.CreateLessonParams{
			TopicID: in.TopicID, Slug: in.Slug, Title: in.Title, BodyMd: in.BodyMd, LearningLevel: in.LearningLevel,
			Difficulty: in.Difficulty, LearningObjective: in.LearningObjective, EstMinutes: in.EstMinutes,
			MinReadSeconds: in.MinReadSeconds, AuthorID: uuid.NullUUID{UUID: p.UserID, Valid: true},
			SourceID: uuid.NullUUID{UUID: src.ID, Valid: true}, SortOrder: in.SortOrder,
		})
		if err != nil {
			return lessonDBErr(err)
		}
		return audit(r.Context(), q, p.UserID, "lesson.create", "lesson", l.ID)
	})
	if h.handleWriteErr(w, err, "create lesson") {
		return
	}
	httpx.JSON(w, http.StatusCreated, toLesson(l, true))
}

func (h *Handler) updateLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "lesson_not_found", "Lesson not found.")
	if !ok {
		return
	}
	var in LessonInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.normalise()
	p, _ := auth.FromContext(r.Context())
	var l store.Lesson
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := q.GetLesson(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		if cur.TopicID != in.TopicID || cur.Slug != in.Slug {
			return validationErr{"slug": "Topic and slug cannot be changed. Create a new lesson instead."}
		}
		l, err = q.UpdateLesson(r.Context(), store.UpdateLessonParams{
			ID: id, Title: in.Title, BodyMd: in.BodyMd, LearningLevel: in.LearningLevel, Difficulty: in.Difficulty,
			LearningObjective: in.LearningObjective, EstMinutes: in.EstMinutes, MinReadSeconds: in.MinReadSeconds, SortOrder: in.SortOrder,
		})
		if err != nil {
			return lessonDBErr(err)
		}
		return audit(r.Context(), q, p.UserID, "lesson.update", "lesson", id)
	})
	if h.handleWriteErr(w, err, "update lesson") {
		return
	}
	httpx.JSON(w, http.StatusOK, toLesson(l, true))
}

func (h *Handler) submitLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "lesson_not_found", "Lesson not found.")
	if !ok {
		return
	}
	p, _ := auth.FromContext(r.Context())
	var l store.Lesson
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := q.GetLesson(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		if len(strings.TrimSpace(cur.BodyMd)) < 50 {
			return validationErr{"bodyMd": "Write the lesson before sending it for review."}
		}
		l, err = q.SetLessonStatus(r.Context(), store.SetLessonStatusParams{ID: id, ReviewStatus: store.ReviewStatusInReview})
		if err != nil {
			return err
		}
		return audit(r.Context(), q, p.UserID, "lesson.submit", "lesson", id)
	})
	if h.handleWriteErr(w, err, "submit lesson") {
		return
	}
	httpx.JSON(w, http.StatusOK, toLesson(l, true))
}

func (h *Handler) getLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "lesson_not_found", "Lesson not found.")
	if !ok {
		return
	}
	l, err := store.New(h.pool).GetLesson(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "lesson_not_found", "Lesson not found.")
		return
	}
	if err != nil {
		h.fail(w, "get lesson", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toLesson(l, true))
}

func (h *Handler) listLessons(w http.ResponseWriter, r *http.Request) {
	params := store.ListLessonsForStaffParams{Lim: 50}
	qs := r.URL.Query()
	if t := qs.Get("topicId"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			httpx.ValidationError(w, map[string]string{"topicId": "Not a valid id."})
			return
		}
		params.TopicID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if s := qs.Get("status"); s != "" {
		params.Status = store.NullReviewStatus{ReviewStatus: store.ReviewStatus(s), Valid: true}
		if !params.Status.ReviewStatus.Valid() {
			httpx.ValidationError(w, map[string]string{"status": "Unknown status."})
			return
		}
	}
	if o, err := strconv.Atoi(qs.Get("offset")); err == nil && o > 0 {
		params.Off = int32(o)
	}
	rows, err := store.New(h.pool).ListLessonsForStaff(r.Context(), params)
	if err != nil {
		h.fail(w, "list lessons", err)
		return
	}
	out := make([]Lesson, 0, len(rows))
	for _, l := range rows {
		out = append(out, toLesson(l, true))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

// studentLesson returns a published lesson only.
func (h *Handler) studentLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "lesson_not_found", "Lesson not found.")
	if !ok {
		return
	}
	l, err := store.New(h.pool).GetPublishedLesson(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "lesson_not_found", "Lesson not found.")
		return
	}
	if err != nil {
		h.fail(w, "get lesson", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toLesson(l, false))
}

func lessonDBErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return validationErr{"slug": "This topic already has a lesson with this slug."}
		case "23514":
			return validationErr{"slug": "Use lower-case letters, numbers and hyphens."}
		}
	}
	return err
}
