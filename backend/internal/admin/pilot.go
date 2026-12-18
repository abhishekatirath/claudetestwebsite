package admin

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// ---- feature switches (Day 72) ----

// Settings admins may change. All are on/off switches.
var knownSettings = map[string]string{
	"tutor_enabled":        "Show the study helper (search of reviewed lessons and cards). No AI model is called.",
	"leaderboards_enabled": "Show weekly leaderboards to students who have not opted out.",
}

func (h *Handler) listSettings(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).ListAppSettings(r.Context())
	if err != nil {
		h.fail(w, "settings", err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, s := range rows {
		out = append(out, map[string]any{"key": s.Key, "value": json.RawMessage(s.Value), "description": knownSettings[s.Key],
			"updatedAt": s.UpdatedAt})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) setSetting(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if _, ok := knownSettings[key]; !ok {
		httpx.Error(w, http.StatusNotFound, "not_found", "Unknown setting.")
		return
	}
	var in struct {
		Value bool `json:"value"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	b, _ := json.Marshal(in.Value)
	err := h.tx(r.Context(), func(q *store.Queries) error {
		if _, err := q.SetAppSetting(r.Context(), store.SetAppSettingParams{Key: key, Value: b, UpdatedBy: nullUUID(me(r))}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "setting.update", "setting", key, in)
	})
	if err != nil {
		h.fail(w, "set setting", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"key": key, "value": in.Value})
}

// ---- invite codes (Day 60) ----

var codeRe = regexp.MustCompile(`^[A-Z0-9-]{6,32}$`)

// newCode makes an easy-to-type code without 0/O or 1/I.
func newCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return "EQ-" + string(b[:4]) + "-" + string(b[4:])
}

func inviteOut(c store.InviteCode) map[string]any {
	return map[string]any{"code": c.Code, "note": c.Note, "maxUses": c.MaxUses, "uses": c.Uses, "expiresAt": c.ExpiresAt,
		"disabled": c.Disabled, "createdAt": c.CreatedAt}
}

func (h *Handler) listInvites(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).ListInviteCodes(r.Context())
	if err != nil {
		h.fail(w, "invites", err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		out = append(out, inviteOut(c))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) createInvite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code      string     `json:"code"`
		Note      string     `json:"note"`
		MaxUses   int32      `json:"maxUses"`
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	if in.Code == "" {
		in.Code = newCode()
	}
	if in.MaxUses == 0 {
		in.MaxUses = 1
	}
	errs := map[string]string{}
	if !codeRe.MatchString(in.Code) {
		errs["code"] = "Use 6-32 capital letters, digits or dashes."
	}
	if in.MaxUses < 1 || in.MaxUses > 1000 {
		errs["maxUses"] = "Use 1 to 1000."
	}
	if in.ExpiresAt != nil && in.ExpiresAt.Before(h.now()) {
		errs["expiresAt"] = "Pick a time in the future."
	}
	if len(in.Note) > 200 {
		errs["note"] = "Keep the note under 200 characters."
	}
	if len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.InviteCode
	err := h.tx(r.Context(), func(q *store.Queries) error {
		var err error
		if out, err = q.CreateInviteCode(r.Context(), store.CreateInviteCodeParams{Code: in.Code, Note: in.Note, MaxUses: in.MaxUses,
			ExpiresAt: in.ExpiresAt, CreatedBy: nullUUID(me(r))}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "invite.create", "invite", in.Code, nil)
	})
	if err != nil {
		h.fail(w, "create invite", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, inviteOut(out))
}

func (h *Handler) updateInvite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Disabled bool `json:"disabled"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	code := chi.URLParam(r, "code")
	var out store.InviteCode
	err := h.tx(r.Context(), func(q *store.Queries) error {
		var err error
		if out, err = q.SetInviteDisabled(r.Context(), store.SetInviteDisabledParams{Code: code, Disabled: in.Disabled}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "invite.update", "invite", code, in)
	})
	if err != nil {
		h.fail(w, "update invite", err)
		return
	}
	httpx.JSON(w, http.StatusOK, inviteOut(out))
}

// ---- pilot analytics (Days 61-75) ----

// analytics returns counts only, never per-student answers, for the pilot
// review: the sign-up funnel, active and returning students, missions,
// mistakes and XP balance.
func (h *Handler) analytics(w http.ResponseWriter, r *http.Request) {
	days := queryInt(r, "days", 7, 1, 90)
	ctx := r.Context()
	q := store.New(h.pool)
	today := day(h.now())
	since := today.AddDate(0, 0, -(days - 1))
	sinceDate := pgtype.Date{Time: since, Valid: true}
	out := map[string]any{"days": days, "since": since.Format("2006-01-02")}
	var err error
	step := func(key string, fn func() (any, error)) {
		if err != nil {
			return
		}
		var v any
		if v, err = fn(); err == nil {
			out[key] = v
		}
	}
	step("funnel", func() (any, error) { return q.PilotFunnel(ctx) })
	step("activeToday", func() (any, error) { return q.ActiveUsersSince(ctx, pgtype.Date{Time: today, Valid: true}) })
	step("activeInWindow", func() (any, error) { return q.ActiveUsersSince(ctx, sinceDate) })
	step("returningInWindow", func() (any, error) { return q.ReturningUsers(ctx, sinceDate) })
	step("missions", func() (any, error) { return q.MissionStats(ctx, sinceDate) })
	step("mistakes", func() (any, error) { return q.MistakeStats(ctx, since) })
	step("mistakeCategories", func() (any, error) { return q.MistakeCategoryStats(ctx, since) })
	step("xpByRule", func() (any, error) { return q.XPBalance(ctx, since) })
	step("levels", func() (any, error) { return q.LevelSpread(ctx) })
	if err != nil {
		h.fail(w, "analytics", err)
		return
	}
	httpx.JSON(w, http.StatusOK, jsonKeys(out))
}

// jsonKeys re-encodes sqlc rows (which have no json tags) with camelCase keys.
func jsonKeys(v any) any {
	b, _ := json.Marshal(v)
	var generic any
	_ = json.Unmarshal(b, &generic)
	return camel(generic)
}

func camel(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			if k != "" {
				k = strings.ToLower(k[:1]) + k[1:]
			}
			out[k] = camel(x)
		}
		return out
	case []any:
		for i := range t {
			t[i] = camel(t[i])
		}
		return t
	}
	return v
}

func (h *Handler) questionQuality(w http.ResponseWriter, r *http.Request) {
	rows, err := store.New(h.pool).QuestionQuality(r.Context())
	if err != nil {
		h.fail(w, "question quality", err)
		return
	}
	type entry struct {
		store.QuestionQualityRow
		Flag string `json:"flag"`
	}
	out := make([]entry, 0, len(rows))
	for _, x := range rows {
		e := entry{QuestionQualityRow: x}
		switch {
		case x.OpenReports > 0:
			e.Flag = "reported"
		case x.Answers >= 20 && x.Accuracy > 0.95:
			e.Flag = "too_easy"
		case x.Answers >= 20 && x.Accuracy < 0.15:
			e.Flag = "too_hard_or_wrong_key"
		}
		out = append(out, e)
	}
	httpx.JSON(w, http.StatusOK, jsonKeys(map[string]any{"items": out}))
}

// ---- question reports (Day 65) ----

var reportReasons = map[string]bool{"wrong_answer": true, "typo": true, "unclear": true, "diagram": true, "other": true}

func (h *Handler) reportQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "report", err)
		return
	}
	var in struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Details = strings.TrimSpace(in.Details)
	if !reportReasons[in.Reason] {
		httpx.ValidationError(w, map[string]string{"reason": "Choose wrong_answer, typo, unclear, diagram or other."})
		return
	}
	if len(in.Details) > 2000 {
		httpx.ValidationError(w, map[string]string{"details": "Keep it under 2000 characters."})
		return
	}
	var out store.QuestionReport
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if _, err := q.GetPublishedQuestion(r.Context(), id); err != nil {
			return &httpErr{http.StatusNotFound, "question_not_found", "Question not found."}
		}
		n, err := q.CountOpenReportsByUser(r.Context(), store.CountOpenReportsByUserParams{QuestionID: id, UserID: nullUUID(me(r))})
		if err != nil {
			return err
		}
		if n > 0 {
			return &httpErr{http.StatusConflict, "already_reported", "You already reported this question. Thank you, we are looking at it."}
		}
		out, err = q.CreateQuestionReport(r.Context(), store.CreateQuestionReportParams{QuestionID: id, UserID: nullUUID(me(r)),
			Reason: in.Reason, Details: in.Details})
		return err
	})
	if err != nil {
		h.fail(w, "report", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": out.ID, "status": out.Status})
}

func (h *Handler) listReports(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("status")
	rows, err := store.New(h.pool).ListQuestionReports(r.Context(), pgtype.Text{String: st, Valid: st != ""})
	if err != nil {
		h.fail(w, "reports", err)
		return
	}
	type report struct {
		ID          string    `json:"id"`
		QuestionID  string    `json:"questionId"`
		Reason      string    `json:"reason"`
		Details     string    `json:"details"`
		Status      string    `json:"status"`
		StemPreview string    `json:"stemPreview"`
		CreatedAt   time.Time `json:"createdAt"`
	}
	out := make([]report, 0, len(rows))
	for _, x := range rows {
		out = append(out, report{x.ID.String(), x.QuestionID.String(), x.Reason, x.Details, x.Status, x.StemPreview, x.CreatedAt})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) resolveReport(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "resolve report", err)
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "fixed" && in.Status != "rejected" {
		httpx.ValidationError(w, map[string]string{"status": "Choose fixed or rejected."})
		return
	}
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if _, err := q.ResolveQuestionReport(r.Context(), store.ResolveQuestionReportParams{ID: id, Status: in.Status, ResolvedBy: nullUUID(me(r))}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "report.resolve", "question_report", id.String(), in)
	})
	if err != nil {
		h.fail(w, "resolve report", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "status": in.Status})
}

