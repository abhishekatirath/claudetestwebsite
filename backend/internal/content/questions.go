// Package content manages questions (Day 12) and lessons with explanations
// (Day 13).
//
// Safety rules enforced here:
//   - Students only ever see published items, and the student view of a
//     question never contains which option is correct, the numeric answer or
//     the explanation (they come with answer evaluation, Day 28).
//   - Authors cannot mark a question as an official previous-year question;
//     that needs verified PYQ tagging (Day 78).
//   - Nothing reaches students without review (Day 51, reviewer D-08).
package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the content endpoints.
type Handler struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

// NewHandler creates the content module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger) *Handler {
	return &Handler{pool: pool, log: log}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/question-types", h.listQuestionTypes)
	r.With(auth.RequireAuth).Get("/questions/{id}", h.studentQuestion)
	r.Get("/lessons/{id}", h.studentLesson)

	r.Route("/author", func(r chi.Router) {
		// Reviewers may read everything; only authors and admins write.
		r.Use(auth.RequireRole(auth.RoleAuthor, auth.RoleReviewer, auth.RoleAdmin))
		write := auth.RequireRole(auth.RoleAuthor, auth.RoleAdmin)

		r.Get("/questions", h.listQuestions)
		r.With(write).Post("/questions", h.createQuestion)
		r.Get("/questions/{id}", h.getQuestion)
		r.With(write).Put("/questions/{id}", h.updateQuestion)
		r.With(write).Post("/questions/{id}/submit", h.submitQuestion)

		r.Get("/lessons", h.listLessons)
		r.With(write).Post("/lessons", h.createLesson)
		r.Get("/lessons/{id}", h.getLesson)
		r.With(write).Put("/lessons/{id}", h.updateLesson)
		r.With(write).Post("/lessons/{id}/submit", h.submitLesson)
	})
}

// ---- shapes ----

// OptionInput is an answer option as an author writes it.
type OptionInput struct {
	BodyMd    string `json:"bodyMd" validate:"required,max=4000"`
	IsCorrect bool   `json:"isCorrect"`
}

// NumericInput is the accepted range for a numerical-answer question.
type NumericInput struct {
	Min           float64 `json:"min"`
	Max           float64 `json:"max"`
	Units         *string `json:"units" validate:"omitempty,max=40"`
	DecimalPlaces *int16  `json:"decimalPlaces" validate:"omitempty,min=0,max=6"`
}

// QuestionInput creates or replaces a draft question.
type QuestionInput struct {
	Type              string        `json:"type" validate:"required"`
	StemMd            string        `json:"stemMd" validate:"required,min=5,max=10000"`
	Options           []OptionInput `json:"options" validate:"omitempty,max=8,dive"`
	Numeric           *NumericInput `json:"numericAnswer"`
	ExplanationMd     string        `json:"explanationMd" validate:"max=20000"`
	TopicIDs          []uuid.UUID   `json:"topicIds" validate:"required,min=1,max=5"`
	Difficulty        int16         `json:"difficulty" validate:"required,min=1,max=5"`
	LearningLevel     string        `json:"learningLevel" validate:"required,oneof=diploma btech mtech gate"`
	LearningObjective string        `json:"learningObjective" validate:"max=500"`
	MarksHint         *float64      `json:"marksHint" validate:"omitempty,gt=0,lte=10"`
	Units             *string       `json:"units" validate:"omitempty,max=40"`
}

// StaffOption includes the answer key (staff only).
type StaffOption struct {
	ID        uuid.UUID `json:"id"`
	Label     string    `json:"label"`
	BodyMd    string    `json:"bodyMd"`
	IsCorrect bool      `json:"isCorrect"`
}

// StaffQuestion is the full question for authors and reviewers.
type StaffQuestion struct {
	ID                uuid.UUID     `json:"id"`
	Type              string        `json:"type"`
	StemMd            string        `json:"stemMd"`
	Options           []StaffOption `json:"options"`
	NumericAnswer     *NumericInput `json:"numericAnswer"`
	ExplanationMd     string        `json:"explanationMd"`
	TopicIDs          []uuid.UUID   `json:"topicIds"`
	Difficulty        int16         `json:"difficulty"`
	LearningLevel     string        `json:"learningLevel"`
	LearningObjective string        `json:"learningObjective"`
	MarksHint         *float64      `json:"marksHint"`
	Units             *string       `json:"units"`
	IsOfficialPyq     bool          `json:"isOfficialPyq"`
	ReviewStatus      string        `json:"reviewStatus"`
	Version           int32         `json:"version"`
	AuthorID          *uuid.UUID    `json:"authorId"`
}

