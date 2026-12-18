package progress

import (
	"context"
	"errors"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Elo-style ratings (Day 41). A student has a rating per topic, starting at
// 1000; a question has one rating, starting from its author-set difficulty
// (1 -> 700 ... 5 -> 1300). No AI service is involved.
const (
	StartRating      = 1000.0
	TargetSuccess    = 0.7 // pick questions the student should get right ~70% of the time
	studentKNew      = 48.0
	studentK         = 32.0
	questionK        = 16.0
	newStudentWindow = 10
	retryAfter       = time.Hour
)

// Expected is the chance a student rated sr answers a question rated qr.
func Expected(sr, qr float64) float64 {
	return 1 / (1 + math.Pow(10, (qr-sr)/400))
}

// Update returns new student and question ratings after one answer.
func Update(sr, qr float64, studentAnswers int, correct bool) (float64, float64) {
	e := Expected(sr, qr)
	res := 0.0
	if correct {
		res = 1
	}
	k := studentK
	if studentAnswers < newStudentWindow {
		k = studentKNew
	}
	return sr + k*(res-e), qr - questionK*(res-e)
}

func (s *Session) rate(a Answer) error {
	st, err := s.q.LockStudentTopicRating(s.ctx, store.LockStudentTopicRatingParams{UserID: s.user, TopicID: a.TopicID})
	if errors.Is(err, pgx.ErrNoRows) {
		st = store.StudentTopicRating{Rating: StartRating}
	} else if err != nil {
		return err
	}
	qr, err := s.q.GetQuestionRating(s.ctx, a.QuestionID)
	if err != nil {
		return err
	}
	ns, nq := Update(st.Rating, qr.Rating, int(st.Answers), a.Correct)
	if err := s.q.UpsertStudentTopicRating(s.ctx, store.UpsertStudentTopicRatingParams{UserID: s.user, TopicID: a.TopicID,
		Rating: math.Round(ns*10) / 10, Answers: st.Answers + 1}); err != nil {
		return err
	}
	return s.q.SetQuestionRating(s.ctx, store.SetQuestionRatingParams{ID: a.QuestionID, Rating: pgtype.Float8{Float64: math.Round(nq*10) / 10, Valid: true}})
}

// Candidate is a question that could be shown next.
type Candidate struct {
	ID            uuid.UUID
	Rating        float64
	LastAnswered  time.Time // zero if never
	LastCorrect   bool
	TimesAnswered int
}

// Pick chooses the next practice question and says why:
//  1. "review": a question the student got wrong, last seen over an hour ago;
//  2. "adaptive": the question whose expected success is closest to 70%,
//     preferring ones seen fewer times.
func Pick(cands []Candidate, studentRating float64, now time.Time) (uuid.UUID, string, bool) {
	if len(cands) == 0 {
		return uuid.Nil, "", false
	}
	var review []Candidate
	for _, c := range cands {
		if c.TimesAnswered > 0 && !c.LastCorrect && now.Sub(c.LastAnswered) >= retryAfter {
			review = append(review, c)
		}
	}
	if len(review) > 0 {
		sort.SliceStable(review, func(i, j int) bool { return review[i].LastAnswered.Before(review[j].LastAnswered) })
		return review[0].ID, "review", true
	}
	best := cands[0]
	bestGap := math.Inf(1)
	for _, c := range cands {
		gap := math.Abs(Expected(studentRating, c.Rating) - TargetSuccess)
		// Seen questions count as further from the target, so fresh ones come first.
		gap += 0.05 * float64(c.TimesAnswered)
		if gap < bestGap-1e-9 {
			best, bestGap = c, gap
		}
	}
	return best.ID, "adaptive", true
}

// NextQuestion picks the next practice question for a topic.
func (t *Tracker) NextQuestion(ctx context.Context, q *store.Queries, user, topic uuid.UUID) (uuid.UUID, string, float64, bool, error) {
	rows, err := q.ListPracticeCandidates(ctx, store.ListPracticeCandidatesParams{UserID: user, TopicID: topic})
	if err != nil {
		return uuid.Nil, "", 0, false, err
	}
	sr := StartRating
	if st, err := q.LockStudentTopicRating(ctx, store.LockStudentTopicRatingParams{UserID: user, TopicID: topic}); err == nil {
		sr = st.Rating
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", 0, false, err
	}
	cands := make([]Candidate, 0, len(rows))
	for _, r := range rows {
		c := Candidate{ID: r.ID, Rating: r.Rating, LastCorrect: r.LastCorrect, TimesAnswered: int(r.TimesAnswered)}
		if r.TimesAnswered > 0 {
			c.LastAnswered = r.LastAnsweredAt
		}
		cands = append(cands, c)
	}
	id, why, ok := Pick(cands, sr, t.Now())
	return id, why, sr, ok, nil
}