// ---- coverage (Day 76) ----

// Content targets per topic used to flag gaps. They are planning targets,
// not rules, and can be changed with the team.
const (
	targetLessons   = 1
	targetQuestions = 15
	targetCards     = 3
)

func (h *Handler) coverage(w http.ResponseWriter, r *http.Request) {
	slug := r.URL.Query().Get("subject")
	rows, err := store.New(h.pool).ContentCoverage(r.Context(), slug)
	if err != nil {
		h.fail(w, "coverage", err)
		return
	}
	type topic struct {
		store.ContentCoverageRow
		Gaps []string `json:"gaps"`
	}
	out := make([]topic, 0, len(rows))
	ready := 0
	for _, x := range rows {
		t := topic{ContentCoverageRow: x, Gaps: []string{}}
		if x.Lessons < targetLessons {
			t.Gaps = append(t.Gaps, "lesson")
		}
		if x.Questions < targetQuestions {
			t.Gaps = append(t.Gaps, "questions")
		}
		if x.Easy == 0 || x.Medium == 0 || x.Hard == 0 {
			t.Gaps = append(t.Gaps, "difficulty_mix")
		}
		if x.Cards < targetCards {
			t.Gaps = append(t.Gaps, "revision_cards")
		}
		if len(t.Gaps) == 0 {
			ready++
		}
		out = append(out, t)
	}
	httpx.JSON(w, http.StatusOK, jsonKeys(map[string]any{"subject": slug, "topics": out, "readyTopics": ready,
		"targets": map[string]int{"lessons": targetLessons, "questions": targetQuestions, "cards": targetCards}}))
}