// StudentOption has no answer key.
type StudentOption struct {
	ID     uuid.UUID `json:"id"`
	Label  string    `json:"label"`
	BodyMd string    `json:"bodyMd"`
}

// StudentQuestion is what a student sees before answering. It must never
// include the correct option(s), numeric answer or explanation.
type StudentQuestion struct {
	ID            uuid.UUID       `json:"id"`
	Type          string          `json:"type"`
	StemMd        string          `json:"stemMd"`
	Options       []StudentOption `json:"options"`
	Units         *string         `json:"units"`
	MarksHint     *float64        `json:"marksHint"`
	Difficulty    int16           `json:"difficulty"`
	TopicIDs      []uuid.UUID     `json:"topicIds"`
	IsOfficialPyq bool            `json:"isOfficialPyq"`
	Version       int32           `json:"version"`
}

// ---- validation ----

// checkQuestion applies the per-type rules and returns field errors.
func checkQuestion(in *QuestionInput, enabled map[string]bool) map[string]string {
	errs := map[string]string{}
	in.StemMd = strings.TrimSpace(in.StemMd)
	if !enabled[in.Type] {
		errs["type"] = "This question type is not available yet."
		return errs
	}
	switch in.Type {
	case "mcq_single", "mcq_multi":
		if in.Numeric != nil {
			errs["numericAnswer"] = "Only numerical-answer questions have a numeric answer."
		}
		if len(in.Options) < 2 {
			errs["options"] = "Add at least two options."
			break
		}
		correct := 0
		for _, o := range in.Options {
			if strings.TrimSpace(o.BodyMd) == "" {
				errs["options"] = "Options cannot be blank."
			}
			if o.IsCorrect {
				correct++
			}
		}
		if in.Type == "mcq_single" && correct != 1 {
			errs["options"] = "Mark exactly one option as correct."
		}
		if in.Type == "mcq_multi" && correct < 1 {
			errs["options"] = "Mark at least one option as correct."
		}
	case "numeric":
		if len(in.Options) > 0 {
			errs["options"] = "Numerical-answer questions have no options."
		}
		if in.Numeric == nil {
			errs["numericAnswer"] = "Give the accepted answer range."
		} else if in.Numeric.Min > in.Numeric.Max {
			errs["numericAnswer"] = "The minimum must not be more than the maximum."
		}
	}
	return errs
}

func enabledTypes(ctx context.Context, q *store.Queries) (map[string]bool, error) {
	ts, err := q.GetQuestionTypes(ctx)
	if err != nil {
		return nil, err
	}
	m := map[string]bool{}
	for _, t := range ts {
		m[t.Code] = t.IsEnabled
	}
	return m, nil
}

// CreateDraftQuestion validates and stores a new draft question (used by the
// editor and the CSV import). Validation problems come back as an error whose
// Fields method lists them.
func CreateDraftQuestion(ctx context.Context, q *store.Queries, in *QuestionInput, author uuid.UUID) (uuid.UUID, error) {
	if err := validateQuestion(ctx, q, in); err != nil {
		return uuid.Nil, err
	}
	src, err := q.GetDefaultSource(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	qn, err := q.CreateQuestion(ctx, store.CreateQuestionParams{
		TypeCode: in.Type, StemMd: in.StemMd, MarksHint: numeric(in.MarksHint), Difficulty: in.Difficulty,
		LearningLevel: in.LearningLevel, LearningObjective: strings.TrimSpace(in.LearningObjective),
		Units: text(in.Units), SourceID: src.ID, AuthorID: uuid.NullUUID{UUID: author, Valid: true},
	})
	if err != nil {
		return uuid.Nil, err
	}
	if err := writeQuestionParts(ctx, q, qn.ID, in, author, true); err != nil {
		return uuid.Nil, err
	}
	return qn.ID, audit(ctx, q, author, "question.create", "question", qn.ID)
}

// FieldErrors returns the per-field problems of a validation error, or nil.
func FieldErrors(err error) map[string]string {
	var ve validationErr
	if errors.As(err, &ve) {
		return ve
	}
	return nil
}

// ---- handlers ----

func (h *Handler) listQuestionTypes(w http.ResponseWriter, r *http.Request) {
	ts, err := store.New(h.pool).GetQuestionTypes(r.Context())
	if err != nil {
		h.fail(w, "list question types", err)
		return
	}
	type qt struct {
		Code      string `json:"code"`
		Name      string `json:"name"`
		IsEnabled bool   `json:"isEnabled"`
	}
	out := make([]qt, 0, len(ts))
	for _, t := range ts {
		out = append(out, qt{t.Code, t.Name, t.IsEnabled})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) createQuestion(w http.ResponseWriter, r *http.Request) {
	var in QuestionInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	p, _ := auth.FromContext(r.Context())
	var id uuid.UUID
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		var err error
		id, err = CreateDraftQuestion(r.Context(), store.New(tx), &in, p.UserID)
		return err
	})
	if h.handleWriteErr(w, err, "create question") {
		return
	}
	h.respondStaffQuestion(w, r, id, http.StatusCreated)
}

