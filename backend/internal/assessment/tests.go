package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Test sizes and rules.
const (
	TopicTestSize     = 10
	BossTestSize      = 15
	BossPassFraction  = 0.6
	bossSecPerQ       = 120
	minTestSeconds    = 60
	deadlineGrace     = 5 * time.Second // network delay allowance for the last save
	statusInProgress  = "in_progress"
	statusSubmitted   = "submitted"
	statusExpired     = "expired" // submitted automatically when time ran out
	kindTopic         = "topic"
	kindBoss          = "boss"
	stateMarkedForRev = "marked"
)

// AttemptQuestion is one question of an attempt as the student sees it.
type AttemptQuestion struct {
	Number          int                     `json:"number"`
	Question        content.StudentQuestion `json:"question"`
	Marks           float64                 `json:"marks"`
	Answer          *AnswerInput            `json:"answer"`
	MarkedForReview bool                    `json:"markedForReview"`
}

// AttemptView is a test attempt (Day 27).
type AttemptView struct {
	ID           uuid.UUID         `json:"id"`
	Kind         string            `json:"kind"`
	Title        string            `json:"title"`
	Status       string            `json:"status"`
	StartedAt    time.Time         `json:"startedAt"`
	DeadlineAt   *time.Time        `json:"deadlineAt"`
	SubmittedAt  *time.Time        `json:"submittedAt"`
	ServerNow    time.Time         `json:"serverNow"`
	TopicID      *uuid.UUID        `json:"topicId"`
	ChapterID    *uuid.UUID        `json:"chapterId"`
	PassFraction *float64          `json:"passFraction"`
	Questions    []AttemptQuestion `json:"questions"`
}

type attemptState struct {
	Marked []uuid.UUID `json:"marked"`
}

func (h *Handler) startTopicTest(w http.ResponseWriter, r *http.Request) {
	topic, ok := pathID(w, r, "topicId", "topic_not_found", "Topic not found.")
	if !ok {
		return
	}
	h.startTest(w, r, func(ctx context.Context, q *store.Queries, me uuid.UUID) (*store.CreateTestParams, []pick, int, error) {
		t, err := q.GetTopicInfo(ctx, topic)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, 0, notFound("topic_not_found", "Topic not found.")
		}
		if err != nil {
			return nil, nil, 0, err
		}
		if err := checkUnlocked(ctx, q, me, t.ChapterID); err != nil {
			return nil, nil, 0, err
		}
		rows, err := q.ListTopicPublishedQuestions(ctx, topic)
		if err != nil {
			return nil, nil, 0, err
		}
		picks := make([]pick, 0, len(rows))
		for _, r := range rows {
			picks = append(picks, pick{r.ID, r.Marks})
		}
		subject, err := q.GetSubjectForChapter(ctx, t.ChapterID)
		if err != nil {
			return nil, nil, 0, err
		}
		return &store.CreateTestParams{Kind: kindTopic, Title: "Topic test: " + t.Name,
			SubjectID: nullID(subject), TopicID: nullID(topic), ChapterID: nullID(t.ChapterID)}, picks, int(t.ExpectedTimeSec), nil
	}, TopicTestSize)
}

func (h *Handler) startBoss(w http.ResponseWriter, r *http.Request) {
	chapter, ok := pathID(w, r, "chapterId", "chapter_not_found", "Region not found.")
	if !ok {
		return
	}
	h.startTest(w, r, func(ctx context.Context, q *store.Queries, me uuid.UUID) (*store.CreateTestParams, []pick, int, error) {
		c, err := q.GetChapter(ctx, chapter)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, 0, notFound("chapter_not_found", "Region not found.")
		}
		if err != nil {
			return nil, nil, 0, err
		}
		if err := checkUnlocked(ctx, q, me, chapter); err != nil {
			return nil, nil, 0, err
		}
		rows, err := q.ListChapterPublishedQuestions(ctx, chapter)
		if err != nil {
			return nil, nil, 0, err
		}
		picks := make([]pick, 0, len(rows))
		for _, r := range rows {
			picks = append(picks, pick{r.ID, r.Marks})
		}
		return &store.CreateTestParams{Kind: kindBoss, Title: "Boss challenge: " + c.Name,
			SubjectID: nullID(c.SubjectID), ChapterID: nullID(chapter), PassFraction: num(BossPassFraction)}, picks, bossSecPerQ, nil
	}, BossTestSize)
}

