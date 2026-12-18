package assessment

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Question types that can be answered.
const (
	TypeSingle  = "mcq_single"
	TypeMulti   = "mcq_multi"
	TypeNumeric = "numeric"
)

// AnswerInput is a student's answer: option ids for MCQ/MSQ, a value for
// numerical answer type (NAT) questions.
type AnswerInput struct {
	OptionIDs []uuid.UUID `json:"optionIds,omitempty"`
	Value     *float64    `json:"value,omitempty"`
}

// Key is a question's answer key. It is loaded only on the server and
// revealed to the student only after they answer (or the test is submitted).
type Key struct {
	Type       string
	Version    int32
	Difficulty int16
	Marks      float64
	Options    []uuid.UUID // all option ids
	Correct    []uuid.UUID
	Min, Max   float64
	Units      *string
}

// Reveal is the answer shown after answering.
type Reveal struct {
	CorrectOptionIDs []uuid.UUID `json:"correctOptionIds,omitempty"`
	NumericMin       *float64    `json:"numericMin,omitempty"`
	NumericMax       *float64    `json:"numericMax,omitempty"`
	Units            *string     `json:"units,omitempty"`
	ExplanationMd    string      `json:"explanationMd"`
}

var errNotAnswerable = errors.New("question type cannot be answered here")

// loadKey reads the answer key of a published question.
func loadKey(ctx context.Context, q *store.Queries, id uuid.UUID) (Key, error) {
	info, err := q.GetQuestionKeyInfo(ctx, id)
	if err != nil {
		return Key{}, err
	}
	k := Key{Type: info.TypeCode, Version: info.Version, Difficulty: info.Difficulty, Marks: info.Marks}
	switch k.Type {
	case TypeSingle, TypeMulti:
		if k.Options, err = q.ListOptionIDs(ctx, id); err != nil {
			return k, err
		}
		k.Correct, err = q.ListCorrectOptionIDs(ctx, id)
		return k, err
	case TypeNumeric:
		na, err := q.GetNumericAnswer(ctx, id)
		if err != nil {
			return k, err
		}
		lo, _ := na.MinValue.Float64Value()
		hi, _ := na.MaxValue.Float64Value()
		k.Min, k.Max = lo.Float64, hi.Float64
		if na.Units.Valid {
			k.Units = &na.Units.String
		}
		return k, nil
	default:
		return k, errNotAnswerable
	}
}

// Check validates an answer against the key. It returns whether it is
// correct, or a message when the answer is not valid for the question.
//
//   - Single-answer MCQ: exactly one option; correct if it is the right one.
//   - Multiple-answer MCQ (MSQ): one or more options; correct only if the
//     set matches exactly (no partial marks, as in GATE).
//   - Numerical: a number; correct if it lies in the key's [min, max] range.
func Check(k Key, a AnswerInput) (bool, string) {
	switch k.Type {
	case TypeSingle, TypeMulti:
		if a.Value != nil {
			return false, "Choose an option instead of typing a number."
		}
		if len(a.OptionIDs) == 0 {
			return false, "Choose an option."
		}
		if k.Type == TypeSingle && len(a.OptionIDs) != 1 {
			return false, "Choose exactly one option."
		}
		valid := map[uuid.UUID]bool{}
		for _, id := range k.Options {
			valid[id] = true
		}
		chosen := map[uuid.UUID]bool{}
		for _, id := range a.OptionIDs {
			if !valid[id] {
				return false, "That option is not part of this question."
			}
			if chosen[id] {
				return false, "Each option can be chosen once."
			}
			chosen[id] = true
		}
		if len(chosen) != len(k.Correct) {
			return false, ""
		}
		for _, id := range k.Correct {
			if !chosen[id] {
				return false, ""
			}
		}
		return true, ""
	case TypeNumeric:
		if len(a.OptionIDs) > 0 || a.Value == nil {
			return false, "Enter a number."
		}
		v := *a.Value
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, "Enter a number."
		}
		const eps = 1e-9
		return v >= k.Min-eps && v <= k.Max+eps, ""
	}
	return false, "This question type cannot be answered yet."
}

// reveal builds the answer and explanation shown after answering.
func reveal(ctx context.Context, q *store.Queries, id uuid.UUID, k Key) (Reveal, error) {
	r := Reveal{}
	switch k.Type {
	case TypeNumeric:
		lo, hi := k.Min, k.Max
		r.NumericMin, r.NumericMax, r.Units = &lo, &hi, k.Units
	default:
		r.CorrectOptionIDs = k.Correct
	}
	ex, err := q.GetLatestExplanation(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return r, err
	}
	r.ExplanationMd = ex.BodyMd
	return r, nil
}

// Marks for one question under a scoring rule. Unanswered scores 0.
func Marks(k Key, rule ScoringRule, marks float64, answered, correct bool) float64 {
	switch {
	case !answered:
		return 0
	case correct:
		return marks
	default:
		return -math.Round(marks*rule.negative(k.Type)*100) / 100
	}
}

// ScoringRule is a scoring_rules.rules document.
type ScoringRule map[string]struct {
	NegativeFraction float64 `json:"negative_fraction"`
}

func (r ScoringRule) negative(t string) float64 { return r[t].NegativeFraction }
