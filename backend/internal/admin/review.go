package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Days 50-53: the expert review queue. Authors submit (status in_review), a
// reviewer approves or asks for changes, and approved items are published.
// Nobody can approve their own work. Every decision is kept in
// content_reviews, and each published question version is snapshotted.

var entityTypes = map[string]bool{"question": true, "lesson": true, "card": true, "interview": true}

// item is the review state of any content item.
type item struct {
	Type    string
	ID      uuid.UUID
	Author  uuid.NullUUID
	Version int32
	Status  store.ReviewStatus
}

func loadItem(ctx context.Context, q *store.Queries, typ string, id uuid.UUID) (item, error) {
	it := item{Type: typ, ID: id}
	switch typ {
	case "question":
		x, err := q.GetQuestion(ctx, id)
		if err != nil {
			return it, err
		}
		it.Author, it.Version, it.Status = x.AuthorID, x.Version, x.ReviewStatus
	case "lesson":
		x, err := q.GetLesson(ctx, id)
		if err != nil {
			return it, err
		}
		it.Author, it.Version, it.Status = x.AuthorID, x.Version, x.ReviewStatus
	case "card":
		x, err := q.GetCard(ctx, id)
		if err != nil {
			return it, err
		}
		it.Author, it.Version, it.Status = x.AuthorID, x.Version, x.ReviewStatus
	case "interview":
		x, err := q.GetInterviewQuestion(ctx, id)
		if err != nil {
			return it, err
		}
		it.Author, it.Version, it.Status = x.AuthorID, x.Version, x.ReviewStatus
	}
	return it, nil
}

func setStatus(ctx context.Context, q *store.Queries, it item, s store.ReviewStatus) error {
	var err error
	switch it.Type {
	case "question":
		_, err = q.SetQuestionReview(ctx, store.SetQuestionReviewParams{ID: it.ID, Status: s})
	case "lesson":
		_, err = q.SetLessonReview(ctx, store.SetLessonReviewParams{ID: it.ID, Status: s})
	case "card":
		_, err = q.SetCardReview(ctx, store.SetCardReviewParams{ID: it.ID, Status: s})
	case "interview":
		_, err = q.SetInterviewReview(ctx, store.SetInterviewReviewParams{ID: it.ID, Status: s})
	}
	return err
}

// target reads {type} and {id} from the path.
func target(r *http.Request) (string, uuid.UUID, error) {
	typ := chi.URLParam(r, "type")
	if !entityTypes[typ] {
		return "", uuid.Nil, &httpErr{http.StatusNotFound, "not_found", "Unknown content type."}
	}
	id, err := pathID(r)
	return typ, id, err
}