// ---- previous-year question tagging (Day 78) ----

func (h *Handler) setPYQ(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "pyq", err)
		return
	}
	var in struct {
		IsOfficialPyq   bool   `json:"isOfficialPyq"`
		ExamYear        *int32 `json:"examYear"`
		CopyrightStatus string `json:"copyrightStatus"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	errs := map[string]string{}
	switch in.CopyrightStatus {
	case "original", "cleared", "pending", "restricted":
	default:
		errs["copyrightStatus"] = "Choose original, cleared, pending or restricted."
	}
	if in.ExamYear != nil && (*in.ExamYear < 1980 || *in.ExamYear > 2100) {
		errs["examYear"] = "Use a year from 1980 to 2100."
	}
	if in.IsOfficialPyq && (in.ExamYear == nil || in.CopyrightStatus != "cleared") {
		errs["isOfficialPyq"] = "An official previous-year question needs its exam year and cleared rights."
	}
	if len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	year := pgtype.Int4{}
	if in.ExamYear != nil {
		year = pgtype.Int4{Int32: *in.ExamYear, Valid: true}
	}
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if _, err := q.SetQuestionPYQ(r.Context(), store.SetQuestionPYQParams{ID: id, IsOfficialPyq: in.IsOfficialPyq, ExamYear: year,
			CopyrightStatus: in.CopyrightStatus}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "question.pyq", "question", id.String(), in)
	})
	if err != nil {
		h.fail(w, "pyq", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "isOfficialPyq": in.IsOfficialPyq, "examYear": in.ExamYear, "copyrightStatus": in.CopyrightStatus})
}
