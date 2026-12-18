// Package catalog serves exams, education levels, preparation tracks and
// syllabi. Everything is data-driven so new exams need no code changes.
package catalog

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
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

// Handler exposes the catalogue endpoints.
type Handler struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

// NewHandler creates the catalogue module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger) *Handler {
	return &Handler{pool: pool, log: log}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	// Public: needed before and during onboarding.
	r.Get("/education-levels", h.listEducationLevels)
	r.Get("/exams", h.listExams)
	r.Get("/exams/{slug}", h.getExam)
	r.Get("/exams/{slug}/levels", h.listExamLevels)
	r.Get("/exams/{slug}/tracks", h.listTracks)
	r.Get("/exams/{slug}/syllabus", h.getSyllabus)
	r.Get("/exams/{slug}/subjects", h.listExamSubjects)
	r.Get("/subjects/{slug}", h.getSubject)
	r.Get("/topics/{id}", h.getTopic)

	// Admin only.
	r.Route("/admin/exams", func(r chi.Router) {
		r.Use(auth.RequireRole(auth.RoleAdmin))
		r.Get("/", h.adminListExams)
		r.Post("/", h.createExam)
		r.Patch("/{id}", h.updateExam)
	})
}

// ---- response shapes (camelCase JSON, see api/openapi.yaml) ----

// Exam is the public view of an exam.
type Exam struct {
	ID             uuid.UUID `json:"id"`
	Code           string    `json:"code"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	ShortName      string    `json:"shortName"`
	ConductingBody *string   `json:"conductingBody"`
	Description    string    `json:"description"`
	IsActive       bool      `json:"isActive"`
}

// Level is an education level such as Diploma or B.Tech.
type Level struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

// Track is a preparation track within an exam.
type Track struct {
	ID          uuid.UUID `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TargetYear  *int32    `json:"targetYear"`
}

