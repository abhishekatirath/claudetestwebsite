// Package interview holds the student community features of Days 68-72:
// the Interview Hall (practice questions with model answers and self-rating),
// weekly leaderboards (display name only, students can opt out, decision
// D-11) and the study-helper prototype.
//
// The study helper is retrieval only: it searches lessons and revision cards
// that an expert has reviewed and published, and shows excerpts with links.
// It does not call any AI model and never writes new technical content. It is
// off until an admin switches on tutor_enabled. An AI layer would need a
// separate decision, an API key and the safety review in docs/13.
package interview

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
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the Interview Hall, leaderboards and study helper.
type Handler struct {
	pool    *pgxpool.Pool
	log     *slog.Logger
	tracker *progress.Tracker
}

// NewHandler creates the module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger, t *progress.Tracker) *Handler {
	if t == nil {
		t = progress.New()
	}
	return &Handler{pool: pool, log: log, tracker: t}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Get("/interview/questions", h.listQuestions)
		r.Get("/interview/questions/{id}", h.getQuestion)
		r.Post("/interview/questions/{id}/attempts", h.attempt)
		r.Get("/leaderboards/{kind}", h.leaderboard)
		r.Get("/tutor/status", h.tutorStatus)
		r.Post("/tutor/ask", h.ask)
	})
	r.Route("/author/interview", func(r chi.Router) {
		r.Use(auth.RequireRole(auth.RoleAuthor, auth.RoleReviewer, auth.RoleAdmin))
		write := auth.RequireRole(auth.RoleAuthor, auth.RoleAdmin)
		r.Get("/", h.staffList)
		r.With(write).Post("/", h.create)
		r.Get("/{id}", h.staffGet)
		r.With(write).Put("/{id}", h.update)
		r.With(write).Post("/{id}/submit", h.submit)
	})
}

type httpErr struct {
	status    int
	code, msg string
}

func (e *httpErr) Error() string { return e.code }

type validationErr map[string]string

func (v validationErr) Error() string { return "validation failed" }

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	var he *httpErr
	var ve validationErr
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve)
	case errors.As(err, &he):
		httpx.Error(w, he.status, he.code, he.msg)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Not found.")
	default:
		h.log.Error(what+" failed", "err", err)
		httpx.InternalError(w)
	}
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

func (h *Handler) tx(r *http.Request, fn func(q *store.Queries) error) error {
	return pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error { return fn(store.New(tx)) })
}

// ---- Interview Hall (Day 71) ----

// Roles a student can prepare for.
var Roles = map[string]string{
	"general": "General", "psu": "PSU interview", "site_engineer": "Site engineer",
	"design_engineer": "Design engineer", "higher_studies": "M.Tech / higher studies",
}

// Question is an interview question; the model answer is hidden until the
// student has tried it (Attempt).
type Question struct {
	ID             uuid.UUID  `json:"id"`
	TopicID        *uuid.UUID `json:"topicId"`
	TopicName      string     `json:"topicName,omitempty"`
	Role           string     `json:"role"`
	Difficulty     int16      `json:"difficulty"`
	QuestionMd     string     `json:"questionMd"`
	Tries          int32      `json:"tries"`
	BestConfidence int32      `json:"bestConfidence"`
}

func (h *Handler) listQuestions(w http.ResponseWriter, r *http.Request) {
	arg := store.ListPublishedInterviewParams{UserID: me(r)}
	if role := r.URL.Query().Get("role"); role != "" {
		arg.Role = pgtype.Text{String: role, Valid: true}
	}
	if t := r.URL.Query().Get("topicId"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			httpx.ValidationError(w, map[string]string{"topicId": "Unknown topic."})
			return
		}
		arg.TopicID = uuid.NullUUID{UUID: id, Valid: true}
	}
	rows, err := store.New(h.pool).ListPublishedInterview(r.Context(), arg)
	if err != nil {
		h.fail(w, "interview list", err)
		return
	}
	out := make([]Question, 0, len(rows))
	for _, x := range rows {
		q := Question{ID: x.ID, TopicName: x.TopicName, Role: x.Role, Difficulty: x.Difficulty, QuestionMd: x.QuestionMd,
			Tries: x.Tries, BestConfidence: x.BestConfidence}
		if x.TopicID.Valid {
			q.TopicID = &x.TopicID.UUID
		}
		out = append(out, q)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out, "roles": Roles})
}

func (h *Handler) getQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "interview question", err)
		return
	}
	x, err := store.New(h.pool).GetPublishedInterview(r.Context(), id)
	if err != nil {
		h.fail(w, "interview question", err)
		return
	}
	q := Question{ID: x.ID, Role: x.Role, Difficulty: x.Difficulty, QuestionMd: x.QuestionMd}
	if x.TopicID.Valid {
		q.TopicID = &x.TopicID.UUID
	}
	httpx.JSON(w, http.StatusOK, q)
}

