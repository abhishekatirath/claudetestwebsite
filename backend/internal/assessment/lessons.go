package assessment

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// LessonState is the student's progress on a lesson (Day 22).
type LessonState struct {
	Lesson         content.Lesson    `json:"lesson"`
	StartedAt      time.Time         `json:"startedAt"`
	CompletedAt    *time.Time        `json:"completedAt"`
	CanCompleteAt  time.Time         `json:"canCompleteAt"`
	MinReadSeconds int32             `json:"minReadSeconds"`
	Progress       *progress.Outcome `json:"progress,omitempty"`
}

func (h *Handler) startLesson(w http.ResponseWriter, r *http.Request) {
	h.lessonAction(w, r, false)
}

func (h *Handler) completeLesson(w http.ResponseWriter, r *http.Request) {
	h.lessonAction(w, r, true)
}

// lessonAction starts a lesson (idempotent) or completes it. Completing is
// only allowed after the lesson's minimum reading time, so XP cannot be
// farmed by clicking through.
func (h *Handler) lessonAction(w http.ResponseWriter, r *http.Request, complete bool) {
	id, ok := pathID(w, r, "id", "lesson_not_found", "Lesson not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	me := user(r)
	var out LessonState
	err := h.tx(ctx, func(q *store.Queries) error {
		l, err := q.GetPublishedLesson(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("lesson_not_found", "Lesson not found.")
		}
		if err != nil {
			return err
		}
		ch, err := q.GetTopicChapter(ctx, l.TopicID)
		if err != nil {
			return err
		}
		if err := checkUnlocked(ctx, q, me, ch); err != nil {
			return err
		}
		lp, err := q.GetLessonProgress(ctx, store.GetLessonProgressParams{UserID: me, LessonID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			if complete {
				return &httpErr{http.StatusConflict, "lesson_not_started", "Open the lesson before marking it complete."}
			}
			lp, err = q.StartLesson(ctx, store.StartLessonParams{UserID: me, LessonID: id})
		}
		if err != nil {
			return err
		}
		out = LessonState{Lesson: content.StudentLesson(l), StartedAt: lp.StartedAt, CompletedAt: lp.CompletedAt,
			MinReadSeconds: l.MinReadSeconds, CanCompleteAt: lp.StartedAt.Add(time.Duration(l.MinReadSeconds) * time.Second)}
		if !complete || lp.CompletedAt != nil {
			return nil
		}
		if h.now().Before(out.CanCompleteAt) {
			return &httpErr{http.StatusConflict, "lesson_too_quick", "Take a little more time with this lesson before marking it complete."}
		}
		done, err := q.CompleteLesson(ctx, store.CompleteLessonParams{UserID: me, LessonID: id})
		if err != nil {
			return err
		}
		out.CompletedAt = done.CompletedAt
		s, err := h.tracker.Begin(ctx, q, me)
		if err != nil {
			return err
		}
		if err := s.XP("lesson_complete", "lesson", id.String(), 1, -1); err != nil {
			return err
		}
		if err := s.Event(progress.EventLesson, 1); err != nil {
			return err
		}
		out.Progress, err = s.Finish()
		return err
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "lesson", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