// SyllabusSubject is a subject listed in an exam syllabus.
type SyllabusSubject struct {
	ID          uuid.UUID `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	WeightHint  *string   `json:"weightHint"`
}

// Syllabus is the current syllabus version for an exam.
type Syllabus struct {
	Version    string            `json:"version"`
	Verified   bool              `json:"verified"`
	VerifiedAt *time.Time        `json:"verifiedAt"`
	SourceURL  *string           `json:"sourceUrl"`
	Notes      string            `json:"notes"`
	Subjects   []SyllabusSubject `json:"subjects"`
}

// ExamDetail bundles an exam with its levels, tracks and syllabus summary.
type ExamDetail struct {
	Exam
	Levels   []Level   `json:"levels"`
	Tracks   []Track   `json:"tracks"`
	Syllabus *Syllabus `json:"syllabus"`
}

type list[T any] struct {
	Items []T `json:"items"`
}

func toExam(e store.Exam) Exam {
	return Exam{ID: e.ID, Code: e.Code, Slug: e.Slug, Name: e.Name, ShortName: e.ShortName,
		ConductingBody: textPtr(e.ConductingBody), Description: e.Description, IsActive: e.IsActive}
}

func toLevels(ls []store.EducationLevel) []Level {
	out := make([]Level, 0, len(ls))
	for _, l := range ls {
		out = append(out, Level{ID: l.ID, Code: l.Code, Name: l.Name})
	}
	return out
}

func toTracks(ts []store.Track) []Track {
	out := make([]Track, 0, len(ts))
	for _, t := range ts {
		tr := Track{ID: t.ID, Slug: t.Slug, Name: t.Name, Description: t.Description}
		if t.TargetYear.Valid {
			y := t.TargetYear.Int32
			tr.TargetYear = &y
		}
		out = append(out, tr)
	}
	return out
}

// ---- public handlers ----

func (h *Handler) listEducationLevels(w http.ResponseWriter, r *http.Request) {
	ls, err := store.New(h.pool).ListEducationLevels(r.Context())
	if err != nil {
		h.fail(w, "list education levels", err)
		return
	}
	httpx.JSON(w, http.StatusOK, list[Level]{Items: toLevels(ls)})
}

// listExams returns active exams; ?include=coming-soon also returns inactive
// ones so the app can show what is planned.
func (h *Handler) listExams(w http.ResponseWriter, r *http.Request) {
	es, err := store.New(h.pool).ListExams(r.Context(), r.URL.Query().Get("include") == "coming-soon")
	if err != nil {
		h.fail(w, "list exams", err)
		return
	}
	out := make([]Exam, 0, len(es))
	for _, e := range es {
		out = append(out, toExam(e))
	}
	httpx.JSON(w, http.StatusOK, list[Exam]{Items: out})
}

// examBySlug loads an exam visible to the public (active only), writing a 404
// itself when missing.
func (h *Handler) examBySlug(w http.ResponseWriter, r *http.Request) (store.Exam, bool) {
	e, err := store.New(h.pool).GetExamBySlug(r.Context(), chi.URLParam(r, "slug"))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !e.IsActive) {
		httpx.Error(w, http.StatusNotFound, "exam_not_found", "This exam is not available.")
		return store.Exam{}, false
	}
	if err != nil {
		h.fail(w, "get exam", err)
		return store.Exam{}, false
	}
	return e, true
}

func (h *Handler) getExam(w http.ResponseWriter, r *http.Request) {
	e, ok := h.examBySlug(w, r)
	if !ok {
		return
	}
	q := store.New(h.pool)
	levels, err := q.ListExamLevels(r.Context(), e.ID)
	if err != nil {
		h.fail(w, "list exam levels", err)
		return
	}
	tracks, err := q.ListTracks(r.Context(), e.ID)
	if err != nil {
		h.fail(w, "list tracks", err)
		return
	}
	syl, err := h.syllabus(r, e.ID)
	if err != nil {
		h.fail(w, "get syllabus", err)
		return
	}
	httpx.JSON(w, http.StatusOK, ExamDetail{Exam: toExam(e), Levels: toLevels(levels), Tracks: toTracks(tracks), Syllabus: syl})
}

func (h *Handler) listExamLevels(w http.ResponseWriter, r *http.Request) {
	e, ok := h.examBySlug(w, r)
	if !ok {
		return
	}
	ls, err := store.New(h.pool).ListExamLevels(r.Context(), e.ID)
	if err != nil {
		h.fail(w, "list exam levels", err)
		return
	}
	httpx.JSON(w, http.StatusOK, list[Level]{Items: toLevels(ls)})
}

func (h *Handler) listTracks(w http.ResponseWriter, r *http.Request) {
	e, ok := h.examBySlug(w, r)
	if !ok {
		return
	}
	ts, err := store.New(h.pool).ListTracks(r.Context(), e.ID)
	if err != nil {
		h.fail(w, "list tracks", err)
		return
	}
	httpx.JSON(w, http.StatusOK, list[Track]{Items: toTracks(ts)})
}

func (h *Handler) getSyllabus(w http.ResponseWriter, r *http.Request) {
	e, ok := h.examBySlug(w, r)
	if !ok {
		return
	}
	s, err := h.syllabus(r, e.ID)
	if err != nil {
		h.fail(w, "get syllabus", err)
		return
	}
	if s == nil {
		httpx.Error(w, http.StatusNotFound, "syllabus_not_found", "No syllabus has been published for this exam yet.")
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (h *Handler) syllabus(r *http.Request, examID uuid.UUID) (*Syllabus, error) {
	q := store.New(h.pool)
	s, err := q.GetCurrentSyllabus(r.Context(), examID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	subs, err := q.ListSyllabusSubjects(r.Context(), s.ID)
	if err != nil {
		return nil, err
	}
	out := &Syllabus{Version: s.VersionLabel, Verified: s.VerifiedAt != nil, VerifiedAt: s.VerifiedAt,
		SourceURL: textPtr(s.SourceUrl), Notes: s.Notes, Subjects: make([]SyllabusSubject, 0, len(subs))}
	for _, sub := range subs {
		out.Subjects = append(out.Subjects, SyllabusSubject{ID: sub.ID, Slug: sub.Slug, Name: sub.Name,
			Description: sub.Description, WeightHint: textPtr(sub.WeightHint)})
	}
	return out, nil
}

// ---- admin handlers ----

func (h *Handler) adminListExams(w http.ResponseWriter, r *http.Request) {
	es, err := store.New(h.pool).ListExams(r.Context(), true)
	if err != nil {
		h.fail(w, "list exams", err)
		return
	}
	out := make([]Exam, 0, len(es))
	for _, e := range es {
		out = append(out, toExam(e))
	}
	httpx.JSON(w, http.StatusOK, list[Exam]{Items: out})
}

type createExamRequest struct {
	Code            string  `json:"code" validate:"required,min=2,max=40"`
	Slug            string  `json:"slug" validate:"required,min=2,max=60"`
	Name            string  `json:"name" validate:"required,min=2,max=120"`
	ShortName       string  `json:"shortName" validate:"required,min=2,max=40"`
	ConductingBody  *string `json:"conductingBody" validate:"omitempty,max=200"`
	Description     string  `json:"description" validate:"max=2000"`
	DefaultLanguage string  `json:"defaultLanguage" validate:"omitempty,oneof=en hi"`
	IsActive        bool    `json:"isActive"`
	SortOrder       int32   `json:"sortOrder"`
}

func (h *Handler) createExam(w http.ResponseWriter, r *http.Request) {
	var req createExamRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	if req.DefaultLanguage == "" {
		req.DefaultLanguage = "en"
	}
	var e store.Exam
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		var err error
		e, err = q.CreateExam(r.Context(), store.CreateExamParams{
			Code: strings.ToUpper(strings.TrimSpace(req.Code)), Slug: strings.ToLower(strings.TrimSpace(req.Slug)),
			Name: strings.TrimSpace(req.Name), ShortName: strings.TrimSpace(req.ShortName),
			ConductingBody: optText(req.ConductingBody), Description: req.Description,
			DefaultLanguage: req.DefaultLanguage, IsActive: req.IsActive, SortOrder: req.SortOrder,
		})
		if err != nil {
			return err
		}
		return audit(r, q, "exam.create", e.ID, req)
	})
	if h.constraintError(w, err) {
		return
	}
	if err != nil {
		h.fail(w, "create exam", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toExam(e))
}

type updateExamRequest struct {
	Name           *string `json:"name" validate:"omitempty,min=2,max=120"`
	ShortName      *string `json:"shortName" validate:"omitempty,min=2,max=40"`
	ConductingBody *string `json:"conductingBody" validate:"omitempty,max=200"`
	Description    *string `json:"description" validate:"omitempty,max=2000"`
	IsActive       *bool   `json:"isActive"`
	SortOrder      *int32  `json:"sortOrder"`
}

func (h *Handler) updateExam(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "exam_not_found", "Exam not found.")
		return
	}
	var req updateExamRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	var e store.Exam
	err = pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		var err error
		e, err = q.UpdateExam(r.Context(), store.UpdateExamParams{
			ID: id, Name: optText(req.Name), ShortName: optText(req.ShortName), ConductingBody: optText(req.ConductingBody),
			Description: optText(req.Description), IsActive: optBool(req.IsActive), SortOrder: optInt(req.SortOrder),
		})
		if err != nil {
			return err
		}
		return audit(r, q, "exam.update", e.ID, req)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "exam_not_found", "Exam not found.")
		return
	}
	if h.constraintError(w, err) {
		return
	}
	if err != nil {
		h.fail(w, "update exam", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toExam(e))
}

// ---- helpers ----

func audit(r *http.Request, q *store.Queries, action string, id uuid.UUID, diff any) error {
	p, _ := auth.FromContext(r.Context())
	b, err := json.Marshal(diff)
	if err != nil {
		return err
	}
	return q.InsertAuditLog(r.Context(), store.InsertAuditLogParams{
		ActorID: uuid.NullUUID{UUID: p.UserID, Valid: true}, Action: action, Entity: "exam",
		EntityID: pgtype.Text{String: id.String(), Valid: true}, Diff: b,
	})
}

// constraintError turns database rule violations into friendly 409/422s.
func (h *Handler) constraintError(w http.ResponseWriter, err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	switch pgErr.Code {
	case "23505":
		httpx.Error(w, http.StatusConflict, "already_exists", "An exam with this code or slug already exists.")
	case "23514":
		httpx.ValidationError(w, map[string]string{constraintField(pgErr.ConstraintName): "This value is not in the allowed format."})
	default:
		return false
	}
	return true
}

func constraintField(name string) string {
	switch {
	case strings.Contains(name, "code"):
		return "code"
	case strings.Contains(name, "slug"):
		return "slug"
	default:
		return "body"
	}
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what+" failed", "err", err)
	httpx.InternalError(w)
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func optText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(*s), Valid: true}
}

func optBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func optInt(i *int32) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *i, Valid: true}
}
