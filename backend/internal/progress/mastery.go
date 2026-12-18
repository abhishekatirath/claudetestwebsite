package progress

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// MasteryConfig is the active mastery_config settings (decision D-10).
type MasteryConfig struct {
	Weights struct {
		Recent  float64 `json:"recent_accuracy"`
		Overall float64 `json:"overall_accuracy"`
		Speed   float64 `json:"speed"`
	} `json:"weights"`
	RecentWindow        int     `json:"recent_window"`
	MasteredThreshold   float64 `json:"mastered_threshold"`
	MasteredMinAttempts int     `json:"mastered_min_attempts"`
	RevisionIntervals   []int   `json:"revision_intervals_days"`
}

// Answer is one evaluated answer on a topic.
type Answer struct {
	ResponseID  uuid.UUID
	QuestionID  uuid.UUID
	TopicID     uuid.UUID
	Correct     bool
	TimeSpentMs int
	ExpectedSec int
}

// Speed turns a time ratio (time taken / expected time) into 0..1: full
// marks up to the expected time, falling to 0 at twice the expected time.
func Speed(ratio float64) float64 {
	switch {
	case ratio <= 1:
		return 1
	case ratio >= 2:
		return 0
	default:
		return 2 - ratio
	}
}

// Score is the D-10 mastery formula. The weighted score is multiplied by a
// confidence factor min(1, attempts/recentWindow), so two lucky answers do
// not show a topic as mastered.
func Score(cfg MasteryConfig, recent []bool, attempts, correct int, timeRatio float64) float64 {
	if attempts == 0 {
		return 0
	}
	rc := 0
	for _, r := range recent {
		if r {
			rc++
		}
	}
	recentAcc := float64(rc) / float64(max(1, len(recent)))
	overall := float64(correct) / float64(attempts)
	raw := cfg.Weights.Recent*recentAcc + cfg.Weights.Overall*overall + cfg.Weights.Speed*Speed(timeRatio)
	window := max(1, cfg.RecentWindow)
	conf := math.Min(1, float64(attempts)/float64(window))
	return math.Round(raw*conf*1000) / 1000
}

// RevisionDays picks the next revision interval from the mastery score.
func RevisionDays(cfg MasteryConfig, mastery float64) int {
	iv := cfg.RevisionIntervals
	if len(iv) == 0 {
		iv = []int{1, 3, 7, 15, 30}
	}
	i := int(mastery * float64(len(iv)))
	return iv[min(max(i, 0), len(iv)-1)]
}

func (s *Session) masteryConfig() (MasteryConfig, error) {
	var cfg MasteryConfig
	row, err := s.q.GetActiveMasteryConfig(s.ctx)
	if err != nil {
		return cfg, err
	}
	return cfg, json.Unmarshal(row.Settings, &cfg)
}

// Record stores an evaluated answer: performance, mistakes, mastery, revision
// schedule and ratings (Days 39-41). It returns the new mastery.
func (s *Session) Record(a Answer) (float64, error) {
	cfg, err := s.masteryConfig()
	if err != nil {
		return 0, err
	}
	if !a.Correct && a.ResponseID != uuid.Nil {
		if err := s.q.InsertMistake(s.ctx, store.InsertMistakeParams{UserID: s.user, ResponseID: a.ResponseID,
			QuestionID: a.QuestionID, TopicID: uuid.NullUUID{UUID: a.TopicID, Valid: true}}); err != nil {
			return 0, err
		}
	}
	tm, err := s.q.LockTopicMastery(s.ctx, store.LockTopicMasteryParams{UserID: s.user, TopicID: a.TopicID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	attempts := int(tm.Attempts) + 1
	correct := int(tm.Correct)
	if a.Correct {
		correct++
	}
	recent := append(append([]bool{}, tm.RecentResults...), a.Correct)
	if w := max(1, cfg.RecentWindow); len(recent) > w {
		recent = recent[len(recent)-w:]
	}
	ratio := 1.0
	if a.ExpectedSec > 0 && a.TimeSpentMs > 0 {
		ratio = float64(a.TimeSpentMs) / 1000 / float64(a.ExpectedSec)
	}
	prevRatio := floatOf(tm.AvgTimeRatio)
	if tm.Attempts > 0 {
		ratio = (prevRatio*float64(tm.Attempts) + ratio) / float64(attempts)
	}
	ratio = math.Round(ratio*1000) / 1000
	mastery := Score(cfg, recent, attempts, correct, ratio)
	masteredAt := tm.MasteredAt
	newlyMastered := false
	if masteredAt == nil && mastery >= cfg.MasteredThreshold && attempts >= cfg.MasteredMinAttempts {
		now := s.t.Now()
		masteredAt = &now
		newlyMastered = true
	}
	if _, err := s.q.UpsertTopicMastery(s.ctx, store.UpsertTopicMasteryParams{UserID: s.user, TopicID: a.TopicID,
		Attempts: int32(attempts), Correct: int32(correct), RecentResults: recent,
		AvgTimeRatio: num(math.Min(ratio, 99)), MasteryScore: num(mastery), MasteredAt: masteredAt}); err != nil {
		return 0, err
	}
	days := RevisionDays(cfg, mastery)
	if !a.Correct {
		days = 1
	}
	if err := s.q.UpsertRevision(s.ctx, store.UpsertRevisionParams{UserID: s.user, TopicID: a.TopicID,
		IntervalDays: int32(days), DueOn: pgtype.Date{Time: s.today().AddDate(0, 0, days), Valid: true},
		LastResult: num(mastery)}); err != nil {
		return 0, err
	}
	if err := s.rate(a); err != nil {
		return 0, err
	}
	s.out.Mastery = &mastery
	if newlyMastered {
		s.out.TopicMaster = true
		if err := s.XP("topic_mastered", "topic", a.TopicID.String(), 1, -1); err != nil {
			return 0, err
		}
	}
	return mastery, nil
}

// IsMastered reports whether the student has mastered a topic.
func (s *Session) IsMastered(topic uuid.UUID) (bool, error) {
	tm, err := s.q.LockTopicMastery(s.ctx, store.LockTopicMasteryParams{UserID: s.user, TopicID: topic})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return tm.MasteredAt != nil, err
}

// XPBucket groups repeat answers so the same question pays XP at most once
// per cooldown window.
func XPBucket(question uuid.UUID, at time.Time, cooldownHours int) string {
	if cooldownHours <= 0 {
		cooldownHours = 72
	}
	return question.String() + ":" + strconv.FormatInt(at.Unix()/int64(cooldownHours*3600), 10)
}

func num(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', 3, 64))
	return n
}

func floatOf(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}
