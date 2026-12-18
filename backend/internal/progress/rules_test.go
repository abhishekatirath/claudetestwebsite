package progress

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
)

func cfg() MasteryConfig {
	var c MasteryConfig
	c.Weights.Recent, c.Weights.Overall, c.Weights.Speed = 0.6, 0.25, 0.15
	c.RecentWindow, c.MasteredThreshold, c.MasteredMinAttempts = 10, 0.8, 15
	c.RevisionIntervals = []int{1, 3, 7, 15, 30}
	return c
}

func TestSpeed(t *testing.T) {
	for ratio, want := range map[float64]float64{0.5: 1, 1: 1, 1.5: 0.5, 2: 0, 3: 0} {
		if got := Speed(ratio); math.Abs(got-want) > 1e-9 {
			t.Errorf("Speed(%v) = %v, want %v", ratio, got, want)
		}
	}
}

func TestScore(t *testing.T) {
	all := []bool{true, true, true, true, true, true, true, true, true, true}
	if got := Score(cfg(), all, 10, 10, 1); got != 1 {
		t.Errorf("perfect = %v", got)
	}
	// Two lucky answers are scaled down by the confidence factor.
	if got := Score(cfg(), []bool{true, true}, 2, 2, 1); got != 0.2 {
		t.Errorf("two answers = %v, want 0.2", got)
	}
	// Half right, slow.
	half := []bool{true, false, true, false, true, false, true, false, true, false}
	if got := Score(cfg(), half, 20, 10, 2); got != 0.425 {
		t.Errorf("half = %v, want 0.425", got)
	}
	if Score(cfg(), nil, 0, 0, 1) != 0 {
		t.Error("no attempts should be 0")
	}
}

func TestRevisionDays(t *testing.T) {
	for m, want := range map[float64]int{0: 1, 0.3: 3, 0.5: 7, 0.7: 15, 0.95: 30, 1: 30} {
		if got := RevisionDays(cfg(), m); got != want {
			t.Errorf("RevisionDays(%v) = %d, want %d", m, got, want)
		}
	}
}

func TestElo(t *testing.T) {
	if e := Expected(1000, 1000); e != 0.5 {
		t.Fatalf("equal ratings = %v", e)
	}
	s, q := Update(1000, 1000, 0, true)
	if s != 1024 || q != 992 {
		t.Fatalf("new student correct: %v %v", s, q)
	}
	s, _ = Update(1000, 1000, 20, false)
	if s != 984 {
		t.Fatalf("experienced student wrong: %v", s)
	}
}

func TestPick(t *testing.T) {
	now := time.Now()
	easy, mid, hard := uuid.New(), uuid.New(), uuid.New()
	cands := []Candidate{{ID: easy, Rating: 700}, {ID: mid, Rating: 850}, {ID: hard, Rating: 1300}}
	// Student at 1000: 850 gives ~70% expected success.
	if id, why, _ := Pick(cands, 1000, now); id != mid || why != "adaptive" {
		t.Fatalf("pick = %v %s", id, why)
	}
	// A stronger student gets the hard one.
	if id, _, _ := Pick(cands, 1450, now); id != hard {
		t.Fatal("strong student should get the hard question")
	}
	// A question missed over an hour ago comes back first.
	cands[2].TimesAnswered, cands[2].LastAnswered = 1, now.Add(-2*time.Hour)
	if id, why, _ := Pick(cands, 1000, now); id != hard || why != "review" {
		t.Fatalf("review pick = %v %s", id, why)
	}
	if _, _, ok := Pick(nil, 1000, now); ok {
		t.Fatal("empty pool")
	}
}
