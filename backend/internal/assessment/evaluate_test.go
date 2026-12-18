package assessment

import (
	"testing"

	"github.com/google/uuid"
)

func TestCheck(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	single := Key{Type: TypeSingle, Options: []uuid.UUID{a, b, c}, Correct: []uuid.UUID{b}}
	multi := Key{Type: TypeMulti, Options: []uuid.UUID{a, b, c}, Correct: []uuid.UUID{a, c}}
	nat := Key{Type: TypeNumeric, Min: 7.49, Max: 7.51}
	v := func(f float64) *float64 { return &f }
	cases := []struct {
		name    string
		k       Key
		in      AnswerInput
		correct bool
		invalid bool
	}{
		{"single right", single, AnswerInput{OptionIDs: []uuid.UUID{b}}, true, false},
		{"single wrong", single, AnswerInput{OptionIDs: []uuid.UUID{a}}, false, false},
		{"single two", single, AnswerInput{OptionIDs: []uuid.UUID{a, b}}, false, true},
		{"single none", single, AnswerInput{}, false, true},
		{"single foreign", single, AnswerInput{OptionIDs: []uuid.UUID{uuid.New()}}, false, true},
		{"multi exact", multi, AnswerInput{OptionIDs: []uuid.UUID{c, a}}, true, false},
		{"multi partial", multi, AnswerInput{OptionIDs: []uuid.UUID{a}}, false, false},
		{"multi extra", multi, AnswerInput{OptionIDs: []uuid.UUID{a, b, c}}, false, false},
		{"multi duplicate", multi, AnswerInput{OptionIDs: []uuid.UUID{a, a}}, false, true},
		{"nat in range", nat, AnswerInput{Value: v(7.5)}, true, false},
		{"nat edge", nat, AnswerInput{Value: v(7.51)}, true, false},
		{"nat out", nat, AnswerInput{Value: v(7.6)}, false, false},
		{"nat missing", nat, AnswerInput{}, false, true},
	}
	for _, tc := range cases {
		ok, msg := Check(tc.k, tc.in)
		if ok != tc.correct || (msg != "") != tc.invalid {
			t.Errorf("%s: correct=%v msg=%q", tc.name, ok, msg)
		}
	}
}

func TestMarks(t *testing.T) {
	rule := ScoringRule{TypeSingle: {NegativeFraction: 0.3333}}
	if m := Marks(Key{Type: TypeSingle}, rule, 2, true, false); m != -0.67 {
		t.Errorf("2-mark MCQ wrong = %v", m)
	}
	if m := Marks(Key{Type: TypeSingle}, rule, 1, true, false); m != -0.33 {
		t.Errorf("1-mark MCQ wrong = %v", m)
	}
	if m := Marks(Key{Type: TypeMulti}, rule, 2, true, false); m != 0 {
		t.Errorf("MSQ wrong = %v", m)
	}
	if m := Marks(Key{Type: TypeNumeric}, rule, 2, true, true); m != 2 {
		t.Errorf("NAT right = %v", m)
	}
	if m := Marks(Key{Type: TypeSingle}, rule, 2, false, false); m != 0 {
		t.Errorf("blank = %v", m)
	}
}