func (h *Handler) updateQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "question_not_found", "Question not found.")
	if !ok {
		return
	}
	var in QuestionInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	p, _ := auth.FromContext(r.Context())
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := q.GetQuestion(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		if cur.TypeCode != in.Type {
			return validationErr{"type": "The question type cannot be changed. Create a new question instead."}
		}
		if err := validateQuestion(r.Context(), q, &in); err != nil {
			return err
		}
		if _, err := q.UpdateQuestion(r.Context(), store.UpdateQuestionParams{
			ID: id, StemMd: in.StemMd, MarksHint: numeric(in.MarksHint), Difficulty: in.Difficulty,
			LearningLevel: in.LearningLevel, LearningObjective: strings.TrimSpace(in.LearningObjective), Units: text(in.Units),
		}); err != nil {
			return err
		}
		prev, err := q.GetLatestExplanation(r.Context(), id)
		changed := errors.Is(err, pgx.ErrNoRows) || (err == nil && prev.BodyMd != strings.TrimSpace(in.ExplanationMd))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := writeQuestionParts(r.Context(), q, id, &in, p.UserID, changed); err != nil {
			return err
		}
		return audit(r.Context(), q, p.UserID, "question.update", "question", id)
	})
	if h.handleWriteErr(w, err, "update question") {
		return
	}
	h.respondStaffQuestion(w, r, id, http.StatusOK)
}

// writeQuestionParts replaces options, numeric answer and topics, and adds a
// new explanation version when it changed.
func writeQuestionParts(ctx context.Context, q *store.Queries, id uuid.UUID, in *QuestionInput, author uuid.UUID, newExplanation bool) error {
	if err := q.DeleteQuestionOptions(ctx, id); err != nil {
		return err
	}
	for i, o := range in.Options {
		if err := q.InsertQuestionOption(ctx, store.InsertQuestionOptionParams{
			QuestionID: id, Label: string(rune('A' + i)), BodyMd: strings.TrimSpace(o.BodyMd), IsCorrect: o.IsCorrect, SortOrder: int32(i),
		}); err != nil {
			return err
		}
	}
	if err := q.DeleteNumericAnswer(ctx, id); err != nil {
		return err
	}
	if in.Numeric != nil {
		dp := pgtype.Int2{}
		if in.Numeric.DecimalPlaces != nil {
			dp = pgtype.Int2{Int16: *in.Numeric.DecimalPlaces, Valid: true}
		}
		if err := q.InsertNumericAnswer(ctx, store.InsertNumericAnswerParams{
			QuestionID: id, MinValue: numeric(&in.Numeric.Min), MaxValue: numeric(&in.Numeric.Max), Units: text(in.Numeric.Units), DecimalPlaces: dp,
		}); err != nil {
			return err
		}
	}
	if err := q.DeleteQuestionTopics(ctx, id); err != nil {
		return err
	}
	for i, t := range in.TopicIDs {
		if err := q.AddQuestionTopic(ctx, store.AddQuestionTopicParams{QuestionID: id, TopicID: t, IsPrimary: i == 0}); err != nil {
			return err
		}
	}
	if body := strings.TrimSpace(in.ExplanationMd); body != "" && newExplanation {
		return q.InsertExplanation(ctx, store.InsertExplanationParams{QuestionID: id, BodyMd: body, AuthorID: uuid.NullUUID{UUID: author, Valid: true}})
	}
	return nil
}

func validateQuestion(ctx context.Context, q *store.Queries, in *QuestionInput) error {
	enabled, err := enabledTypes(ctx, q)
	if err != nil {
		return err
	}
	if errs := checkQuestion(in, enabled); len(errs) > 0 {
		return validationErr(errs)
	}
	seen := map[uuid.UUID]bool{}
	for _, t := range in.TopicIDs {
		if seen[t] {
			return validationErr{"topicIds": "A topic is listed twice."}
		}
		seen[t] = true
	}
	n, err := q.TopicsExist(ctx, in.TopicIDs)
	if err != nil {
		return err
	}
	if int(n) != len(in.TopicIDs) {
		return validationErr{"topicIds": "One or more topics do not exist."}
	}
	return nil
}