type pick struct {
	id    uuid.UUID
	marks float64
}

type testBuilder func(ctx context.Context, q *store.Queries, me uuid.UUID) (*store.CreateTestParams, []pick, int, error)

// startTest resumes the student's open attempt of this kind, or builds a new
// personal test from published questions and starts the clock.
func (h *Handler) startTest(w http.ResponseWriter, r *http.Request, build testBuilder, size int) {
	ctx := r.Context()
	me := user(r)
	var out AttemptView
	status := http.StatusOK
	err := h.tx(ctx, func(q *store.Queries) error {
		params, picks, secPerQ, err := build(ctx, q, me)
		if err != nil {
			return err
		}
		open, err := q.FindOpenAttempt(ctx, store.FindOpenAttemptParams{UserID: me, Kind: params.Kind, TopicID: params.TopicID, ChapterID: params.ChapterID})
		if err == nil {
			if open.DeadlineAt == nil || h.now().Before(*open.DeadlineAt) {
				out, err = h.view(ctx, q, open.ID, me)
				return err
			}
			a, err := q.GetAttemptWithTest(ctx, open.ID)
			if err != nil {
				return err
			}
			if _, err := h.finish(ctx, q, a, statusExpired); err != nil {
				return err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if len(picks) == 0 {
			return &httpErr{http.StatusConflict, "no_questions", "There are no published questions here yet."}
		}
		rand.Shuffle(len(picks), func(i, j int) { picks[i], picks[j] = picks[j], picks[i] })
		picks = picks[:min(size, len(picks))]
		if p, err := q.GetProfileTimeZone(ctx, me); err == nil && p.ExamID.Valid {
			params.ExamID = p.ExamID
			if rule, err := q.GetScoringRuleForExam(ctx, p.ExamID); err == nil {
				params.ScoringRuleID = nullID(rule.ID)
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		dur := max(minTestSeconds, secPerQ*len(picks))
		params.DurationSec = pgtype.Int4{Int32: int32(dur), Valid: true}
		params.CreatedFor = nullID(me)
		t, err := q.CreateTest(ctx, *params)
		if err != nil {
			return err
		}
		for i, p := range picks {
			if err := q.AddTestQuestion(ctx, store.AddTestQuestionParams{TestID: t.ID, QuestionID: p.id, Marks: num(p.marks), SortOrder: int32(i + 1)}); err != nil {
				return err
			}
		}
		deadline := h.now().Add(time.Duration(dur) * time.Second)
		a, err := q.CreateAttempt(ctx, store.CreateAttemptParams{UserID: me, TestID: t.ID, DeadlineAt: &deadline})
		if err != nil {
			return err
		}
		status = http.StatusCreated
		out, err = h.view(ctx, q, a.ID, me)
		return err
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "start test", err)
		}
		return
	}
	httpx.JSON(w, status, out)
}

// loadAttempt returns the attempt if it belongs to the student. Time-up
// attempts are submitted automatically.
func (h *Handler) loadAttempt(ctx context.Context, q *store.Queries, id, me uuid.UUID) (store.GetAttemptWithTestRow, *progress.Outcome, error) {
	a, err := q.GetAttemptWithTest(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && a.UserID != me) {
		return a, nil, notFound("attempt_not_found", "Test attempt not found.")
	}
	if err != nil {
		return a, nil, err
	}
	if a.Status == statusInProgress && a.DeadlineAt != nil && h.now().After(a.DeadlineAt.Add(deadlineGrace)) {
		res, err := h.finish(ctx, q, a, statusExpired)
		if err != nil {
			return a, nil, err
		}
		a, err = q.GetAttemptWithTest(ctx, id)
		return a, res, err
	}
	return a, nil, nil
}

func (h *Handler) view(ctx context.Context, q *store.Queries, id, me uuid.UUID) (AttemptView, error) {
	a, _, err := h.loadAttempt(ctx, q, id, me)
	if err != nil {
		return AttemptView{}, err
	}
	var st attemptState
	_ = json.Unmarshal(a.State, &st)
	tqs, err := q.ListTestQuestions(ctx, a.TestID)
	if err != nil {
		return AttemptView{}, err
	}
	saved, err := savedAnswers(ctx, q, a.ID)
	if err != nil {
		return AttemptView{}, err
	}
	out := AttemptView{ID: a.ID, Kind: a.Kind, Title: a.Title, Status: a.Status, StartedAt: a.StartedAt,
		DeadlineAt: a.DeadlineAt, SubmittedAt: a.SubmittedAt, ServerNow: h.now(), TopicID: idPtr(a.TopicID),
		ChapterID: idPtr(a.ChapterID), PassFraction: numPtr(a.PassFraction), Questions: make([]AttemptQuestion, 0, len(tqs))}
	for i, tq := range tqs {
		sq, err := content.LoadStudentQuestion(ctx, q, tq.QuestionID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // unpublished since the test was built
		}
		if err != nil {
			return out, err
		}
		aq := AttemptQuestion{Number: i + 1, Question: sq, Marks: tq.Marks, MarkedForReview: slices.Contains(st.Marked, tq.QuestionID)}
		if r, ok := saved[tq.QuestionID]; ok {
			aq.Answer = r.answer
		}
		out.Questions = append(out.Questions, aq)
	}
	return out, nil
}

type savedAnswer struct {
	resp   store.Response
	answer *AnswerInput
}

func savedAnswers(ctx context.Context, q *store.Queries, attempt uuid.UUID) (map[uuid.UUID]savedAnswer, error) {
	rows, err := q.ListAttemptResponses(ctx, nullID(attempt))
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]savedAnswer, len(rows))
	for _, r := range rows {
		var a AnswerInput
		if err := json.Unmarshal(r.Answer, &a); err != nil {
			return nil, err
		}
		out[r.QuestionID] = savedAnswer{resp: r, answer: &a}
	}
	return out, nil
}

func (h *Handler) getAttempt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id", "attempt_not_found", "Test attempt not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	var out AttemptView
	err := h.tx(ctx, func(q *store.Queries) error {
		var err error
		out, err = h.view(ctx, q, id, user(r))
		return err
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "get attempt", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// SaveAnswer autosaves one answer of an attempt. A null answer clears it.
type SaveAnswer struct {
	Answer          *AnswerInput `json:"answer"`
	MarkedForReview bool         `json:"markedForReview"`
	TimeSpentMs     int          `json:"timeSpentMs" validate:"gte=0,lte=86400000"`
}

func (h *Handler) saveAnswer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id", "attempt_not_found", "Test attempt not found.")
	if !ok {
		return
	}
	qid, ok := pathID(w, r, "questionId", "question_not_found", "Question not found.")
	if !ok {
		return
	}
	var in SaveAnswer
	if !httpx.Decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	me := user(r)
	err := h.tx(ctx, func(q *store.Queries) error {
		a, _, err := h.loadAttempt(ctx, q, id, me)
		if err != nil {
			return err
		}
		if a.Status != statusInProgress {
			return &httpErr{http.StatusConflict, "attempt_closed", "This test has already been submitted."}
		}
		tqs, err := q.ListTestQuestions(ctx, a.TestID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(tqs, func(t store.ListTestQuestionsRow) bool { return t.QuestionID == qid }) {
			return notFound("question_not_found", "That question is not part of this test.")
		}
		if in.Answer == nil {
			if err := q.DeleteAttemptResponse(ctx, store.DeleteAttemptResponseParams{AttemptID: nullID(id), QuestionID: qid}); err != nil {
				return err
			}
		} else {
			k, err := loadKey(ctx, q, qid)
			if err != nil {
				return err
			}
			if _, msg := Check(k, *in.Answer); msg != "" {
				return validation(msg)
			}
			b, _ := json.Marshal(in.Answer)
			if _, err := q.SaveAttemptResponse(ctx, store.SaveAttemptResponseParams{AttemptID: nullID(id), UserID: me, QuestionID: qid,
				QuestionVersion: k.Version, Answer: b, TimeSpentMs: pgtype.Int4{Int32: int32(in.TimeSpentMs), Valid: true}}); err != nil {
				return err
			}
		}
		var st attemptState
		_ = json.Unmarshal(a.State, &st)
		st.Marked = slices.DeleteFunc(st.Marked, func(x uuid.UUID) bool { return x == qid })
		if in.MarkedForReview {
			st.Marked = append(st.Marked, qid)
		}
		b, _ := json.Marshal(st)
		return q.UpdateAttemptState(ctx, store.UpdateAttemptStateParams{ID: id, State: b})
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "save answer", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"saved": true, "serverNow": h.now()})
}

// finish scores an attempt with the exam's scoring rule and applies
// progress: mastery, ratings, XP, boss defeats, missions and badges.
func (h *Handler) finish(ctx context.Context, q *store.Queries, a store.GetAttemptWithTestRow, status string) (*progress.Outcome, error) {
	rule := ScoringRule{}
	if a.ScoringRuleID.Valid {
		sr, err := q.GetScoringRule(ctx, a.ScoringRuleID.UUID)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(sr.Rules, &rule); err != nil {
			return nil, err
		}
	}
	tqs, err := q.ListTestQuestions(ctx, a.TestID)
	if err != nil {
		return nil, err
	}
	saved, err := savedAnswers(ctx, q, a.ID)
	if err != nil {
		return nil, err
	}
	var score, maxScore float64
	var answers []progress.Answer
	for _, tq := range tqs {
		maxScore += tq.Marks
		sa, answered := saved[tq.QuestionID]
		if !answered {
			continue
		}
		k, err := loadKey(ctx, q, tq.QuestionID)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errNotAnswerable) {
			continue
		}
		if err != nil {
			return nil, err
		}
		correct, _ := Check(k, *sa.answer)
		m := Marks(k, rule, tq.Marks, true, correct)
		score += m
		if err := q.SetResponseResult(ctx, store.SetResponseResultParams{ID: sa.resp.ID,
			IsCorrect: pgtype.Bool{Bool: correct, Valid: true}, MarksAwarded: num(m)}); err != nil {
			return nil, err
		}
		topic, err := answerTopic(ctx, q, tq.QuestionID, a.TopicID)
		if err != nil {
			return nil, err
		}
		answers = append(answers, progress.Answer{ResponseID: sa.resp.ID, QuestionID: tq.QuestionID, TopicID: topic.ID,
			Correct: correct, TimeSpentMs: int(sa.resp.TimeSpentMs.Int32), ExpectedSec: int(topic.ExpectedTimeSec)})
	}
	score = math.Round(score*100) / 100
	if _, err := q.FinishAttempt(ctx, store.FinishAttemptParams{ID: a.ID, Status: status, Score: num(score), MaxScore: num(maxScore)}); err != nil {
		return nil, err
	}
	s, err := h.tracker.Begin(ctx, q, a.UserID)
	if err != nil {
		return nil, err
	}
	for _, ans := range answers {
		if _, err := s.Record(ans); err != nil {
			return nil, err
		}
	}
	frac := 0.0
	if maxScore > 0 {
		frac = math.Max(0, score) / maxScore
	}
	if err := s.XP("test_submitted", "attempt", a.ID.String(), frac, -1); err != nil {
		return nil, err
	}
	if a.Kind == kindBoss && a.ChapterID.Valid && frac >= passFraction(a.PassFraction) {
		n, err := q.RecordBossDefeat(ctx, store.RecordBossDefeatParams{UserID: a.UserID, ChapterID: a.ChapterID.UUID, AttemptID: a.ID})
		if err != nil {
			return nil, err
		}
		if n > 0 {
			if err := s.XP("boss_defeated", "chapter", a.ChapterID.UUID.String(), 1, -1); err != nil {
				return nil, err
			}
		}
	}
	if err := s.Event(progress.EventTest, 1); err != nil {
		return nil, err
	}
	return s.Finish()
}

func passFraction(n pgtype.Numeric) float64 {
	if p := numPtr(n); p != nil {
		return *p
	}
	return BossPassFraction
}

// answerTopic is the test's topic when it has one, else the question's
// primary topic.
func answerTopic(ctx context.Context, q *store.Queries, question uuid.UUID, testTopic uuid.NullUUID) (store.GetTopicInfoRow, error) {
	if testTopic.Valid {
		return q.GetTopicInfo(ctx, testTopic.UUID)
	}
	pt, err := q.GetPrimaryTopic(ctx, question)
	if err != nil {
		return store.GetTopicInfoRow{}, err
	}
	return q.GetTopicInfo(ctx, pt.TopicID)
}

// ResultQuestion is one question in the result review (Day 29).
type ResultQuestion struct {
	AttemptQuestion
	IsCorrect    *bool   `json:"isCorrect"` // nil when not answered
	MarksAwarded float64 `json:"marksAwarded"`
	Reveal
}

// Result is a submitted attempt's score and review.
type Result struct {
	AttemptID   uuid.UUID         `json:"attemptId"`
	Title       string            `json:"title"`
	Kind        string            `json:"kind"`
	Status      string            `json:"status"`
	Score       float64           `json:"score"`
	MaxScore    float64           `json:"maxScore"`
	Correct     int               `json:"correct"`
	Wrong       int               `json:"wrong"`
	Unanswered  int               `json:"unanswered"`
	TimeTakenS  int               `json:"timeTakenSec"`
	Passed      *bool             `json:"passed"` // boss challenges only
	ChapterID   *uuid.UUID        `json:"chapterId"`
	TopicID     *uuid.UUID        `json:"topicId"`
	Questions   []ResultQuestion  `json:"questions"`
	Progress    *progress.Outcome `json:"progress,omitempty"`
	SubmittedAt *time.Time        `json:"submittedAt"`
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	h.resultOrSubmit(w, r, true)
}

func (h *Handler) result(w http.ResponseWriter, r *http.Request) {
	h.resultOrSubmit(w, r, false)
}

func (h *Handler) resultOrSubmit(w http.ResponseWriter, r *http.Request, submit bool) {
	id, ok := pathID(w, r, "id", "attempt_not_found", "Test attempt not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	me := user(r)
	var out Result
	err := h.tx(ctx, func(q *store.Queries) error {
		a, outcome, err := h.loadAttempt(ctx, q, id, me)
		if err != nil {
			return err
		}
		if a.Status == statusInProgress {
			if !submit {
				return &httpErr{http.StatusConflict, "attempt_in_progress", "Submit the test to see your result."}
			}
			if outcome, err = h.finish(ctx, q, a, statusSubmitted); err != nil {
				return err
			}
		} else if submit && outcome == nil {
			return &httpErr{http.StatusConflict, "attempt_closed", "This test has already been submitted."}
		}
		out, err = h.buildResult(ctx, q, id, me)
		out.Progress = outcome
		return err
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "test result", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) buildResult(ctx context.Context, q *store.Queries, id, me uuid.UUID) (Result, error) {
	v, err := h.view(ctx, q, id, me)
	if err != nil {
		return Result{}, err
	}
	a, err := q.GetAttemptWithTest(ctx, id)
	if err != nil {
		return Result{}, err
	}
	saved, err := savedAnswers(ctx, q, id)
	if err != nil {
		return Result{}, err
	}
	out := Result{AttemptID: id, Title: a.Title, Kind: a.Kind, Status: a.Status, Score: deref(numPtr(a.Score)),
		MaxScore: deref(numPtr(a.MaxScore)), ChapterID: v.ChapterID, TopicID: v.TopicID, SubmittedAt: a.SubmittedAt,
		Questions: make([]ResultQuestion, 0, len(v.Questions))}
	if a.SubmittedAt != nil {
		out.TimeTakenS = int(a.SubmittedAt.Sub(a.StartedAt).Seconds())
	}
	if a.Kind == kindBoss {
		passed := out.MaxScore > 0 && math.Max(0, out.Score)/out.MaxScore >= passFraction(a.PassFraction)
		out.Passed = &passed
	}
	for _, aq := range v.Questions {
		k, err := loadKey(ctx, q, aq.Question.ID)
		if err != nil {
			return out, err
		}
		rv, err := reveal(ctx, q, aq.Question.ID, k)
		if err != nil {
			return out, err
		}
		rq := ResultQuestion{AttemptQuestion: aq, Reveal: rv}
		if sa, ok := saved[aq.Question.ID]; ok && sa.resp.IsCorrect.Valid {
			c := sa.resp.IsCorrect.Bool
			rq.IsCorrect = &c
			rq.MarksAwarded = deref(numPtr(sa.resp.MarksAwarded))
			if c {
				out.Correct++
			} else {
				out.Wrong++
			}
		} else {
			out.Unanswered++
		}
		out.Questions = append(out.Questions, rq)
	}
	return out, nil
}

// ---- small helpers ----

func nullID(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }

func idPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	return &n.UUID
}

func num(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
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

func deref(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
