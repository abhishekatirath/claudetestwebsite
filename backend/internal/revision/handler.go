// Package revision serves the Mistake Library (Day 42), revision cards for
// formulas, graphs and concepts with spaced repetition (Day 43) and
// recommendations for what to do next (Day 44).
//
// Revision cards are content: authors write them, the subject expert
// reviews them (Day 51 review queue), and students only see published ones.
package revision

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the revision endpoints.
type Handler struct {
	pool    *pgxpool.Pool
	log     *slog.Logger
	tracker *progress.Tracker
}

// NewHandler creates the revision module.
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
		r.Get("/me/mistakes", h.listMistakes)
		r.Get("/mistakes/{id}", h.getMistake)
		r.Patch("/mistakes/{id}", h.categoriseMistake)
		r.Get("/mistakes/{id}/next", h.followupQuestion)

		r.Get("/me/revision", h.dueCards)
		r.Post("/revision/cards/{id}/grade", h.gradeCard)
		r.Get("/me/recommendations", h.recommendations)
	})
	r.Route("/author/cards", func(r chi.Router) {
		r.Use(auth.RequireRole(auth.RoleAuthor, auth.RoleReviewer, auth.RoleAdmin))
		write := auth.RequireRole(auth.RoleAuthor, auth.RoleAdmin)
		r.Get("/", h.listCards)
		r.With(write).Post("/", h.createCard)
		r.Get("/{id}", h.getCard)
		r.With(write).Put("/{id}", h.updateCard)
		r.With(write).Post("/{id}/submit", h.submitCard)
	})
}

func me(r *http.Request) uuid.UUID {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	var ve validationErr
	var he *httpErr
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve)
	case errors.As(err, &he):
		httpx.Error(w, he.status, he.code, he.msg)
	default:
		h.log.Error(what+" failed", "err", err)
		httpx.InternalError(w)
	}
}

type validationErr map[string]string

func (v validationErr) Error() string { return "validation failed" }

type httpErr struct {
	status    int
	code, msg string
}

func (e *httpErr) Error() string { return e.code }

func pathID(w http.ResponseWriter, r *http.Request, code, msg string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, code, msg)
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) tx(ctx context.Context, fn func(q *store.Queries) error) error {
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error { return fn(store.New(tx)) })
}

// ---- Mistake Library (Day 42) ----

// Mistake is a Mistake Library entry.
type Mistake struct {
	ID                uuid.UUID  `json:"id"`
	QuestionID        uuid.UUID  `json:"questionId"`
	TopicID           *uuid.UUID `json:"topicId"`
	TopicName         string     `json:"topicName"`
	Category          string     `json:"category"`
	Status            string     `json:"status"`
	FollowupsRequired int16      `json:"followupsRequired"`
	FollowupsCorrect  int16      `json:"followupsCorrect"`
	Preview           string     `json:"preview"`
	CreatedAt         time.Time  `json:"createdAt"`
	DefeatedAt        *time.Time `json:"defeatedAt"`
}

// Categories a student can give a mistake.
var categories = map[string]bool{"conceptual": true, "calculation": true, "formula": true, "misreading": true,
	"time_management": true, "guessing": true, "forgotten": true, "uncategorised": true}

func (h *Handler) listMistakes(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	arg := store.ListMistakesParams{UserID: me(r)}
	if status != "" {
		if status != "open" && status != "reviewing" && status != "defeated" {
			httpx.ValidationError(w, map[string]string{"status": "Use open, reviewing or defeated."})
			return
		}
		arg.Status = pgtype.Text{String: status, Valid: true}
	}
	q := store.New(h.pool)
	rows, err := q.ListMistakes(r.Context(), arg)
	if err != nil {
		h.fail(w, "list mistakes", err)
		return
	}
	counts, err := q.MistakeCounts(r.Context(), me(r))
	if err != nil {
		h.fail(w, "list mistakes", err)
		return
	}
	out := make([]Mistake, 0, len(rows))
	for _, m := range rows {
		item := Mistake{ID: m.ID, QuestionID: m.QuestionID, TopicName: m.TopicName, Category: m.Category, Status: m.Status,
			FollowupsRequired: m.FollowupsRequired, FollowupsCorrect: m.FollowupsCorrect, Preview: preview(m.StemMd),
			CreatedAt: m.CreatedAt, DefeatedAt: m.DefeatedAt}
		if m.TopicID.Valid {
			item.TopicID = &m.TopicID.UUID
		}
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out, "open": counts.Open, "defeated": counts.Defeated})
}

