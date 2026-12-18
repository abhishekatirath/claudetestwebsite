package admin

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

var slugRe = regexp.MustCompile(`^[a-z0-9-]{2,80}$`)

// Day 47: syllabus structure. Chapters and topics can be added and renamed;
// nothing is deleted here, because student progress points at them.

type chapterIn struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	SortOrder   int32   `json:"sortOrder"`
	Threshold   float64 `json:"unlockMasteryThreshold"`
}

func (c *chapterIn) check(create bool) map[string]string {
	errs := map[string]string{}
	c.Name, c.Slug = strings.TrimSpace(c.Name), strings.TrimSpace(c.Slug)
	if create && !slugRe.MatchString(c.Slug) {
		errs["slug"] = "Use 2-80 lowercase letters, digits or dashes."
	}
	if c.Name == "" || len(c.Name) > 120 {
		errs["name"] = "Give a name of up to 120 characters."
	}
	if c.Threshold == 0 {
		c.Threshold = 0.6
	}
	if c.Threshold < 0 || c.Threshold > 1 {
		errs["unlockMasteryThreshold"] = "Use a value from 0 to 1."
	}
	return errs
}

func numeric(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strings.TrimRight(strings.TrimRight(trim(f), "0"), "."))
	return n
}

func (h *Handler) createSubject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Slug        string     `json:"slug"`
		Name        string     `json:"name"`
		Description string     `json:"description"`
		CloneFrom   *uuid.UUID `json:"cloneFrom"` // Day 80: copy chapters and topics, never content
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Slug, in.Name = strings.TrimSpace(in.Slug), strings.TrimSpace(in.Name)
	errs := map[string]string{}
	if !slugRe.MatchString(in.Slug) || len(in.Slug) > 60 {
		errs["slug"] = "Use 2-60 lowercase letters, digits or dashes."
	}
	if in.Name == "" || len(in.Name) > 120 {
		errs["name"] = "Give a name of up to 120 characters."
	}
	if len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.Subject
	chapters := 0
	err := h.tx(r.Context(), func(q *store.Queries) error {
		var err error
		if out, err = q.AdminCreateSubject(r.Context(), store.AdminCreateSubjectParams{Slug: in.Slug, Name: in.Name, Description: in.Description}); err != nil {
			return err
		}
		if in.CloneFrom != nil {
			if _, err := q.AdminGetSubject(r.Context(), *in.CloneFrom); err != nil {
				return validationErr{"cloneFrom": "Unknown subject."}
			}
			chs, err := q.AdminCloneChapters(r.Context(), store.AdminCloneChaptersParams{ToSubject: out.ID, FromSubject: *in.CloneFrom})
			if err != nil {
				return err
			}
			for _, c := range chs {
				if err := q.AdminCloneTopics(r.Context(), store.AdminCloneTopicsParams{ToChapter: c.ID, FromSubject: *in.CloneFrom, ChapterSlug: c.Slug}); err != nil {
					return err
				}
			}
			chapters = len(chs)
		}
		return audit(r.Context(), q, me(r), "subject.create", "subject", out.ID.String(), in)
	})
	if err != nil {
		h.fail(w, "create subject", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": out.ID, "slug": out.Slug, "name": out.Name, "chaptersCopied": chapters})
}

func chapterOut(c store.Chapter) map[string]any {
	f, _ := c.UnlockMasteryThreshold.Float64Value()
	return map[string]any{"id": c.ID, "subjectId": c.SubjectID, "slug": c.Slug, "name": c.Name, "description": c.Description,
		"sortOrder": c.SortOrder, "unlockMasteryThreshold": f.Float64}
}

func (h *Handler) createChapter(w http.ResponseWriter, r *http.Request) {
	subject, err := pathID(r)
	if err != nil {
		h.fail(w, "create chapter", err)
		return
	}
	var in chapterIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(true); len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.Chapter
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if _, err := q.AdminGetSubject(r.Context(), subject); err != nil {
			return err
		}
		if out, err = q.AdminCreateChapter(r.Context(), store.AdminCreateChapterParams{SubjectID: subject, Slug: in.Slug, Name: in.Name,
			Description: in.Description, SortOrder: in.SortOrder, UnlockMasteryThreshold: numeric(in.Threshold)}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "chapter.create", "chapter", out.ID.String(), in)
	})
	if err != nil {
		h.fail(w, "create chapter", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, chapterOut(out))
}

