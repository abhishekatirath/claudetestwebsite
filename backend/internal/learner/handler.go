// Package learner serves the student's own profile and progress: the
// dashboard (Day 16), exam selection (Day 17) and education-level selection
// (Day 18). Students can change their study choices but never their XP,
// level, marks or mastery; those are read-only here.
package learner

import (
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

// Onboarding steps, in order.
const (
	StepExam  = "exam"
	StepLevel = "level"
	StepDone  = "done"
)

// Handler serves /me/profile and /me/progress.
type Handler struct {
	pool *pgxpool.Pool
	log  *slog.Logger
	now  func() time.Time
}

// NewHandler creates the learner module.
func NewHandler(pool *pgxpool.Pool, log *slog.Logger) *Handler {
	return &Handler{pool: pool, log: log, now: time.Now}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Get("/me/profile", h.getProfile)
		r.Patch("/me/profile", h.updateProfile)
		r.Get("/me/progress", h.getProgress)
	})
}

// Profile is the student's study setup.
type Profile struct {
	ExamID           *uuid.UUID `json:"examId"`
	EducationLevelID *uuid.UUID `json:"educationLevelId"`
	TrackID          *uuid.UUID `json:"trackId"`
	TargetExamDate   *string    `json:"targetExamDate"`
	DailyMinutes     *int32     `json:"dailyMinutes"`
	LeaderboardOptIn bool       `json:"leaderboardOptIn"`
	OnboardingStep   string     `json:"onboardingStep"`
}

func toProfile(p store.StudentProfile) Profile {
	out := Profile{ExamID: idPtr(p.ExamID), EducationLevelID: idPtr(p.EducationLevelID), TrackID: idPtr(p.TrackID),
		LeaderboardOptIn: p.LeaderboardOptIn, OnboardingStep: p.OnboardingStep}
	if p.TargetExamDate.Valid {
		s := p.TargetExamDate.Time.Format(time.DateOnly)
		out.TargetExamDate = &s
	}
	if p.DailyMinutes.Valid {
		out.DailyMinutes = &p.DailyMinutes.Int32
	}
	return out
}

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())
	prof, err := store.New(h.pool).GetStudentProfile(r.Context(), p.UserID)
	if err != nil {
		h.fail(w, "get profile", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProfile(prof))
}

type profileInput struct {
	ExamID           *uuid.UUID `json:"examId"`
	EducationLevelID *uuid.UUID `json:"educationLevelId"`
	TrackID          *uuid.UUID `json:"trackId"`
	TargetExamDate   *string    `json:"targetExamDate"`
	DailyMinutes     *int32     `json:"dailyMinutes" validate:"omitempty,min=5,max=600"`
	LeaderboardOptIn *bool      `json:"leaderboardOptIn"`
}

type fieldErr map[string]string

func (fieldErr) Error() string { return "invalid profile" }

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	var in profileInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	p, _ := auth.FromContext(r.Context())
	ctx := r.Context()
	var out store.StudentProfile
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := q.GetStudentProfile(ctx, p.UserID)
		if err != nil {
			return err
		}
		params := store.UpdateStudentProfileParams{UserID: p.UserID, LeaderboardOptIn: optBool(in.LeaderboardOptIn)}

		// Exam: must exist and be active. Changing exam clears level and track
		// unless valid new ones are sent in the same request.
		exam := cur.ExamID
		if in.ExamID != nil {
			e, err := q.GetExamByID(ctx, *in.ExamID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && !e.IsActive) {
				return fieldErr{"examId": "This exam is not available yet."}
			}
			if err != nil {
				return err
			}
			exam = uuid.NullUUID{UUID: e.ID, Valid: true}
			params.SetExam, params.ExamID = true, exam
			if !cur.ExamID.Valid || cur.ExamID.UUID != e.ID {
				params.SetLevel, params.SetTrack = true, true
			}
		}

		level := cur.EducationLevelID
		if params.SetLevel {
			level = uuid.NullUUID{}
		}
		if in.EducationLevelID != nil {
			if !exam.Valid {
				return fieldErr{"educationLevelId": "Choose an exam first."}
			}
			ok, err := q.ExamOffersLevel(ctx, store.ExamOffersLevelParams{ExamID: exam.UUID, EducationLevelID: *in.EducationLevelID})
			if err != nil {
				return err
			}
			if !ok {
				return fieldErr{"educationLevelId": "This level is not offered for the chosen exam."}
			}
			level = uuid.NullUUID{UUID: *in.EducationLevelID, Valid: true}
			params.SetLevel, params.EducationLevelID = true, level
		}

		if in.TrackID != nil {
			if !exam.Valid {
				return fieldErr{"trackId": "Choose an exam first."}
			}
			t, err := q.GetTrackByID(ctx, *in.TrackID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && (t.ExamID != exam.UUID || !t.IsActive)) {
				return fieldErr{"trackId": "This track is not part of the chosen exam."}
			}
			if err != nil {
				return err
			}
			params.SetTrack, params.TrackID = true, uuid.NullUUID{UUID: t.ID, Valid: true}
		}

		if in.TargetExamDate != nil {
			d, err := time.Parse(time.DateOnly, *in.TargetExamDate)
			today := h.now().UTC().Truncate(24 * time.Hour)
			if err != nil || d.Before(today) || d.After(today.AddDate(5, 0, 0)) {
				return fieldErr{"targetExamDate": "Give a future date (YYYY-MM-DD) within 5 years."}
			}
			params.TargetExamDate = pgtype.Date{Time: d, Valid: true}
		}
		if in.DailyMinutes != nil {
			params.DailyMinutes = pgtype.Int4{Int32: *in.DailyMinutes, Valid: true}
		}

		switch {
		case !exam.Valid:
			params.OnboardingStep = StepExam
		case !level.Valid:
			params.OnboardingStep = StepLevel
		default:
			params.OnboardingStep = StepDone
		}
		out, err = q.UpdateStudentProfile(ctx, params)
		return err
	})
	var fe fieldErr
	switch {
	case errors.As(err, &fe):
		httpx.ValidationError(w, fe)
	case err != nil:
		h.fail(w, "update profile", err)
	default:
		httpx.JSON(w, http.StatusOK, toProfile(out))
	}
}

// Progress is the dashboard summary. Values are computed by the server only.
type Progress struct {
	TotalXP        int32  `json:"totalXp"`
	Level          int32  `json:"level"`
	LevelTitle     string `json:"levelTitle"`
	LevelXP        int32  `json:"levelXp"`
	NextLevelXP    int32  `json:"nextLevelXp"`
	CurrentStreak  int32  `json:"currentStreak"`
	LongestStreak  int32  `json:"longestStreak"`
	TopicsMastered int32  `json:"topicsMastered"`
}

func (h *Handler) getProgress(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())
	g, err := store.New(h.pool).GetUserProgress(r.Context(), p.UserID)
	if err != nil {
		h.fail(w, "get progress", err)
		return
	}
	httpx.JSON(w, http.StatusOK, Progress{TotalXP: g.TotalXp, Level: g.Level, LevelTitle: g.Title, LevelXP: g.XpRequired,
		NextLevelXP: g.NextLevelXp, CurrentStreak: g.CurrentStreak, LongestStreak: g.LongestStreak, TopicsMastered: g.TopicsMastered})
}

func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what+" failed", "err", err)
	httpx.InternalError(w)
}

func idPtr(u uuid.NullUUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	return &u.UUID
}

func optBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}
