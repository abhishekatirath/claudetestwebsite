package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/progress"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// NextQuestion is the next practice question and why it was picked.
type NextQuestion struct {
	Question      *content.StudentQuestion `json:"question"`
	Reason        string                   `json:"reason"` // adaptive, review or none
	StudentRating float64                  `json:"studentRating"`
}

func (h *Handler) nextQuestion(w http.ResponseWriter, r *http.Request) {
	topic, ok := pathID(w, r, "topicId", "topic_not_found", "Topic not found.")
	if !ok {
		return
	}
	ctx := r.Context()
	me := user(r)
	var out NextQuestion
	err := h.tx(ctx, func(q *store.Queries) error {
		t, err := q.GetTopicInfo(ctx, topic)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("topic_not_found", "Topic not found.")
		}
		if err != nil {
			return err
		}
		if err := checkUnlocked(ctx, q, me, t.ChapterID); err != nil {
			return err
		}
		id, why, sr, found, err := h.tracker.NextQuestion(ctx, q, me, topic)
		if err != nil {
			return err
		}
		out = NextQuestion{Reason: "none", StudentRating: sr}
		if !found {
			return nil
		}
		sq, err := content.LoadStudentQuestion(ctx, q, id)
		if err != nil {
			return err
		}
		out.Question, out.Reason = &sq, why
		return nil
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "next question", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// PracticeAnswer is a submitted practice answer.
type PracticeAnswer struct {
	QuestionID  uuid.UUID   `json:"questionId" validate:"required"`
	TopicID     *uuid.UUID  `json:"topicId"`
	Answer      AnswerInput `json:"answer"`
	TimeSpentMs int         `json:"timeSpentMs" validate:"gte=0,lte=86400000"`
}

// AnswerResult is the feedback after a practice answer.
type AnswerResult struct {
	IsCorrect bool              `json:"isCorrect"`
	Reveal                      // correct answer and explanation
	Progress  *progress.Outcome `json:"progress"`
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) {
	var in PracticeAnswer
	if !httpx.Decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	me := user(r)
	var out AnswerResult
	err := h.tx(ctx, func(q *store.Queries) error {
		k, err := loadKey(ctx, q, in.QuestionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("question_not_found", "Question not found.")
		}
		if errors.Is(err, errNotAnswerable) {
			return &httpErr{http.StatusUnprocessableEntity, "question_type_unsupported", "This question type cannot be answered yet."}
		}
		if err != nil {
			return err
		}
		correct, msg := Check(k, in.Answer)
		if msg != "" {
			return validation(msg)
		}
		topic, err := practiceTopic(ctx, q, in)
		if err != nil {
			return err
		}
		if err := checkUnlocked(ctx, q, me, topic.ChapterID); err != nil {
			return err
		}
		ans, _ := json.Marshal(in.Answer)
		resp, err := q.InsertResponse(ctx, store.InsertResponseParams{UserID: me, QuestionID: in.QuestionID,
			QuestionVersion: k.Version, Answer: ans, IsCorrect: pgtype.Bool{Bool: correct, Valid: true},
			TimeSpentMs: pgtype.Int4{Int32: int32(in.TimeSpentMs), Valid: true}, Context: "practice"})
		if err != nil {
			return err
		}
		s, err := h.tracker.Begin(ctx, q, me)
		if err != nil {
			return err
		}
		mastered, err := s.IsMastered(topic.ID)
		if err != nil {
			return err
		}
		if _, err := s.Record(progress.Answer{ResponseID: resp.ID, QuestionID: in.QuestionID, TopicID: topic.ID,
			Correct: correct, TimeSpentMs: in.TimeSpentMs, ExpectedSec: int(topic.ExpectedTimeSec)}); err != nil {
			return err
		}
		if correct {
			mult := difficultyMult(k.Difficulty)
			if mastered {
				mult *= 0.5
			}
			if err := s.XP("correct_answer", "question", progress.XPBucket(in.QuestionID, h.now(), 72), mult, -1); err != nil {
				return err
			}
		}
		if err := s.Event(progress.EventAnswer, 1); err != nil {
			return err
		}
		if correct {
			if err := s.Event(progress.EventCorrect, 1); err != nil {
				return err
			}
		}
		res, err := s.Finish()
		if err != nil {
			return err
		}
		rv, err := reveal(ctx, q, in.QuestionID, k)
		if err != nil {
			return err
		}
		out = AnswerResult{IsCorrect: correct, Reveal: rv, Progress: res}
		return nil
	})
	if err != nil {
		if !writeErr(w, err) {
			h.fail(w, "practice answer", err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// difficultyMult is the correct_answer XP multiplier per difficulty (from
// the xp_rules seed: 0.6, 0.8, 1.0, 1.4, 1.8).
func difficultyMult(d int16) float64 {
	m := map[int16]float64{1: 0.6, 2: 0.8, 3: 1.0, 4: 1.4, 5: 1.8}
	if v, ok := m[d]; ok {
		return v
	}
	return 1
}

// practiceTopic is the topic the answer counts for: the given topic if the
// question belongs to it, otherwise the question's primary topic.
func practiceTopic(ctx context.Context, q *store.Queries, in PracticeAnswer) (store.GetTopicInfoRow, error) {
	topics, err := q.ListQuestionTopicIDs(ctx, in.QuestionID)
	if err != nil {
		return store.GetTopicInfoRow{}, err
	}
	if len(topics) == 0 {
		return store.GetTopicInfoRow{}, &httpErr{http.StatusUnprocessableEntity, "question_without_topic", "This question is not linked to a topic."}
	}
	id := topics[0]
	if pt, err := q.GetPrimaryTopic(ctx, in.QuestionID); err == nil {
		id = pt.TopicID
	}
	if in.TopicID != nil {
		found := false
		for _, t := range topics {
			if t == *in.TopicID {
				found = true
			}
		}
		if !found {
			return store.GetTopicInfoRow{}, validationField("topicId", "The question is not part of this topic.")
		}
		id = *in.TopicID
	}
	return q.GetTopicInfo(ctx, id)
}