func (h *Handler) updateChapter(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "update chapter", err)
		return
	}
	var in chapterIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(false); len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.Chapter
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if out, err = q.AdminUpdateChapter(r.Context(), store.AdminUpdateChapterParams{ID: id, Name: in.Name, Description: in.Description,
			SortOrder: in.SortOrder, UnlockMasteryThreshold: numeric(in.Threshold)}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "chapter.update", "chapter", id.String(), in)
	})
	if err != nil {
		h.fail(w, "update chapter", err)
		return
	}
	httpx.JSON(w, http.StatusOK, chapterOut(out))
}

type topicIn struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Objectives  []string `json:"learningObjectives"`
	ExpectedSec int32    `json:"expectedTimeSec"`
	SortOrder   int32    `json:"sortOrder"`
}

func (t *topicIn) check(create bool) map[string]string {
	errs := map[string]string{}
	t.Name, t.Slug = strings.TrimSpace(t.Name), strings.TrimSpace(t.Slug)
	if create && !slugRe.MatchString(t.Slug) {
		errs["slug"] = "Use 2-80 lowercase letters, digits or dashes."
	}
	if t.Name == "" || len(t.Name) > 120 {
		errs["name"] = "Give a name of up to 120 characters."
	}
	if t.ExpectedSec == 0 {
		t.ExpectedSec = 120
	}
	if t.ExpectedSec < 10 || t.ExpectedSec > 3600 {
		errs["expectedTimeSec"] = "Use 10 to 3600 seconds."
	}
	if t.Objectives == nil {
		t.Objectives = []string{}
	}
	if len(t.Objectives) > 10 {
		errs["learningObjectives"] = "Up to 10 objectives."
	}
	return errs
}

func topicOut(t store.Topic) map[string]any {
	return map[string]any{"id": t.ID, "chapterId": t.ChapterID, "slug": t.Slug, "name": t.Name,
		"learningObjectives": t.LearningObjectives, "expectedTimeSec": t.ExpectedTimeSec, "sortOrder": t.SortOrder}
}

func (h *Handler) createTopic(w http.ResponseWriter, r *http.Request) {
	chapter, err := pathID(r)
	if err != nil {
		h.fail(w, "create topic", err)
		return
	}
	var in topicIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(true); len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.Topic
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if out, err = q.AdminCreateTopic(r.Context(), store.AdminCreateTopicParams{ChapterID: chapter, Slug: in.Slug, Name: in.Name,
			LearningObjectives: in.Objectives, ExpectedTimeSec: in.ExpectedSec, SortOrder: in.SortOrder}); err != nil {
			if strings.Contains(err.Error(), "topics_chapter_id_fkey") {
				return &httpErr{http.StatusNotFound, "chapter_not_found", "Chapter not found."}
			}
			return err
		}
		return audit(r.Context(), q, me(r), "topic.create", "topic", out.ID.String(), in)
	})
	if err != nil {
		h.fail(w, "create topic", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, topicOut(out))
}

func (h *Handler) updateTopic(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "update topic", err)
		return
	}
	var in topicIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := in.check(false); len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	var out store.Topic
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if out, err = q.AdminUpdateTopic(r.Context(), store.AdminUpdateTopicParams{ID: id, Name: in.Name, LearningObjectives: in.Objectives,
			ExpectedTimeSec: in.ExpectedSec, SortOrder: in.SortOrder}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "topic.update", "topic", id.String(), in)
	})
	if err != nil {
		h.fail(w, "update topic", err)
		return
	}
	httpx.JSON(w, http.StatusOK, topicOut(out))
}

// ---- syllabus versions (Day 79) ----

func syllabusOut(s store.Syllabi, subjects int32) map[string]any {
	return map[string]any{"id": s.ID, "examId": s.ExamID, "versionLabel": s.VersionLabel, "sourceUrl": s.SourceUrl.String,
		"verifiedAt": s.VerifiedAt, "isCurrent": s.IsCurrent, "notes": s.Notes, "subjects": subjects}
}

