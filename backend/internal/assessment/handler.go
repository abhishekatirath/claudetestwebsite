// Package assessment serves lessons in progress, practice and tests (Days
// 22-29), and topic and boss tests for the game world (Day 37).
//
// Every answer is checked on the server. Correct answers and explanations
// are only sent after the student answers (practice) or submits (tests).
// XP, mastery and ratings are changed only by the progress package, inside
// the same transaction.
package assessment

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the assessment endpoints.
type Handler struct {
	pool    *pgxpool.Pool
	log     *slog.Logger
	tracker *progress.Tracker
}

// NewHandler creates the assessment module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger, tracker *progress.Tracker) *Handler {
	if tracker == nil {
		tracker = progress.New()
	}
	return &Handler{pool: pool, log: log, tracker: tracker}
}

func (h *Handler) now() time.Time { return h.tracker.Now() }

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Post("/lessons/{id}/start", h.startLesson)
		r.Post("/lessons/{id}/complete", h.completeLesson)

		r.Get("/practice/topics/{topicId}/next", h.nextQuestion)
		r.Post("/practice/answers", h.answer)

		r.Post("/topics/{topicId}/tests", h.startTopicTest)
		r.Post("/chapters/{chapterId}/boss", h.startBoss)
		r.Get("/attempts/{id}", h.getAttempt)
		r.Put("/attempts/{id}/answers/{questionId}", h.saveAnswer)
		r.Post("/attempts/{id}/submit", h.submit)
		r.Get("/attempts/{id}/result", h.result)
	})
}

// errLocked means the chapter is not unlocked for this student yet.
var errLocked = errors.New("chapter locked")

// checkUnlocked applies the subject-map unlock rule to a chapter.
func checkUnlocked(ctx context.Context, q *store.Queries, user, chapter uuid.UUID) error {
	info, err := q.GetChapterUnlockInfo(ctx, store.GetChapterUnlockInfoParams{ChapterID: chapter, UserID: user})
	if err != nil {
		return err
	}
	if info.HasPrev > 0 && info.PrevMastery < info.Threshold {
		return errLocked
	}
	return nil
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what, "err", err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
}

// writeErr maps common errors to responses; it returns false for unknown ones.
func writeErr(w http.ResponseWriter, err error) bool {
	var he *httpErr
	var ve validationErr
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve)
	case errors.As(err, &he):
		httpx.Error(w, he.status, he.code, he.msg)
	case errors.Is(err, errLocked):
		httpx.Error(w, http.StatusForbidden, "chapter_locked", "This region is still locked. Raise your mastery in the previous one first.")
	default:
		return false
	}
	return true
}

type httpErr struct {
	status    int
	code, msg string
}

func (e *httpErr) Error() string { return e.code }

func notFound(code, msg string) error { return &httpErr{http.StatusNotFound, code, msg} }

func pathID(w http.ResponseWriter, r *http.Request, name, code, msg string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, code, msg)
		return uuid.Nil, false
	}
	return id, true
}

func user(r *http.Request) uuid.UUID {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

// tx runs fn in a transaction.
func (h *Handler) tx(ctx context.Context, fn func(q *store.Queries) error) error {
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error { return fn(store.New(tx)) })
}

type validationErr map[string]string

func (v validationErr) Error() string { return "validation failed" }

func validation(msg string) error { return validationErr{"answer": msg} }

func validationField(field, msg string) error { return validationErr{field: msg} }
