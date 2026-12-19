package progress

import (
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Mission events (Day 36).
const (
	EventAnswer  = "answer"
	EventCorrect = "correct"
	EventLesson  = "lesson"
	EventTest    = "test"
	// Day 88 events.
	EventCard      = "card"      // a revision card was graded
	EventMistake   = "mistake"   // a mistake was defeated
	EventInterview = "interview" // an Interview Hall question was practised
)

// Available reports whether a mission with this event and target can be
// finished today, given what the student can do (Day 88). Core events are
// always available; the others need cards, open mistakes or interview
// questions to exist.
func Available(event string, target int, a store.MissionAvailabilityRow) bool {
	switch event {
	case EventCard:
		return int(a.Cards) >= target
	case EventMistake:
		return int(a.Mistakes) >= target
	case EventInterview:
		return a.Interviews > 0
	}
	return true
}

// Mission is a daily mission as shown to the student.
type Mission struct {
	Code      string `json:"code"`
	Title     string `json:"title"`
	Target    int    `json:"target"`
	Progress  int    `json:"progress"`
	XPReward  int32  `json:"xpReward"`
	Completed bool   `json:"completed"`
}

type missionParams struct {
	Event string `json:"event"`
	Count int    `json:"count"`
}

type counter struct {
	Count int `json:"count"`
}

// todayDate is the student's local date as a database date.
func (s *Session) todayDate() pgtype.Date { return pgtype.Date{Time: s.today(), Valid: true} }

// ensureMissions creates today's missions from the active templates.
func (s *Session) ensureMissions() ([]store.ListUserMissionsRow, error) {
	arg := store.ListUserMissionsParams{UserID: s.user, ForDate: s.todayDate()}
	rows, err := s.q.ListUserMissions(s.ctx, arg)
	if err != nil || len(rows) > 0 {
		return rows, err
	}
	tpls, err := s.q.ListMissionTemplates(s.ctx)
	if err != nil {
		return nil, err
	}
	avail, err := s.q.MissionAvailability(s.ctx, store.MissionAvailabilityParams{UserID: s.user, Today: s.todayDate()})
	if err != nil {
		return nil, err
	}
	for _, t := range tpls {
		var p missionParams
		if err := json.Unmarshal(t.Params, &p); err != nil {
			return nil, fmt.Errorf("mission %s params: %w", t.Code, err)
		}
		if !Available(p.Event, max(1, p.Count), avail) {
			continue
		}
		target, _ := json.Marshal(counter{Count: max(1, p.Count)})
		if err := s.q.InsertUserMission(s.ctx, store.InsertUserMissionParams{
			UserID: s.user, TemplateCode: t.Code, ForDate: s.todayDate(), Target: target,
		}); err != nil {
			return nil, err
		}
	}
	return s.q.ListUserMissions(s.ctx, arg)
}

// Missions returns today's missions, creating them if needed.
func (s *Session) Missions() ([]Mission, error) {
	rows, err := s.ensureMissions()
	if err != nil {
		return nil, err
	}
	out := make([]Mission, 0, len(rows))
	for _, r := range rows {
		out = append(out, toMission(r))
	}
	return out, nil
}

func toMission(r store.ListUserMissionsRow) Mission {
	var t, p counter
	_ = json.Unmarshal(r.Target, &t)
	_ = json.Unmarshal(r.Progress, &p)
	return Mission{Code: r.TemplateCode, Title: r.Title, Target: t.Count, Progress: min(p.Count, t.Count),
		XPReward: r.XpReward, Completed: r.Status == "completed"}
}

// Event counts an event towards today's missions and awards mission XP.
func (s *Session) Event(event string, n int) error {
	rows, err := s.ensureMissions()
	if err != nil {
		return err
	}
	allDone := true
	for _, r := range rows {
		var p missionParams
		_ = json.Unmarshal(r.Params, &p)
		if r.Status != "active" || p.Event != event {
			if r.Status != "completed" {
				allDone = false
			}
			continue
		}
		var t, cur counter
		_ = json.Unmarshal(r.Target, &t)
		_ = json.Unmarshal(r.Progress, &cur)
		cur.Count += n
		done := cur.Count >= t.Count
		b, _ := json.Marshal(cur)
		if _, err := s.q.UpdateMissionProgress(s.ctx, store.UpdateMissionProgressParams{ID: r.ID, Progress: b, Done: done}); err != nil {
			return err
		}
		if !done {
			allDone = false
			continue
		}
		s.out.MissionsCompleted = append(s.out.MissionsCompleted, r.Title)
		if err := s.XP("mission_complete", "mission", r.ID.String(), 1, int(r.XpReward)); err != nil {
			return err
		}
	}
	if allDone && len(s.out.MissionsCompleted) > 0 {
		return s.XP("all_missions_bonus", "missions_day", s.today().Format("2006-01-02"), 1, -1)
	}
	return nil
}
