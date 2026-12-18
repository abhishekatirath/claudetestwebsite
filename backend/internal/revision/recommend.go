package revision

import (
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Signal is what we know about one topic for one student.
type Signal struct {
	TopicID       uuid.UUID
	TopicName     string
	ChapterID     uuid.UUID
	ChapterName   string
	Unlocked      bool
	Attempts      int
	Mastery       float64
	RevisionDue   *time.Time
	OpenMistakes  int
	UnreadLessons int
	Questions     int
}

// Recommendation is one suggested next step (Day 44).
type Recommendation struct {
	Kind      string    `json:"kind"` // mistakes, revise, weak, lesson, start
	TopicID   uuid.UUID `json:"topicId"`
	TopicName string    `json:"topicName"`
	Chapter   string    `json:"chapterName"`
	Reason    string    `json:"reason"`
	Mastery   float64   `json:"mastery"`
	score     float64
}

// Recommend ranks next steps: open mistakes first, then revision that is
// due, then weak topics (practised but under 60%), then unread lessons, then
// the first untouched topic. Only unlocked regions are suggested.
func Recommend(signals []Signal, today time.Time, limit int) []Recommendation {
	var out []Recommendation
	startAdded := false
	for _, s := range signals {
		if !s.Unlocked {
			continue
		}
		add := func(kind, reason string, score float64) {
			out = append(out, Recommendation{Kind: kind, TopicID: s.TopicID, TopicName: s.TopicName, Chapter: s.ChapterName,
				Reason: reason, Mastery: s.Mastery, score: score})
		}
		switch {
		case s.OpenMistakes > 0:
			add("mistakes", plural(s.OpenMistakes, "mistake", "mistakes")+" to defeat", 100+float64(s.OpenMistakes))
		case s.RevisionDue != nil && !s.RevisionDue.After(today) && s.Attempts > 0:
			days := int(today.Sub(*s.RevisionDue).Hours() / 24)
			add("revise", "Revision due", 80+float64(min(days, 15)))
		case s.Attempts >= 3 && s.Mastery < 0.6 && s.Questions > 0:
			add("weak", "Mastery is below 60%", 60+(0.6-s.Mastery)*20)
		case s.UnreadLessons > 0 && s.Attempts == 0:
			add("lesson", plural(s.UnreadLessons, "lesson", "lessons")+" to read", 40)
		case s.Attempts == 0 && s.Questions > 0 && !startAdded:
			startAdded = true
			add("start", "Not started yet", 30)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	if len(out) > limit {
		out = out[:limit]
	}
	if out == nil {
		out = []Recommendation{}
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