// preview is the first line of a question without Markdown symbols.
func preview(md string) string {
	s := strings.NewReplacer("**", "", "*", "", "#", "", "`", "", "$", "").Replace(md)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 140 {
		s = string(r[:139]) + "…"
	}
	return s
}

// MistakeDetail shows the missed question with the student's answer and
// the explanation (they have already answered it, so it is safe to show).
type MistakeDetail struct {
	Mistake
	Question    content.StudentQuestion `json:"question"`
	YourAnswer  json.RawMessage         `json:"yourAnswer"`
	Explanation string                  `json:"explanationMd"`
	Correct     []uuid.UUID             `json:"correctOptionIds,omitempty"`
	NumericMin  *float64                `json:"numericMin,omitempty"`
	NumericMax  *float64                `json:"numericMax,omitempty"`
}

func (h *Handler) getMistake(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "mistake_not_found", "Mistake not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	var out MistakeDetail
	err := h.tx(ctx, func(q *store.Queries) error {
		m, err := q.GetMistakeForUser(ctx, store.GetMistakeForUserParams{ID: id, UserID: me(r)})
		if errors.Is(err, pgx.ErrNoRows) {
			return &httpErr{http.StatusNotFound, "mistake_not_found", "Mistake not found."}
		}
		if err != nil {
			return err
		}
		if err := q.MarkMistakeExplanationViewed(ctx, store.MarkMistakeExplanationViewedParams{ID: id, UserID: me(r)}); err != nil {
			return err
		}
		sq, err := content.LoadStudentQuestion(ctx, q, m.QuestionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &httpErr{http.StatusGone, "question_unpublished", "This question has been withdrawn for corrections."}
		}
		if err != nil {
			return err
		}
		out = MistakeDetail{Mistake: Mistake{ID: m.ID, QuestionID: m.QuestionID, Category: m.Category, Status: m.Status,
			FollowupsRequired: m.FollowupsRequired, FollowupsCorrect: m.FollowupsCorrect, CreatedAt: m.CreatedAt,
			DefeatedAt: m.DefeatedAt, Preview: preview(sq.StemMd)}, Question: sq}
		if m.Status == "open" {
			out.Status = "reviewing"
		}
		if m.TopicID.Valid {
			out.TopicID = &m.TopicID.UUID
		}
		resp, err := q.GetResponseByID(ctx, m.ResponseID)
		if err != nil {
			return err
		}
		out.YourAnswer = resp.Answer
		if ex, err := q.GetLatestExplanation(ctx, m.QuestionID); err == nil {
			out.Explanation = ex.BodyMd
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if sq.Type == "numeric" {
			na, err := q.GetNumericAnswer(ctx, m.QuestionID)
			if err != nil {
				return err
			}
			lo, _ := na.MinValue.Float64Value()
			hi, _ := na.MaxValue.Float64Value()
			out.NumericMin, out.NumericMax = &lo.Float64, &hi.Float64
		} else if out.Correct, err = q.ListCorrectOptionIDs(ctx, m.QuestionID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		h.fail(w, "get mistake", err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) categoriseMistake(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "mistake_not_found", "Mistake not found.")
	if !ok {
		return
	}
	var in struct {
		Category string `json:"category"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !categories[in.Category] {
		httpx.ValidationError(w, map[string]string{"category": "Choose one of the listed reasons."})
		return
	}
	m, err := store.New(h.pool).SetMistakeCategory(r.Context(), store.SetMistakeCategoryParams{ID: id, UserID: me(r), Category: in.Category})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "mistake_not_found", "Mistake not found.")
		return
	}
	if err != nil {
		h.fail(w, "categorise mistake", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": m.ID, "category": m.Category})
}

func (h *Handler) followupQuestion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "mistake_not_found", "Mistake not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	q := store.New(h.pool)
	m, err := q.GetMistakeForUser(ctx, store.GetMistakeForUserParams{ID: id, UserID: me(r)})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "mistake_not_found", "Mistake not found.")
		return
	}
	if err != nil {
		h.fail(w, "follow-up", err)
		return
	}
	if !m.TopicID.Valid {
		httpx.Error(w, http.StatusConflict, "no_followup", "There is no follow-up for this mistake.")
		return
	}
	ids, err := q.ListFollowupCandidates(ctx, store.ListFollowupCandidatesParams{TopicID: m.TopicID.UUID, QuestionID: m.QuestionID, UserID: me(r)})
	if err != nil {
		h.fail(w, "follow-up", err)
		return
	}
	// Alternate: the first follow-up is a similar question, the last one is
	// the missed question itself.
	pick := m.QuestionID
	if len(ids) > 0 && m.FollowupsCorrect+1 < m.FollowupsRequired {
		pick = ids[0]
	}
	sq, err := content.LoadStudentQuestion(ctx, q, pick)
	if err != nil {
		h.fail(w, "follow-up", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"question": sq, "topicId": m.TopicID.UUID, "mistakeId": m.ID,
		"followupsCorrect": m.FollowupsCorrect, "followupsRequired": m.FollowupsRequired})
}

// ---- revision cards (Day 43) ----

// Card is a revision card.
type Card struct {
	ID           uuid.UUID       `json:"id"`
	TopicID      uuid.UUID       `json:"topicId"`
	TopicName    string          `json:"topicName,omitempty"`
	Kind         string          `json:"kind"`
	Title        string          `json:"title"`
	FrontMd      string          `json:"frontMd"`
	BackMd       string          `json:"backMd"`
	Graph        json.RawMessage `json:"graph"`
	New          bool            `json:"new,omitempty"`
	ReviewStatus string          `json:"reviewStatus,omitempty"`
	Version      int32           `json:"version"`
}

func toCard(c store.RevisionCard, staff bool) Card {
	out := Card{ID: c.ID, TopicID: c.TopicID, Kind: c.Kind, Title: c.Title, FrontMd: c.FrontMd, BackMd: c.BackMd, Version: c.Version}
	if len(c.Graph) > 0 {
		out.Graph = c.Graph
	}
	if staff {
		out.ReviewStatus = string(c.ReviewStatus)
	}
	return out
}

func (h *Handler) dueCards(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	arg := store.ListDueCardsParams{UserID: me(r), Lim: 20}
	if t := r.URL.Query().Get("topicId"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			httpx.ValidationError(w, map[string]string{"topicId": "Unknown topic."})
			return
		}
		arg.TopicID = uuid.NullUUID{UUID: id, Valid: true}
	}
	var out []Card
	var due int32
	err := h.tx(ctx, func(q *store.Queries) error {
		s, err := h.tracker.Peek(ctx, q, me(r))
		if err != nil {
			return err
		}
		arg.Today = pgtype.Date{Time: s.Today(), Valid: true}
		rows, err := q.ListDueCards(ctx, arg)
		if err != nil {
			return err
		}
		for _, c := range rows {
			card := toCard(store.RevisionCard{ID: c.ID, TopicID: c.TopicID, Kind: c.Kind, Title: c.Title, FrontMd: c.FrontMd,
				BackMd: c.BackMd, Graph: c.Graph, Version: c.Version}, false)
			card.TopicName, card.New = c.TopicName, c.Reps == 0
			out = append(out, card)
		}
		due, err = q.CountDueCards(ctx, store.CountDueCardsParams{UserID: me(r), DueOn: arg.Today})
		return err
	})
	if err != nil {
		h.fail(w, "due cards", err)
		return
	}
	if out == nil {
		out = []Card{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out, "dueCount": due})
}

func (h *Handler) gradeCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "card_not_found", "Card not found.")
	if !ok {
		return
	}
	var in struct {
		Grade string `json:"grade"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !ValidGrade(in.Grade) {
		httpx.ValidationError(w, map[string]string{"grade": "Use again, hard, good or easy."})
		return
	}
	ctx := r.Context()
	var out struct {
		DueOn    string            `json:"dueOn"`
		Interval int               `json:"intervalDays"`
		Progress *progress.Outcome `json:"progress"`
	}
	err := h.tx(ctx, func(q *store.Queries) error {
		if _, err := q.GetPublishedCard(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return &httpErr{http.StatusNotFound, "card_not_found", "Card not found."}
		} else if err != nil {
			return err
		}
		st, err := q.GetCardState(ctx, store.GetCardStateParams{UserID: me(r), CardID: id})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		ease := 2.5
		if err == nil {
			f, _ := st.Ease.Float64Value()
			ease = f.Float64
		}
		next := Next(Schedule{Ease: ease, Interval: int(st.IntervalDays), Reps: int(st.Reps), Lapses: int(st.Lapses)}, in.Grade)
		s, err := h.tracker.Begin(ctx, q, me(r))
		if err != nil {
			return err
		}
		// Count the mission before saving the new schedule, so a first review
		// of the day still sees this card as available.
		if err := s.Event(progress.EventCard, 1); err != nil {
			return err
		}
		due := s.Today().AddDate(0, 0, next.Interval)
		var e pgtype.Numeric
		_ = e.Scan(strconv.FormatFloat(math.Round(next.Ease*100)/100, 'f', 2, 64))
		if err := q.UpsertCardState(ctx, store.UpsertCardStateParams{UserID: me(r), CardID: id, Ease: e,
			IntervalDays: int32(next.Interval), Reps: int32(next.Reps), Lapses: int32(next.Lapses),
			DueOn: pgtype.Date{Time: due, Valid: true}}); err != nil {
			return err
		}
		if err := s.XP("card_review", "card", id.String()+":"+s.Today().Format("2006-01-02"), 1, -1); err != nil {
			return err
		}
		out.DueOn, out.Interval = due.Format("2006-01-02"), next.Interval
		out.Progress, err = s.Finish()
		return err
	})
	if err != nil {
		h.fail(w, "grade card", err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// ---- recommendations (Day 44) ----

func (h *Handler) recommendations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := store.New(h.pool)
	slug := r.URL.Query().Get("subject")
	sub, err := q.GetSubjectBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "subject_not_found", "Subject not found.")
		return
	}
	if err != nil {
		h.fail(w, "recommendations", err)
		return
	}
	rows, err := q.ListTopicSignals(ctx, store.ListTopicSignalsParams{UserID: me(r), SubjectID: sub.ID})
	if err != nil {
		h.fail(w, "recommendations", err)
		return
	}
	unlocked := map[uuid.UUID]bool{}
	signals := make([]Signal, 0, len(rows))
	for _, t := range rows {
		open, seen := unlocked[t.ChapterID]
		if !seen {
			info, err := q.GetChapterUnlockInfo(ctx, store.GetChapterUnlockInfoParams{UserID: me(r), ChapterID: t.ChapterID})
			if err != nil {
				h.fail(w, "recommendations", err)
				return
			}
			open = info.HasPrev == 0 || info.PrevMastery >= info.Threshold
			unlocked[t.ChapterID] = open
		}
		s := Signal{TopicID: t.TopicID, TopicName: t.TopicName, ChapterID: t.ChapterID, ChapterName: t.ChapterName, Unlocked: open,
			Attempts: int(t.Attempts), Mastery: t.Mastery, OpenMistakes: int(t.OpenMistakes), UnreadLessons: int(t.UnreadLessons),
			Questions: int(t.Questions)}
		if t.RevisionDue.Valid {
			d := t.RevisionDue.Time
			s.RevisionDue = &d
		}
		signals = append(signals, s)
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	httpx.JSON(w, http.StatusOK, map[string]any{"items": Recommend(signals, today, 5)})
}

// ---- authoring revision cards ----

// CardInput is a revision card as an author writes it.
type CardInput struct {
	TopicID uuid.UUID       `json:"topicId"`
	Kind    string          `json:"kind"`
	Title   string          `json:"title"`
	FrontMd string          `json:"frontMd"`
	BackMd  string          `json:"backMd"`
	Graph   json.RawMessage `json:"graph"`
}

// Graph is the shape of a graph card's data.
type Graph struct {
	XLabel string `json:"xLabel"`
	YLabel string `json:"yLabel"`
	LogX   bool   `json:"logX"`
	Series []struct {
		Name   string       `json:"name"`
		Points [][2]float64 `json:"points"`
	} `json:"series"`
}

// Check returns field errors for a card.
func (in *CardInput) Check() validationErr {
	v := validationErr{}
	if in.TopicID == uuid.Nil {
		v["topicId"] = "Choose a topic."
	}
	switch in.Kind {
	case "formula", "graph", "concept", "definition":
	default:
		v["kind"] = "Choose formula, graph, concept or definition."
	}
	if t := strings.TrimSpace(in.Title); t == "" || len(t) > 200 {
		v["title"] = "Give the card a title (up to 200 characters)."
	}
	if strings.TrimSpace(in.FrontMd) == "" {
		v["frontMd"] = "Write the question side."
	}
	if strings.TrimSpace(in.BackMd) == "" {
		v["backMd"] = "Write the answer side."
	}
	if len(in.Graph) > 0 && string(in.Graph) != "null" {
		var g Graph
		if err := json.Unmarshal(in.Graph, &g); err != nil || len(g.Series) == 0 {
			v["graph"] = "The graph needs at least one series of points."
		} else {
			for _, s := range g.Series {
				if len(s.Points) < 2 || len(s.Points) > 500 {
					v["graph"] = "Each series needs 2 to 500 points."
				}
				for _, p := range s.Points {
					if g.LogX && p[0] <= 0 {
						v["graph"] = "With a log scale every x value must be above 0."
					}
				}
			}
		}
	} else {
		in.Graph = nil
		if in.Kind == "graph" {
			v["graph"] = "A graph card needs graph data."
		}
	}
	return v
}

func (h *Handler) listCards(w http.ResponseWriter, r *http.Request) {
	arg := store.ListCardsForStaffParams{}
	if s := r.URL.Query().Get("status"); s != "" {
		st := store.ReviewStatus(s)
		if !st.Valid() {
			httpx.ValidationError(w, map[string]string{"status": "Unknown status."})
			return
		}
		arg.Status = store.NullReviewStatus{ReviewStatus: st, Valid: true}
	}
	if t := r.URL.Query().Get("topicId"); t != "" {
		if id, err := uuid.Parse(t); err == nil {
			arg.TopicID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	rows, err := store.New(h.pool).ListCardsForStaff(r.Context(), arg)
	if err != nil {
		h.fail(w, "list cards", err)
		return
	}
	out := make([]Card, 0, len(rows))
	for _, c := range rows {
		out = append(out, toCard(c, true))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) getCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "card_not_found", "Card not found.")
	if !ok {
		return
	}
	c, err := store.New(h.pool).GetCard(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "card_not_found", "Card not found.")
		return
	}
	if err != nil {
		h.fail(w, "get card", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toCard(c, true))
}

func (h *Handler) createCard(w http.ResponseWriter, r *http.Request) {
	var in CardInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if v := in.Check(); len(v) > 0 {
		httpx.ValidationError(w, v)
		return
	}
	ctx := r.Context()
	p, _ := auth.FromContext(ctx)
	var out store.RevisionCard
	err := h.tx(ctx, func(q *store.Queries) error {
		src, err := q.GetDefaultSource(ctx)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		arg := store.CreateCardParams{TopicID: in.TopicID, Kind: in.Kind, Title: strings.TrimSpace(in.Title), FrontMd: in.FrontMd,
			BackMd: in.BackMd, Graph: in.Graph, AuthorID: uuid.NullUUID{UUID: p.UserID, Valid: true}}
		if err == nil {
			arg.SourceID = uuid.NullUUID{UUID: src.ID, Valid: true}
		}
		if out, err = q.CreateCard(ctx, arg); err != nil {
			return topicErr(err)
		}
		return q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{ActorID: uuid.NullUUID{UUID: p.UserID, Valid: true},
			Action: "card.create", Entity: "card", EntityID: pgtype.Text{String: out.ID.String(), Valid: true}})
	})
	if err != nil {
		h.fail(w, "create card", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toCard(out, true))
}

func (h *Handler) updateCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "card_not_found", "Card not found.")
	if !ok {
		return
	}
	var in CardInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if v := in.Check(); len(v) > 0 {
		httpx.ValidationError(w, v)
		return
	}
	ctx := r.Context()
	p, _ := auth.FromContext(ctx)
	var out store.RevisionCard
	err := h.tx(ctx, func(q *store.Queries) error {
		cur, err := q.GetCard(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return &httpErr{http.StatusNotFound, "card_not_found", "Card not found."}
		}
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		if out, err = q.UpdateCard(ctx, store.UpdateCardParams{ID: id, TopicID: in.TopicID, Kind: in.Kind, Title: strings.TrimSpace(in.Title),
			FrontMd: in.FrontMd, BackMd: in.BackMd, Graph: in.Graph}); err != nil {
			return topicErr(err)
		}
		return q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{ActorID: uuid.NullUUID{UUID: p.UserID, Valid: true},
			Action: "card.update", Entity: "card", EntityID: pgtype.Text{String: id.String(), Valid: true}})
	})
	if err != nil {
		h.fail(w, "update card", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toCard(out, true))
}

func (h *Handler) submitCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "card_not_found", "Card not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	p, _ := auth.FromContext(ctx)
	var out store.RevisionCard
	err := h.tx(ctx, func(q *store.Queries) error {
		cur, err := q.GetCard(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return &httpErr{http.StatusNotFound, "card_not_found", "Card not found."}
		}
		if err != nil {
			return err
		}
		if err := canEdit(p, cur.AuthorID, cur.ReviewStatus); err != nil {
			return err
		}
		if out, err = q.SetCardStatus(ctx, store.SetCardStatusParams{ID: id, ReviewStatus: store.ReviewStatusInReview}); err != nil {
			return err
		}
		return q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{ActorID: uuid.NullUUID{UUID: p.UserID, Valid: true},
			Action: "card.submit", Entity: "card", EntityID: pgtype.Text{String: id.String(), Valid: true}})
	})
	if err != nil {
		h.fail(w, "submit card", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toCard(out, true))
}

// canEdit: only the author or an admin, and only drafts or items sent back.
func canEdit(p auth.Principal, author uuid.NullUUID, status store.ReviewStatus) error {
	if !p.HasRole(auth.RoleAdmin) && (!author.Valid || author.UUID != p.UserID) {
		return &httpErr{http.StatusForbidden, "forbidden", "Only the author or an admin can change this."}
	}
	if status != store.ReviewStatusDraft && status != store.ReviewStatusChangesRequested {
		return &httpErr{http.StatusConflict, "not_editable", "This item is in review or published and cannot be edited now."}
	}
	return nil
}

func topicErr(err error) error {
	if strings.Contains(err.Error(), "revision_cards_topic_id_fkey") {
		return validationErr{"topicId": "Unknown topic."}
	}
	return err
}
