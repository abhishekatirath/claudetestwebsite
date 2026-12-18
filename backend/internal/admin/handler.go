// Package admin is the staff side of the platform (Days 45-87): game rules,
// users and roles, syllabus management, the expert review queue, CSV import,
// pilot settings, invite codes, analytics, question reports and coverage.
//
// Every /admin route needs the admin role. The /review routes need the
// reviewer or admin role, and nobody may approve their own work.
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the admin and review endpoints.
type Handler struct {
	pool *pgxpool.Pool
	log  *slog.Logger
	now  func() time.Time
}

// NewHandler creates the admin module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger) *Handler {
	return &Handler{pool: pool, log: log, now: time.Now}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/admin", func(r chi.Router) {
		r.Use(auth.RequireRole(auth.RoleAdmin))

		r.Get("/game-rules", h.gameRules)
		r.Put("/game-rules/xp/{code}", h.updateXPRule)
		r.Put("/game-rules/mastery", h.updateMastery)

		r.Get("/users", h.listUsers)
		r.Put("/users/{id}/roles", h.setRoles)
		r.Patch("/users/{id}", h.setUserStatus)

		r.Post("/subjects", h.createSubject)
		r.Post("/subjects/{id}/chapters", h.createChapter)
		r.Patch("/chapters/{id}", h.updateChapter)
		r.Post("/chapters/{id}/topics", h.createTopic)
		r.Patch("/topics/{id}", h.updateTopic)
		r.Get("/syllabi", h.listSyllabi)
		r.Post("/syllabi", h.createSyllabus)
		r.Post("/syllabi/{id}/verify", h.verifySyllabus)
		r.Post("/syllabi/{id}/make-current", h.makeSyllabusCurrent)

		r.Post("/import/questions", h.importQuestions)
		r.Put("/questions/{id}/pyq", h.setPYQ)

		r.Get("/settings", h.listSettings)
		r.Put("/settings/{key}", h.setSetting)
		r.Get("/invites", h.listInvites)
		r.Post("/invites", h.createInvite)
		r.Patch("/invites/{code}", h.updateInvite)

		r.Get("/analytics", h.analytics)
		r.Get("/question-quality", h.questionQuality)
		r.Get("/reports", h.listReports)
		r.Patch("/reports/{id}", h.resolveReport)
		r.Get("/coverage", h.coverage)
	})

	r.Route("/review", func(r chi.Router) {
		r.Use(auth.RequireRole(auth.RoleReviewer, auth.RoleAdmin))
		r.Get("/queue", h.queue)
		r.Get("/{type}/{id}/check", h.check)
		r.Get("/{type}/{id}/history", h.history)
		r.Post("/{type}/{id}/decision", h.decide)
		r.Post("/{type}/{id}/publish", h.publish)
		r.Post("/{type}/{id}/unpublish", h.unpublish)
	})

	r.With(auth.RequireAuth).Post("/questions/{id}/reports", h.reportQuestion)
}

// ---- shared helpers ----

type validationErr map[string]string

func (v validationErr) Error() string { return "validation failed" }

type httpErr struct {
	status    int
	code, msg string
}

func (e *httpErr) Error() string { return e.code }

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	var ve validationErr
	var he *httpErr
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve)
	case errors.As(err, &he):
		httpx.Error(w, he.status, he.code, he.msg)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Not found.")
	default:
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			httpx.Error(w, http.StatusConflict, "already_exists", "Something with this name or code already exists.")
			return
		}
		h.log.Error(what+" failed", "err", err)
		httpx.InternalError(w)
	}
}

func (h *Handler) tx(ctx context.Context, fn func(q *store.Queries) error) error {
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error { return fn(store.New(tx)) })
}

func me(r *http.Request) uuid.UUID {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, pgx.ErrNoRows
	}
	return id, nil
}

func audit(ctx context.Context, q *store.Queries, actor uuid.UUID, action, entity, id string, diff any) error {
	var b []byte
	if diff != nil {
		b, _ = json.Marshal(diff)
	}
	return q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{
		ActorID: uuid.NullUUID{UUID: actor, Valid: true}, Action: action, Entity: entity,
		EntityID: pgtype.Text{String: id, Valid: id != ""}, Diff: b,
	})
}

func nullUUID(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil} }

func queryInt(r *http.Request, key string, def, lo, hi int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	return max(lo, min(hi, v))
}

// day returns midnight UTC of t's date.
func day(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
