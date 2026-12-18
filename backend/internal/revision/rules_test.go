package revision

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNextSchedule(t *testing.T) {
	s := Schedule{}
	s = Next(s, GradeGood)
	if s.Interval != 1 || s.Reps != 1 || s.Ease != 2.5 {
		t.Fatalf("first good: %+v", s)
	}
	s = Next(s, GradeGood)
	if s.Interval != 3 {
		t.Fatalf("second good: %+v", s)
	}
	s = Next(s, GradeGood)
	if s.Interval != 8 { // 3 × 2.5 rounded
		t.Fatalf("third good: %+v", s)
	}
	s = Next(s, GradeAgain)
	if s.Interval != 1 || s.Reps != 0 || s.Lapses != 1 || s.Ease != 2.3 {
		t.Fatalf("again: %+v", s)
	}
	e := Next(Schedule{}, GradeEasy)
	if e.Interval != 2 || e.Ease != 2.65 {
		t.Fatalf("easy: %+v", e)
	}
	low := Schedule{Ease: 1.3}
	for range 5 {
		low = Next(low, GradeAgain)
	}
	if low.Ease != 1.3 {
		t.Fatalf("ease floor: %+v", low)
	}
	if ValidGrade("perfect") || !ValidGrade(GradeHard) {
		t.Fatal("ValidGrade")
	}
}

func TestRecommendOrder(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)
	id := func() uuid.UUID { return uuid.New() }
	sig := []Signal{
		{TopicID: id(), TopicName: "untouched", Unlocked: true, Questions: 5},
		{TopicID: id(), TopicName: "weak", Unlocked: true, Attempts: 6, Mastery: 0.3, Questions: 5},
		{TopicID: id(), TopicName: "mistakes", Unlocked: true, Attempts: 2, OpenMistakes: 2, Questions: 5},
		{TopicID: id(), TopicName: "due", Unlocked: true, Attempts: 8, Mastery: 0.9, RevisionDue: &yesterday, Questions: 5},
		{TopicID: id(), TopicName: "locked", Unlocked: false, OpenMistakes: 9, Questions: 5},
		{TopicID: id(), TopicName: "lesson", Unlocked: true, UnreadLessons: 1},
	}
	got := Recommend(sig, today, 10)
	want := []string{"mistakes", "due", "weak", "lesson", "untouched"}
	if len(got) != len(want) {
		t.Fatalf("got %d items: %+v", len(got), got)
	}
	for i, w := range want {
		if got[i].TopicName != w {
			t.Fatalf("position %d: got %s, want %s (%+v)", i, got[i].TopicName, w, got)
		}
	}
	if len(Recommend(sig, today, 2)) != 2 {
		t.Fatal("limit ignored")
	}
}