// attempt records that the student answered (aloud or in writing) and rated
// their confidence, then reveals the model answer and key points.
func (h *Handler) attempt(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "interview attempt", err)
		return
	}
	var in struct {
		Confidence int16  `json:"confidence"`
		Notes      string `json:"notes"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Confidence < 1 || in.Confidence > 3 {
		httpx.ValidationError(w, map[string]string{"confidence": "Rate yourself 1 (unsure), 2 (partly) or 3 (confident)."})
		return
	}
	if len(in.Notes) > 4000 {
		httpx.ValidationError(w, map[string]string{"notes": "Keep notes under 4000 characters."})
		return
	}
	var out struct {
		ModelAnswerMd string            `json:"modelAnswerMd"`
		KeyPoints     []string          `json:"keyPoints"`
		Progress      *progress.Outcome `json:"progress"`
	}
	err = h.tx(r, func(q *store.Queries) error {
		x, err := q.GetPublishedInterview(r.Context(), id)
		if err != nil {
			return err
		}
		if _, err := q.CreateInterviewAttempt(r.Context(), store.CreateInterviewAttemptParams{UserID: me(r), QuestionID: id,
			Confidence: in.Confidence, Notes: strings.TrimSpace(in.Notes)}); err != nil {
			return err
		}
		s, err := h.tracker.Begin(r.Context(), q, me(r))
		if err != nil {
			return err
		}
		if err := s.Event(progress.EventInterview, 1); err != nil {
			return err
		}
		// XP once per question per day, so repeating one question does not farm XP.
		if err := s.XP("interview_practice", "interview", id.String()+":"+s.Today().Format("2006-01-02"), 1, -1); err != nil {
			return err
		}
		out.ModelAnswerMd, out.KeyPoints = x.ModelAnswerMd, x.KeyPoints
		out.Progress, err = s.Finish()
		return err
	})
	if err != nil {
		h.fail(w, "interview attempt", err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// ---- authoring ----

type input struct {
	TopicID       *uuid.UUID `json:"topicId"`
	Role          string     `json:"role"`
	Difficulty    int16      `json:"difficulty"`
	QuestionMd    string     `json:"questionMd"`
	ModelAnswerMd string     `json:"modelAnswerMd"`
	KeyPoints     []string   `json:"keyPoints"`
}

func (in *input) check() validationErr {
	errs := validationErr{}
	in.QuestionMd, in.ModelAnswerMd = strings.TrimSpace(in.QuestionMd), strings.TrimSpace(in.ModelAnswerMd)
	if in.Role == "" {
		in.Role = "general"
	}
	if _, ok := Roles[in.Role]; !ok {
		errs["role"] = "Unknown role."
	}
	if in.Difficulty == 0 {
		in.Difficulty = 2
	}
	if in.Difficulty < 1 || in.Difficulty > 5 {
		errs["difficulty"] = "Use 1 to 5."
	}
	if len(in.QuestionMd) < 5 || len(in.QuestionMd) > 2000 {
		errs["questionMd"] = "Write the question (5-2000 characters)."
	}
	if len(in.ModelAnswerMd) < 5 || len(in.ModelAnswerMd) > 10000 {
		errs["modelAnswerMd"] = "Write a model answer (5-10000 characters)."
	}
	kp := in.KeyPoints[:0]
	for _, k := range in.KeyPoints {
		if k = strings.TrimSpace(k); k != "" {
			kp = append(kp, k)
		}
	}
	in.KeyPoints = kp
	if in.KeyPoints == nil {
		in.KeyPoints = []string{}
	}
	if len(in.KeyPoints) > 12 {
		errs["keyPoints"] = "Up to 12 key points."
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

func staffOut(x store.InterviewQuestion) map[string]any {
	var topic *uuid.UUID
	if x.TopicID.Valid {
		topic = &x.TopicID.UUID
	}
	return map[string]any{"id": x.ID, "topicId": topic, "role": x.Role, "difficulty": x.Difficulty, "questionMd": x.QuestionMd,
		"modelAnswerMd": x.ModelAnswerMd, "keyPoints": x.KeyPoints, "reviewStatus": x.ReviewStatus, "version": x.Version,
		"authorId": x.AuthorID.UUID, "updatedAt": x.UpdatedAt}
}

func topicParam(t *uuid.UUID) uuid.NullUUID {
	if t == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *t, Valid: true}
}

func auditJSON(q *store.Queries, r *http.Request, action string, id uuid.UUID) error {
	b, _ := json.Marshal(map[string]string{"id": id.String()})
	return q.InsertAuditEntry(r.Context(), store.InsertAuditEntryParams{ActorID: uuid.NullUUID{UUID: me(r), Valid: true},
		Action: action, Entity: "interview", EntityID: pgtype.Text{String: id.String(), Valid: true}, Diff: b})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in input
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(); errs != nil {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.InterviewQuestion
	err := h.tx(r, func(q *store.Queries) error {
		var err error
		if out, err = q.CreateInterviewQuestion(r.Context(), store.CreateInterviewQuestionParams{TopicID: topicParam(in.TopicID),
			Role: in.Role, Difficulty: in.Difficulty, QuestionMd: in.QuestionMd, ModelAnswerMd: in.ModelAnswerMd,
			KeyPoints: in.KeyPoints, AuthorID: uuid.NullUUID{UUID: me(r), Valid: true}}); err != nil {
			if strings.Contains(err.Error(), "topic_id_fkey") {
				return validationErr{"topicId": "Unknown topic."}
			}
			return err
		}
		return auditJSON(q, r, "interview.create", out.ID)
	})
	if err != nil {
		h.fail(w, "create interview", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, staffOut(out))
}

func canEdit(r *http.Request, x store.InterviewQuestion) error {
	p, _ := auth.FromContext(r.Context())
	if !p.HasRole(auth.RoleAdmin) && (!x.AuthorID.Valid || x.AuthorID.UUID != p.UserID) {
		return &httpErr{http.StatusForbidden, "forbidden", "Only the author or an admin can change this."}
	}
	if x.ReviewStatus != store.ReviewStatusDraft && x.ReviewStatus != store.ReviewStatusChangesRequested {
		return &httpErr{http.StatusConflict, "not_editable", "This item is in review or published and cannot be edited now."}
	}
	return nil
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "update interview", err)
		return
	}
	var in input
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(); errs != nil {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.InterviewQuestion
	err = h.tx(r, func(q *store.Queries) error {
		cur, err := q.GetInterviewQuestion(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(r, cur); err != nil {
			return err
		}
		if out, err = q.UpdateInterviewQuestion(r.Context(), store.UpdateInterviewQuestionParams{ID: id, TopicID: topicParam(in.TopicID),
			Role: in.Role, Difficulty: in.Difficulty, QuestionMd: in.QuestionMd, ModelAnswerMd: in.ModelAnswerMd, KeyPoints: in.KeyPoints}); err != nil {
			return err
		}
		return auditJSON(q, r, "interview.update", id)
	})
	if err != nil {
		h.fail(w, "update interview", err)
		return
	}
	httpx.JSON(w, http.StatusOK, staffOut(out))
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "submit interview", err)
		return
	}
	var out store.SetInterviewReviewRow
	err = h.tx(r, func(q *store.Queries) error {
		cur, err := q.GetInterviewQuestion(r.Context(), id)
		if err != nil {
			return err
		}
		if err := canEdit(r, cur); err != nil {
			return err
		}
		if out, err = q.SetInterviewReview(r.Context(), store.SetInterviewReviewParams{ID: id, Status: store.ReviewStatusInReview}); err != nil {
			return err
		}
		return auditJSON(q, r, "interview.submit", id)
	})
	if err != nil {
		h.fail(w, "submit interview", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "reviewStatus": out.ReviewStatus})
}

func (h *Handler) staffList(w http.ResponseWriter, r *http.Request) {
	st := store.NullReviewStatus{}
	if s := r.URL.Query().Get("status"); s != "" {
		st = store.NullReviewStatus{ReviewStatus: store.ReviewStatus(s), Valid: true}
	}
	rows, err := store.New(h.pool).ListInterviewForStaff(r.Context(), st)
	if err != nil {
		h.fail(w, "interview staff list", err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, x := range rows {
		out = append(out, staffOut(x))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) staffGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "interview staff get", err)
		return
	}
	x, err := store.New(h.pool).GetInterviewQuestion(r.Context(), id)
	if err != nil {
		h.fail(w, "interview staff get", err)
		return
	}
	httpx.JSON(w, http.StatusOK, staffOut(x))
}

// ---- weekly leaderboards (Day 68) ----

// MinAnswers is how many answers this week a student needs to appear on
// the accuracy board, so two lucky answers do not top it.
const MinAnswers = 20

func (h *Handler) setting(r *http.Request, key string) bool {
	b, err := store.New(h.pool).GetAppSetting(r.Context(), key)
	if err != nil {
		return false
	}
	var v bool
	_ = json.Unmarshal(b, &v)
	return v
}

// weekStart is Monday 00:00 in India time (the pilot's time zone).
func weekStart(now time.Time) time.Time {
	ist := time.FixedZone("IST", 5*3600+1800)
	t := now.In(ist)
	wd := (int(t.Weekday()) + 6) % 7
	y, m, d := t.AddDate(0, 0, -wd).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, ist)
}

func (h *Handler) leaderboard(w http.ResponseWriter, r *http.Request) {
	if !h.setting(r, "leaderboards_enabled") {
		httpx.Error(w, http.StatusNotFound, "leaderboards_off", "Leaderboards are switched off.")
		return
	}
	kind := chi.URLParam(r, "kind")
	since := weekStart(h.tracker.Now())
	q := store.New(h.pool)
	type row struct {
		UserID      uuid.UUID
		DisplayName string
		Answers     int32
		Value       float64
	}
	var rows []row
	var err error
	switch kind {
	case "accuracy":
		var rs []store.LeaderboardAccuracyRow
		rs, err = q.LeaderboardAccuracy(r.Context(), store.LeaderboardAccuracyParams{Since: since, MinAnswers: MinAnswers})
		for _, x := range rs {
			rows = append(rows, row(x))
		}
	case "consistency":
		var rs []store.LeaderboardConsistencyRow
		rs, err = q.LeaderboardConsistency(r.Context(), pgtype.Date{Time: time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, time.UTC), Valid: true})
		for _, x := range rs {
			rows = append(rows, row(x))
		}
	case "mastery":
		var rs []store.LeaderboardMasteryRow
		rs, err = q.LeaderboardMastery(r.Context(), &since)
		for _, x := range rs {
			rows = append(rows, row(x))
		}
	default:
		httpx.Error(w, http.StatusNotFound, "not_found", "Unknown leaderboard. Use accuracy, consistency or mastery.")
		return
	}
	if err != nil {
		h.fail(w, "leaderboard", err)
		return
	}
	type entry struct {
		Rank        int     `json:"rank"`
		DisplayName string  `json:"displayName"`
		Value       float64 `json:"value"`
		Me          bool    `json:"me"`
	}
	out := make([]entry, 0, len(rows))
	var mine *entry
	rank, prev := 0, -1.0
	for i, x := range rows {
		if x.Value != prev {
			rank, prev = i+1, x.Value
		}
		e := entry{Rank: rank, DisplayName: x.DisplayName, Value: x.Value, Me: x.UserID == me(r)}
		if e.Me {
			c := e
			mine = &c
		}
		if i < 20 {
			out = append(out, e)
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"kind": kind, "weekStart": since.Format(time.RFC3339), "items": out, "me": mine,
		"minAnswers": MinAnswers})
}

// ---- study helper prototype (Day 72) ----

func (h *Handler) tutorStatus(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"enabled": h.setting(r, "tutor_enabled"), "mode": "search_reviewed_content"})
}

func (h *Handler) ask(w http.ResponseWriter, r *http.Request) {
	if !h.setting(r, "tutor_enabled") {
		httpx.Error(w, http.StatusNotFound, "tutor_off", "The study helper is switched off.")
		return
	}
	var in struct {
		Question string `json:"question"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Question = strings.TrimSpace(in.Question)
	if len(in.Question) < 3 || len(in.Question) > 500 {
		httpx.ValidationError(w, map[string]string{"question": "Ask in 3 to 500 characters."})
		return
	}
	q := store.New(h.pool)
	rows, err := q.TutorSearch(r.Context(), in.Question)
	if err != nil {
		h.fail(w, "tutor", err)
		return
	}
	type hit struct {
		Kind      string    `json:"kind"`
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		TopicID   uuid.UUID `json:"topicId"`
		TopicName string    `json:"topicName"`
		Excerpt   string    `json:"excerpt"`
	}
	out := make([]hit, 0, len(rows))
	ids := make([]string, 0, len(rows))
	for _, x := range rows {
		out = append(out, hit{x.Kind, x.ID, x.Title, x.TopicID, x.TopicName, stripMarks(x.Excerpt)})
		ids = append(ids, x.Kind+":"+x.ID.String())
	}
	if err := q.LogTutorQuery(r.Context(), store.LogTutorQueryParams{UserID: uuid.NullUUID{UUID: me(r), Valid: true},
		Question: in.Question, ResultIds: ids}); err != nil {
		h.fail(w, "tutor", err)
		return
	}
	msg := "Here is what our reviewed lessons and revision cards say."
	if len(out) == 0 {
		msg = "I could not find this in the reviewed lessons yet. Try other words, or ask your teacher."
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"message": msg, "results": out,
		"notice": "Answers come only from content checked by a subject expert. Nothing here is generated."})
}

// stripMarks removes the <b> tags ts_headline adds, so the client can show
// plain text safely.
func stripMarks(s string) string {
	return strings.NewReplacer("<b>", "", "</b>", "").Replace(s)
}