func (h *Handler) listSyllabi(w http.ResponseWriter, r *http.Request) {
	exam, err := uuid.Parse(r.URL.Query().Get("examId"))
	if err != nil {
		httpx.ValidationError(w, map[string]string{"examId": "Give the exam id."})
		return
	}
	rows, err := store.New(h.pool).AdminListSyllabi(r.Context(), exam)
	if err != nil {
		h.fail(w, "list syllabi", err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, s := range rows {
		out = append(out, syllabusOut(store.Syllabi{ID: s.ID, ExamID: s.ExamID, VersionLabel: s.VersionLabel, SourceUrl: s.SourceUrl,
			VerifiedAt: s.VerifiedAt, IsCurrent: s.IsCurrent, Notes: s.Notes}, s.Subjects))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

// createSyllabus starts a new version (for a new exam year), optionally with
// the subject list of an earlier version. It is not current until verified.
func (h *Handler) createSyllabus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ExamID       uuid.UUID  `json:"examId"`
		VersionLabel string     `json:"versionLabel"`
		SourceURL    string     `json:"sourceUrl"`
		Notes        string     `json:"notes"`
		CopyFrom     *uuid.UUID `json:"copyFrom"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	exam := in.ExamID
	in.VersionLabel = strings.TrimSpace(in.VersionLabel)
	if in.VersionLabel == "" || len(in.VersionLabel) > 40 {
		httpx.ValidationError(w, map[string]string{"versionLabel": "Give a label such as GATE 2027."})
		return
	}
	if in.SourceURL != "" && !strings.HasPrefix(in.SourceURL, "https://") {
		httpx.ValidationError(w, map[string]string{"sourceUrl": "Use the https link to the official syllabus."})
		return
	}
	var out store.Syllabi
	err := h.tx(r.Context(), func(q *store.Queries) error {
		var err error
		if out, err = q.AdminCreateSyllabus(r.Context(), store.AdminCreateSyllabusParams{ExamID: exam, VersionLabel: in.VersionLabel,
			SourceUrl: pgtype.Text{String: in.SourceURL, Valid: in.SourceURL != ""}, Notes: in.Notes}); err != nil {
			if strings.Contains(err.Error(), "syllabi_exam_id_fkey") {
				return &httpErr{http.StatusNotFound, "exam_not_found", "Exam not found."}
			}
			return err
		}
		if in.CopyFrom != nil {
			from, err := q.AdminGetSyllabus(r.Context(), *in.CopyFrom)
			if err != nil || from.ExamID != exam {
				return validationErr{"copyFrom": "Pick an earlier version of this exam's syllabus."}
			}
			if err := q.AdminCopySyllabusSubjects(r.Context(), store.AdminCopySyllabusSubjectsParams{ToSyllabus: out.ID, FromSyllabus: from.ID}); err != nil {
				return err
			}
		}
		return audit(r.Context(), q, me(r), "syllabus.create", "syllabus", out.ID.String(), in)
	})
	if err != nil {
		h.fail(w, "create syllabus", err)
		return
	}
	httpx.JSON(w, http.StatusCreated, syllabusOut(out, 0))
}

// verifySyllabus records that a person checked this version against the
// official document (decision D-07).
func (h *Handler) verifySyllabus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "verify syllabus", err)
		return
	}
	var in struct {
		SourceURL string `json:"sourceUrl"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !strings.HasPrefix(in.SourceURL, "https://") {
		httpx.ValidationError(w, map[string]string{"sourceUrl": "Give the https link to the official syllabus you checked against."})
		return
	}
	var out store.Syllabi
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if out, err = q.AdminVerifySyllabus(r.Context(), store.AdminVerifySyllabusParams{ID: id, VerifiedBy: nullUUID(me(r)),
			SourceUrl: pgtype.Text{String: in.SourceURL, Valid: true}}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "syllabus.verify", "syllabus", id.String(), in)
	})
	if err != nil {
		h.fail(w, "verify syllabus", err)
		return
	}
	httpx.JSON(w, http.StatusOK, syllabusOut(out, 0))
}

func (h *Handler) makeSyllabusCurrent(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "make current", err)
		return
	}
	var out store.Syllabi
	err = h.tx(r.Context(), func(q *store.Queries) error {
		s, err := q.AdminGetSyllabus(r.Context(), id)
		if err != nil {
			return err
		}
		if s.VerifiedAt == nil {
			return &httpErr{http.StatusConflict, "not_verified", "Verify this syllabus against the official document first."}
		}
		if err := q.AdminClearCurrentSyllabus(r.Context(), s.ExamID); err != nil {
			return err
		}
		if out, err = q.AdminSetCurrentSyllabus(r.Context(), id); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "syllabus.current", "syllabus", id.String(), nil)
	})
	if err != nil {
		h.fail(w, "make current", err)
		return
	}
	httpx.JSON(w, http.StatusOK, syllabusOut(out, 0))
}
