// Package progress turns learning events into progress: XP and levels
// (Day 31), badges (Day 32), streaks and daily missions (Day 36), stored
// performance and mistakes (Day 39), topic mastery (Day 40) and adaptive
// difficulty ratings (Day 41).
//
// Everything here runs on the server inside the same database transaction
// as the event that caused it. Students can never set XP, levels, mastery or
// ratings themselves.
package progress

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
	_ "time/tzdata" // time zones work on every OS, including Windows

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Tracker applies progress rules. Now can be replaced in tests.
type Tracker struct {
	Now func() time.Time
}

// New returns a Tracker using the real clock.
func New() *Tracker { return &Tracker{Now: time.Now} }

// Badge is an awarded badge.
type Badge struct {
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	AwardedAt   time.Time `json:"awardedAt"`
}

// Outcome collects what an event earned, to show the student.
type Outcome struct {
	XP                int      `json:"xpAwarded"`
	TotalXP           int32    `json:"totalXp"`
	Level             int32    `json:"level"`
	LevelUp           bool     `json:"levelUp"`
	NewBadges         []Badge  `json:"newBadges"`
	MissionsCompleted []string `json:"missionsCompleted"`
	Streak            int32    `json:"streak"`
	// Topic results for answers.
	Mastery     *float64 `json:"mastery,omitempty"`
	TopicMaster bool     `json:"topicMastered,omitempty"`
}

// Session is one event being processed for one user inside a transaction.
type Session struct {
	t     *Tracker
	q     *store.Queries
	ctx   context.Context
	user  uuid.UUID
	loc   *time.Location
	now   time.Time
	out   *Outcome
	level int32
}

// Begin starts processing events for a user. Call Finish at the end.
func (t *Tracker) Begin(ctx context.Context, q *store.Queries, user uuid.UUID) (*Session, error) {
	if err := q.EnsureUserProgress(ctx, user); err != nil {
		return nil, err
	}
	up, err := q.LockUserProgress(ctx, user)
	if err != nil {
		return nil, err
	}
	loc, err := location(ctx, q, user)
	if err != nil {
		return nil, err
	}
	s := &Session{t: t, q: q, ctx: ctx, user: user, loc: loc, now: t.Now().In(loc),
		out:   &Outcome{NewBadges: []Badge{}, MissionsCompleted: []string{}, TotalXP: up.TotalXp, Level: up.Level, Streak: up.CurrentStreak},
		level: up.Level}
	return s, s.activity(up)
}

// Peek opens a read-mostly session that does not count as study activity
// (no streak change). It can still create today's missions.
func (t *Tracker) Peek(ctx context.Context, q *store.Queries, user uuid.UUID) (*Session, error) {
	loc, err := location(ctx, q, user)
	if err != nil {
		return nil, err
	}
	return &Session{t: t, q: q, ctx: ctx, user: user, loc: loc, now: t.Now().In(loc),
		out: &Outcome{NewBadges: []Badge{}, MissionsCompleted: []string{}}}, nil
}

func location(ctx context.Context, q *store.Queries, user uuid.UUID) (*time.Location, error) {
	p, err := q.GetProfileTimeZone(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.UTC, nil
	}
	if err != nil {
		return nil, err
	}
	if l, err := time.LoadLocation(p.TimeZone); err == nil {
		return l, nil
	}
	return time.UTC, nil
}

// Today is the student's local date.
func (s *Session) Today() time.Time { return s.today() }

// Outcome returns what has been earned so far.
func (s *Session) Outcome() *Outcome { return s.out }

func (s *Session) today() time.Time {
	y, m, d := s.now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// activity updates the daily streak once per local day.
func (s *Session) activity(up store.UserProgress) error {
	today := s.today()
	if up.LastActiveDate.Valid && up.LastActiveDate.Time.Equal(today) {
		return nil
	}
	if err := s.q.RecordActivityDay(s.ctx, store.RecordActivityDayParams{UserID: s.user, Day: pgtype.Date{Time: today, Valid: true}}); err != nil {
		return err
	}
	streak := int32(1)
	if up.LastActiveDate.Valid && up.LastActiveDate.Time.Equal(today.AddDate(0, 0, -1)) {
		streak = up.CurrentStreak + 1
	}
	s.out.Streak = streak
	return s.q.SetStreak(s.ctx, store.SetStreakParams{UserID: s.user, CurrentStreak: streak, LastActiveDate: pgtype.Date{Time: today, Valid: true}})
}

// XP awards XP for a rule once per (sourceType, sourceID). The amount is the
// rule's base (or override when >= 0) times mult, limited by the daily cap.
func (s *Session) XP(rule, sourceType, sourceID string, mult float64, override int) error {
	r, err := s.q.GetXPRule(s.ctx, rule)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // rule switched off
	}
	if err != nil {
		return err
	}
	base := float64(r.BaseXp)
	if override >= 0 {
		base = float64(override)
	}
	amount := int(math.Round(base * mult))
	if r.DailyCap.Valid {
		dayStart := s.today().Add(-offset(s.now))
		used, err := s.q.SumXPSince(s.ctx, store.SumXPSinceParams{UserID: s.user, RuleCode: rule, CreatedAt: dayStart})
		if err != nil {
			return err
		}
		amount = min(amount, int(r.DailyCap.Int32-used))
	}
	if amount <= 0 {
		return nil
	}
	n, err := s.q.InsertXP(s.ctx, store.InsertXPParams{UserID: s.user, RuleCode: rule, Amount: int32(amount), SourceType: sourceType, SourceID: sourceID})
	if err != nil || n == 0 {
		return err
	}
	up, err := s.q.AddXPToProgress(s.ctx, store.AddXPToProgressParams{UserID: s.user, Amount: int32(amount)})
	if err != nil {
		return err
	}
	s.out.XP += amount
	s.out.TotalXP = up.TotalXp
	s.out.Level = up.Level
	s.out.LevelUp = up.Level > s.level
	return nil
}

// offset is the local time zone's offset, to turn a local midnight into UTC.
func offset(t time.Time) time.Duration {
	_, off := t.Zone()
	return time.Duration(off) * time.Second
}

// Finish checks badges and returns the outcome.
func (s *Session) Finish() (*Outcome, error) {
	stats, err := s.q.GetBadgeStats(s.ctx, s.user)
	if err != nil {
		return nil, err
	}
	have := map[string]int32{
		"responses": stats.Responses, "correct": stats.Correct, "lessons": stats.Lessons, "tests": stats.Tests,
		"mastered": stats.Mastered, "bosses": stats.Bosses, "streak": stats.Streak, "level": stats.Level,
	}
	badges, err := s.q.ListActiveBadges(s.ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range badges {
		var crit map[string]int32
		if err := json.Unmarshal(b.Criteria, &crit); err != nil {
			return nil, fmt.Errorf("badge %s criteria: %w", b.Code, err)
		}
		ok := len(crit) > 0
		for k, v := range crit {
			if have[k] < v {
				ok = false
			}
		}
		if !ok {
			continue
		}
		n, err := s.q.AwardBadge(s.ctx, store.AwardBadgeParams{UserID: s.user, BadgeCode: b.Code})
		if err != nil {
			return nil, err
		}
		if n > 0 {
			s.out.NewBadges = append(s.out.NewBadges, Badge{Code: b.Code, Name: b.Name, Description: b.Description, AwardedAt: s.t.Now()})
		}
	}
	return s.out, nil
}