func (h *Handler) queue(w http.ResponseWriter, r *http.Request) {
	status := store.ReviewStatus(r.URL.Query().Get("status"))
	if status == "" {
		status = store.ReviewStatusInReview
	}
	if !status.Valid() {
		httpx.ValidationError(w, map[string]string{"status": "Unknown status."})
		return
	}
	rows, err := store.New(h.pool).ReviewQueue(r.Context(), status)
	if err != nil {
		h.fail(w, "review queue", err)
		return
	}
	type entry struct {
		Type      string     `json:"type"`
		ID        uuid.UUID  `json:"id"`
		Title     string     `json:"title"`
		Topic     string     `json:"topicName"`
		Version   int32      `json:"version"`
		UpdatedAt time.Time  `json:"updatedAt"`
		AuthorID  *uuid.UUID `json:"authorId"`
		Mine      bool       `json:"mine"`
	}
	out := make([]entry, 0, len(rows))
	for _, x := range rows {
		e := entry{Type: x.EntityType, ID: x.ID, Title: x.Title, Topic: x.TopicName, Version: x.Version, UpdatedAt: x.UpdatedAt}
		if x.AuthorID.Valid {
			e.AuthorID = &x.AuthorID.UUID
			e.Mine = x.AuthorID.UUID == me(r)
		}
		out = append(out, e)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	typ, id, err := target(r)
	if err != nil {
		h.fail(w, "review history", err)
		return
	}
	rows, err := store.New(h.pool).ListContentReviews(r.Context(), store.ListContentReviewsParams{EntityType: typ, EntityID: id})
	if err != nil {
		h.fail(w, "review history", err)
		return
	}
	type entry struct {
		Version  int32     `json:"version"`
		Decision string    `json:"decision"`
		Comments string    `json:"comments"`
		Reviewer string    `json:"reviewerName"`
		At       time.Time `json:"decidedAt"`
	}
	out := make([]entry, 0, len(rows))
	for _, x := range rows {
		out = append(out, entry{x.Version, x.Decision, x.Comments, x.ReviewerName, x.DecidedAt})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request) {
	typ, id, err := target(r)
	if err != nil {
		h.fail(w, "review decision", err)
		return
	}
	var in struct {
		Decision string `json:"decision"`
		Comments string `json:"comments"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Comments = strings.TrimSpace(in.Comments)
	switch {
	case in.Decision != "approved" && in.Decision != "changes_requested":
		httpx.ValidationError(w, map[string]string{"decision": "Choose approved or changes_requested."})
		return
	case in.Decision == "changes_requested" && in.Comments == "":
		httpx.ValidationError(w, map[string]string{"comments": "Tell the author what to change."})
		return
	case len(in.Comments) > 4000:
		httpx.ValidationError(w, map[string]string{"comments": "Keep comments under 4000 characters."})
		return
	}
	var it item
	err = h.tx(r.Context(), func(q *store.Queries) error {
		var err error
		if it, err = loadItem(r.Context(), q, typ, id); err != nil {
			return err
		}
		if it.Status != store.ReviewStatusInReview {
			return &httpErr{http.StatusConflict, "not_in_review", "Only items waiting for review can be decided."}
		}
		if it.Author.Valid && it.Author.UUID == me(r) {
			return &httpErr{http.StatusForbidden, "own_work", "You cannot review your own work. Another reviewer must do it."}
		}
		if in.Decision == "approved" {
			f, _, err := findings(r.Context(), q, typ, id)
			if err != nil {
				return err
			}
			if n := countErrors(f); n > 0 {
				return &httpErr{http.StatusUnprocessableEntity, "check_failed",
					fmt.Sprintf("The automatic check found %d problem(s). Ask the author for changes first.", n)}
			}
		}
		if _, err := q.InsertContentReview(r.Context(), store.InsertContentReviewParams{EntityType: typ, EntityID: id, Version: it.Version,
			ReviewerID: me(r), Decision: in.Decision, Comments: in.Comments}); err != nil {
			return err
		}
		next := store.ReviewStatusApproved
		if in.Decision == "changes_requested" {
			next = store.ReviewStatusChangesRequested
		}
		if err := setStatus(r.Context(), q, it, next); err != nil {
			return err
		}
		it.Status = next
		return audit(r.Context(), q, me(r), typ+".review", typ, id.String(), in)
	})
	if err != nil {
		h.fail(w, "review decision", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"type": typ, "id": id, "status": it.Status, "version": it.Version})
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	typ, id, err := target(r)
	if err != nil {
		h.fail(w, "publish", err)
		return
	}
	err = h.tx(r.Context(), func(q *store.Queries) error {
		it, err := loadItem(r.Context(), q, typ, id)
		if err != nil {
			return err
		}
		if it.Status != store.ReviewStatusApproved {
			return &httpErr{http.StatusConflict, "not_approved", "Only approved items can be published."}
		}
		if _, err := q.LastApproval(r.Context(), store.LastApprovalParams{EntityType: typ, EntityID: id, Version: it.Version}); err != nil {
			return &httpErr{http.StatusConflict, "not_approved", "This version has no recorded approval."}
		}
		if typ == "question" {
			snap, err := content.LoadStaffQuestion(r.Context(), q, id)
			if err != nil {
				return err
			}
			b, _ := json.Marshal(snap)
			if err := q.InsertQuestionVersion(r.Context(), store.InsertQuestionVersionParams{QuestionID: id, Version: it.Version, Snapshot: b}); err != nil {
				return err
			}
		}
		if err := setStatus(r.Context(), q, it, store.ReviewStatusPublished); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), typ+".publish", typ, id.String(), map[string]any{"version": it.Version})
	})
	if err != nil {
		h.fail(w, "publish", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"type": typ, "id": id, "status": store.ReviewStatusPublished})
}

// unpublish withdraws an item (for example after a student report). Students
// stop seeing it at once; past answers stay in their history.
func (h *Handler) unpublish(w http.ResponseWriter, r *http.Request) {
	typ, id, err := target(r)
	if err != nil {
		h.fail(w, "unpublish", err)
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Reason) == "" {
		httpx.ValidationError(w, map[string]string{"reason": "Say why it is withdrawn."})
		return
	}
	err = h.tx(r.Context(), func(q *store.Queries) error {
		it, err := loadItem(r.Context(), q, typ, id)
		if err != nil {
			return err
		}
		if it.Status != store.ReviewStatusPublished {
			return &httpErr{http.StatusConflict, "not_published", "Only published items can be withdrawn."}
		}
		if err := setStatus(r.Context(), q, it, store.ReviewStatusUnpublished); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), typ+".unpublish", typ, id.String(), in)
	})
	if err != nil {
		h.fail(w, "unpublish", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"type": typ, "id": id, "status": store.ReviewStatusUnpublished})
}

// ---- Day 53: automatic content checks shown to the reviewer ----

// Finding is one automatic check result. Checks only catch form problems;
// the expert still judges whether the content is technically right.
type Finding struct {
	Level   string `json:"level"` // error or warning
	Field   string `json:"field"`
	Message string `json:"message"`
}

// CheckMath reports unbalanced $ or $$ math delimiters.
func CheckMath(s string) bool {
	s = strings.ReplaceAll(s, `\$`, "")
	return strings.Count(s, "$")%2 == 0
}

// CheckQuestion runs the form checks on a question.
func CheckQuestion(q content.StaffQuestion) []Finding {
	var f []Finding
	add := func(level, field, msg string) { f = append(f, Finding{level, field, msg}) }
	if len(strings.TrimSpace(q.StemMd)) < 20 {
		add("warning", "stemMd", "The question is very short. Check nothing is missing.")
	}
	if !CheckMath(q.StemMd) {
		add("error", "stemMd", "Unbalanced $ signs in the question: a formula will not display.")
	}
	if strings.TrimSpace(q.ExplanationMd) == "" {
		add("error", "explanationMd", "No explanation. Students see it after a mistake.")
	} else if !CheckMath(q.ExplanationMd) {
		add("error", "explanationMd", "Unbalanced $ signs in the explanation.")
	}
	if strings.Contains(q.StemMd, "[DEMO]") {
		add("error", "stemMd", "This is a [DEMO] placeholder, not real content.")
	}
	switch q.Type {
	case "numeric":
		if q.NumericAnswer == nil {
			add("error", "numericAnswer", "No accepted answer range.")
		} else if q.NumericAnswer.Min > q.NumericAnswer.Max {
			add("error", "numericAnswer", "The lowest accepted value is above the highest.")
		} else if q.NumericAnswer.Units == nil && q.Units == nil {
			add("warning", "units", "No units given. Add them if the answer has units.")
		}
	default:
		correct := 0
		seen := map[string]bool{}
		for i, o := range q.Options {
			body := strings.TrimSpace(strings.ToLower(o.BodyMd))
			if seen[body] {
				add("error", fmt.Sprintf("options[%d]", i), "Two options are the same.")
			}
			seen[body] = true
			if !CheckMath(o.BodyMd) {
				add("error", fmt.Sprintf("options[%d]", i), "Unbalanced $ signs in an option.")
			}
			if o.IsCorrect {
				correct++
			}
		}
		if len(q.Options) < 2 {
			add("error", "options", "A choice question needs at least two options.")
		}
		if correct == 0 {
			add("error", "options", "No option is marked correct.")
		}
		if q.Type == "mcq_single" && correct > 1 {
			add("error", "options", "A single-answer question has more than one correct option.")
		}
	}
	if q.IsOfficialPyq {
		add("warning", "isOfficialPyq", "Marked as an official previous-year question. Check the year and rights.")
	}
	return f
}

// CheckText runs the form checks on lesson, card or interview text.
func CheckText(field, body string) []Finding {
	var f []Finding
	if strings.TrimSpace(body) == "" {
		f = append(f, Finding{"error", field, "This is empty."})
	}
	if !CheckMath(body) {
		f = append(f, Finding{"error", field, "Unbalanced $ signs: a formula will not display."})
	}
	for _, marker := range []string{"[DEMO]", "TODO", "TBD", "lorem ipsum"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(marker)) {
			f = append(f, Finding{"error", field, "Contains the placeholder " + marker + "."})
		}
	}
	return f
}

// findings runs the automatic checks for one item and returns a preview.
func findings(ctx context.Context, q *store.Queries, typ string, id uuid.UUID) ([]Finding, any, error) {
	var out []Finding
	var preview any
	switch typ {
	case "question":
		sq, err := content.LoadStaffQuestion(ctx, q, id)
		if err != nil {
			return nil, nil, err
		}
		out, preview = CheckQuestion(sq), sq
	case "lesson":
		l, err := q.GetLesson(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		out = CheckText("bodyMd", l.BodyMd)
		if l.EstMinutes*60 < l.MinReadSeconds {
			out = append(out, Finding{"warning", "minReadSeconds", "Minimum reading time is longer than the estimated time."})
		}
		preview = map[string]any{"title": l.Title, "bodyMd": l.BodyMd}
	case "card":
		c, err := q.GetCard(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		out = append(CheckText("frontMd", c.FrontMd), CheckText("backMd", c.BackMd)...)
		preview = map[string]any{"title": c.Title, "kind": c.Kind, "frontMd": c.FrontMd, "backMd": c.BackMd, "graph": json.RawMessage(nonNil(c.Graph))}
	case "interview":
		x, err := q.GetInterviewQuestion(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		out = append(CheckText("questionMd", x.QuestionMd), CheckText("modelAnswerMd", x.ModelAnswerMd)...)
		if len(x.KeyPoints) == 0 {
			out = append(out, Finding{"warning", "keyPoints", "No key points. Students use them to rate themselves."})
		}
		preview = map[string]any{"questionMd": x.QuestionMd, "modelAnswerMd": x.ModelAnswerMd, "keyPoints": x.KeyPoints}
	}
	if out == nil {
		out = []Finding{}
	}
	return out, preview, nil
}

func countErrors(f []Finding) int {
	n := 0
	for _, x := range f {
		if x.Level == "error" {
			n++
		}
	}
	return n
}

func (h *Handler) check(w http.ResponseWriter, r *http.Request) {
	typ, id, err := target(r)
	if err != nil {
		h.fail(w, "check", err)
		return
	}
	f, preview, err := findings(r.Context(), store.New(h.pool), typ, id)
	if err != nil {
		h.fail(w, "check", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"findings": f, "errors": countErrors(f), "preview": preview})
}

func nonNil(b []byte) []byte {
	if len(b) == 0 {
		return []byte("null")
	}
	return b
}
