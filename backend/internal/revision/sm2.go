package revision

import "math"

// Grades a student gives a revision card.
const (
	GradeAgain = "again"
	GradeHard  = "hard"
	GradeGood  = "good"
	GradeEasy  = "easy"
)

// Schedule is a card's spaced-repetition state.
type Schedule struct {
	Ease     float64
	Interval int // days
	Reps     int
	Lapses   int
}

// Next applies one review (a simple SM-2 variant, no AI involved):
// "again" resets the card to tomorrow and lowers its ease; otherwise the
// interval grows 1 → 3 → interval × ease, faster for "easy", slower for "hard".
func Next(s Schedule, grade string) Schedule {
	if s.Ease == 0 {
		s.Ease = 2.5
	}
	switch grade {
	case GradeAgain:
		s.Lapses++
		s.Reps = 0
		s.Interval = 1
		s.Ease -= 0.2
	case GradeHard:
		s.Reps++
		s.Interval = max(1, int(math.Round(float64(max(1, s.Interval))*1.2)))
		s.Ease -= 0.15
	default:
		s.Reps++
		switch s.Reps {
		case 1:
			s.Interval = 1
		case 2:
			s.Interval = 3
		default:
			s.Interval = int(math.Round(float64(s.Interval) * s.Ease))
		}
		if grade == GradeEasy {
			s.Interval = int(math.Round(float64(s.Interval)*1.3)) + 1
			s.Ease += 0.15
		}
	}
	s.Ease = math.Min(3, math.Max(1.3, math.Round(s.Ease*100)/100))
	s.Interval = min(s.Interval, 365)
	return s
}

// ValidGrade reports whether g is a known grade.
func ValidGrade(g string) bool {
	return g == GradeAgain || g == GradeHard || g == GradeGood || g == GradeEasy
}