func (h *Handler) submitQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "question_not_found", "Question not found.")
	if !ok {
		return
	}
	p, _ := auth.FromContext(r.Context())
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := q.GetQuestion(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		// Every question needs a worked explanation before expert review.
		if _, err := q.GetLatestExplanation(r.Context(), id); errors.Is(err, pgx.ErrNoRows) {
			return validationErr{"explanationMd": "Add an explanation before sending for review."}
		} else if err != nil {
			return err
		}
		if _, err := q.SetQuestionStatus(r.Context(), store.SetQuestionStatusParams{ID: id, ReviewStatus: store.ReviewStatusInReview}); err != nil {
			return err
		}
		return audit(r.Context(), q, p.UserID, "question.submit", "question", id)
	})
	if h.handleWriteErr(w, err, "submit question") {
		return
	}
	h.respondStaffQuestion(w, r, id, http.StatusOK)
}

func (h *Handler) getQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "question_not_found", "Question not found.")
	if !ok {
		return
	}
	h.respondStaffQuestion(w, r, id, http.StatusOK)
}

func (h *Handler) listQuestions(w http.ResponseWriter, r *http.Request) {
	params := store.ListQuestionsForStaffParams{Lim: 50}
	qs := r.URL.Query()
	if s := qs.Get("status"); s != "" {
		params.Status = store.NullReviewStatus{ReviewStatus: store.ReviewStatus(s), Valid: true}
		if !params.Status.ReviewStatus.Valid() {
			httpx.ValidationError(w, map[string]string{"status": "Unknown status."})
			return
		}
	}
	if t := qs.Get("topicId"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			httpx.ValidationError(w, map[string]string{"topicId": "Not a valid id."})
			return
		}
		params.TopicID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if qs.Get("mine") == "true" {
		p, _ := auth.FromContext(r.Context())
		params.AuthorID = uuid.NullUUID{UUID: p.UserID, Valid: true}
	}
	if o, err := strconv.Atoi(qs.Get("offset")); err == nil && o > 0 {
		params.Off = int32(o)
	}
	rows, err := store.New(h.pool).ListQuestionsForStaff(r.Context(), params)
	if err != nil {
		h.fail(w, "list questions", err)
		return
	}
	type item struct {
		ID           uuid.UUID `json:"id"`
		Type         string    `json:"type"`
		StemMd       string    `json:"stemMd"`
		Difficulty   int16     `json:"difficulty"`
		ReviewStatus string    `json:"reviewStatus"`
		Version      int32     `json:"version"`
	}
	out := make([]item, 0, len(rows))
	for _, q := range rows {
		out = append(out, item{q.ID, q.TypeCode, q.StemMd, q.Difficulty, string(q.ReviewStatus), q.Version})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) studentQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "question_not_found", "Question not found.")
	if !ok {
		return
	}
	out, err := LoadStudentQuestion(r.Context(), store.New(h.pool), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "question_not_found", "Question not found.")
		return
	}
	if err != nil {
		h.fail(w, "get question", err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// LoadStudentQuestion loads a published question without its answer key.
// It returns pgx.ErrNoRows when the question is not published.
func LoadStudentQuestion(ctx context.Context, q *store.Queries, id uuid.UUID) (StudentQuestion, error) {
	qn, err := q.GetPublishedQuestion(ctx, id)
	if err != nil {
		return StudentQuestion{}, err
	}
	opts, err := q.ListQuestionOptions(ctx, id)
	if err != nil {
		return StudentQuestion{}, err
	}
	topics, err := q.ListQuestionTopicIDs(ctx, id)
	if err != nil {
		return StudentQuestion{}, err
	}
	out := StudentQuestion{ID: qn.ID, Type: qn.TypeCode, StemMd: qn.StemMd, Units: textPtr(qn.Units),
		MarksHint: numPtr(qn.MarksHint), Difficulty: qn.Difficulty, TopicIDs: topics,
		IsOfficialPyq: qn.IsOfficialPyq, Version: qn.Version, Options: make([]StudentOption, 0, len(opts))}
	for _, o := range opts {
		out.Options = append(out.Options, StudentOption{ID: o.ID, Label: o.Label, BodyMd: o.BodyMd})
	}
	return out, nil
}

func (h *Handler) respondStaffQuestion(w http.ResponseWriter, r *http.Request, id uuid.UUID, status int) {
	out, err := LoadStaffQuestion(r.Context(), store.New(h.pool), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "question_not_found", "Question not found.")
		return
	}
	if err != nil {
		h.fail(w, "get question", err)
		return
	}
	httpx.JSON(w, status, out)
}

// LoadStaffQuestion reads a question with its key, for staff and for the
// version snapshot taken at publication.
func LoadStaffQuestion(ctx context.Context, q *store.Queries, id uuid.UUID) (StaffQuestion, error) {
	qn, err := q.GetQuestion(ctx, id)
	if err != nil {
		return StaffQuestion{}, err
	}
	out := StaffQuestion{ID: qn.ID, Type: qn.TypeCode, StemMd: qn.StemMd, Difficulty: qn.Difficulty,
		LearningLevel: qn.LearningLevel, LearningObjective: qn.LearningObjective, MarksHint: numPtr(qn.MarksHint),
		Units: textPtr(qn.Units), IsOfficialPyq: qn.IsOfficialPyq, ReviewStatus: string(qn.ReviewStatus), Version: qn.Version}
	if qn.AuthorID.Valid {
		out.AuthorID = &qn.AuthorID.UUID
	}
	opts, err := q.ListQuestionOptions(ctx, id)
	if err != nil {
		return out, err
	}
	out.Options = make([]StaffOption, 0, len(opts))
	for _, o := range opts {
		out.Options = append(out.Options, StaffOption{o.ID, o.Label, o.BodyMd, o.IsCorrect})
	}
	if na, err := q.GetNumericAnswer(ctx, id); err == nil {
		dp := (*int16)(nil)
		if na.DecimalPlaces.Valid {
			dp = &na.DecimalPlaces.Int16
		}
		mn, mx := numPtr(na.MinValue), numPtr(na.MaxValue)
		out.NumericAnswer = &NumericInput{Min: *mn, Max: *mx, Units: textPtr(na.Units), DecimalPlaces: dp}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if ex, err := q.GetLatestExplanation(ctx, id); err == nil {
		out.ExplanationMd = ex.BodyMd
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	out.TopicIDs, err = q.ListQuestionTopicIDs(ctx, id)
	return out, err
}

// ---- shared helpers ----

type validationErr map[string]string

func (v validationErr) Error() string { return "validation failed" }

var (
	errNotEditable = errors.New("not editable")
	errNotOwner    = errors.New("not owner")
)

// canEdit allows the author (or an admin) to change drafts and items sent
// back by the reviewer.
func canEdit(p auth.Principal, author uuid.NullUUID, status store.ReviewStatus) error {
	if !p.HasRole(auth.RoleAdmin) && (!author.Valid || author.UUID != p.UserID) {
		return errNotOwner
	}
	if status != store.ReviewStatusDraft && status != store.ReviewStatusChangesRequested {
		return errNotEditable
	}
	return nil
}

func (h *Handler) handleWriteErr(w http.ResponseWriter, err error, what string) bool {
	var ve validationErr
	switch {
	case err == nil:
		return false
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, errNotOwner):
		httpx.Error(w, http.StatusForbidden, "forbidden", "Only the author or an admin can change this.")
	case errors.Is(err, errNotEditable):
		httpx.Error(w, http.StatusConflict, "not_editable", "This item is in review or published and cannot be edited now.")
	default:
		h.fail(w, what, err)
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what+" failed", "err", err)
	httpx.InternalError(w)
}

func pathID(w http.ResponseWriter, r *http.Request, code, msg string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, code, msg)
		return uuid.Nil, false
	}
	return id, true
}

func audit(ctx context.Context, q *store.Queries, actor uuid.UUID, action, entity string, id uuid.UUID) error {
	diff, _ := json.Marshal(map[string]string{"id": id.String()})
	return q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{
		ActorID: uuid.NullUUID{UUID: actor, Valid: true}, Action: action, Entity: entity,
		EntityID: pgtype.Text{String: id.String(), Valid: true}, Diff: diff,
	})
}

func numeric(f *float64) pgtype.Numeric {
	var n pgtype.Numeric
	if f == nil {
		return n
	}
	if err := n.Scan(strconv.FormatFloat(*f, 'f', -1, 64)); err != nil {
		panic(fmt.Sprintf("numeric %v: %v", *f, err))
	}
	return n
}

func numPtr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	return &f.Float64
}

func text(s *string) pgtype.Text {
	if s == nil || strings.TrimSpace(*s) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(*s), Valid: true}
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
