package progress

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Handler serves the student's read-only game progress: XP history,
// badges, daily missions, topic stats and boss defeats. There are no
// endpoints to change any of these directly.
type Handler struct {
	pool    *pgxpool.Pool
	log     *slog.Logger
	tracker *Tracker
}

// NewHandler creates the progress module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger, t *Tracker) *Handler {
	if t == nil {
		t = New()
	}
	return &Handler{pool: pool, log: log, tracker: t}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Get("/me/xp", h.xp)
		r.Get("/me/badges", h.badges)
		r.Get("/me/missions", h.missions)
		r.Get("/me/stats", h.stats)
		r.Get("/me/bosses", h.bosses)
	})
}

func me(r *http.Request) uuid.UUID {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what+" failed", "err", err)
	httpx.InternalError(w)
}

// XPEntry is one line of the XP ledger.
type XPEntry struct {
	Rule      string    `json:"rule"`
	Amount    int32     `json:"amount"`
	Source    string    `json:"sourceType"`
	CreatedAt time.Time `json:"createdAt"`
}

func (h *Handler) xp(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).ListRecentXP(r.Context(), me(r))
	if err != nil {
		h.fail(w, "list xp", err)
		return
	}
	out := make([]XPEntry, 0, len(rows))
	for _, x := range rows {
		out = append(out, XPEntry{Rule: x.RuleCode, Amount: x.Amount, Source: x.SourceType, CreatedAt: x.CreatedAt})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

// BadgeView is a badge, earned or not.
type BadgeView struct {
	Code        string           `json:"code"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Earned      bool             `json:"earned"`
	AwardedAt   *time.Time       `json:"awardedAt"`
	Criteria    map[string]int32 `json:"criteria"`
}

func (h *Handler) badges(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).ListBadgeCatalogue(r.Context(), me(r))
	if err != nil {
		h.fail(w, "list badges", err)
		return
	}
	out := make([]BadgeView, 0, len(rows))
	for _, b := range rows {
		v := BadgeView{Code: b.Code, Name: b.Name, Description: b.Description, Earned: b.AwardedAt != nil, AwardedAt: b.AwardedAt}
		_ = json.Unmarshal(b.Criteria, &v.Criteria)
		out = append(out, v)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) missions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out []Mission
	var day time.Time
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		s, err := h.tracker.Peek(ctx, store.New(tx), me(r))
		if err != nil {
			return err
		}
		day = s.Today()
		out, err = s.Missions()
		return err
	})
	if err != nil {
		h.fail(w, "list missions", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"date": day.Format("2006-01-02"), "items": out})
}

// TopicStat is a student's stored performance on a topic (Days 39-41).
type TopicStat struct {
	TopicID       uuid.UUID  `json:"topicId"`
	Name          string     `json:"name"`
	Attempts      int32      `json:"attempts"`
	Correct       int32      `json:"correct"`
	Accuracy      float64    `json:"accuracy"`
	Mastery       float64    `json:"mastery"`
	AvgTimeRatio  float64    `json:"avgTimeRatio"`
	Rating        float64    `json:"rating"`
	LastPractised *time.Time `json:"lastPractisedAt"`
	MasteredAt    *time.Time `json:"masteredAt"`
	RevisionDue   *string    `json:"revisionDue"`
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := store.New(h.pool)
	slug := r.URL.Query().Get("subject")
	if slug == "" {
		httpx.ValidationError(w, map[string]string{"subject": "Choose a subject."})
		return
	}
	sub, err := q.GetSubjectBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "subject_not_found", "Subject not found.")
		return
	}
	if err != nil {
		h.fail(w, "stats", err)
		return
	}
	rows, err := q.ListTopicStats(ctx, store.ListTopicStatsParams{UserID: me(r), SubjectID: sub.ID})
	if err != nil {
		h.fail(w, "stats", err)
		return
	}
	out := make([]TopicStat, 0, len(rows))
	var attempts, correct int32
	for _, t := range rows {
		st := TopicStat{TopicID: t.TopicID, Name: t.Name, Attempts: t.Attempts, Correct: t.Correct, Mastery: t.Mastery,
			AvgTimeRatio: t.AvgTimeRatio, Rating: t.Rating, LastPractised: t.LastPractisedAt, MasteredAt: t.MasteredAt,
			RevisionDue: dateStr(t.RevisionDue)}
		if t.Attempts > 0 {
			st.Accuracy = float64(t.Correct) / float64(t.Attempts)
		}
		attempts += t.Attempts
		correct += t.Correct
		out = append(out, st)
	}
	var due []map[string]any
	revs, err := q.ListRevisionDue(ctx, store.ListRevisionDueParams{UserID: me(r),
		DueOn: pgtype.Date{Time: time.Now().UTC().Truncate(24 * time.Hour), Valid: true}})
	if err != nil {
		h.fail(w, "stats", err)
		return
	}
	for _, rv := range revs {
		due = append(due, map[string]any{"topicId": rv.TopicID, "name": rv.Name, "dueOn": dateStr(rv.DueOn), "mastery": rv.Mastery})
	}
	if due == nil {
		due = []map[string]any{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"topics": out, "attempts": attempts, "correct": correct, "revisionDue": due})
}

func (h *Handler) bosses(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).ListBossDefeats(r.Context(), me(r))
	if err != nil {
		h.fail(w, "list bosses", err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		out = append(out, map[string]any{"chapterId": b.ChapterID, "defeatedAt": b.DefeatedAt})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func dateStr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}
