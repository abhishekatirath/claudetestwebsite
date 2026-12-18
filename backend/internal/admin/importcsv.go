package admin

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/content"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Day 49: bulk import of draft questions from a CSV file. Imported questions
// are drafts: they still go through expert review before students see them,
// and they can never be marked as official previous-year questions here.
//
// Columns (header row required, order free):
//
//	topic, type, difficulty, learning_level, stem_md, option_a..option_d,
//	correct (e.g. "A" or "A;C"), numeric_min, numeric_max, units, explanation_md
//
// topic is a topic id or a topic slug that is unique across chapters.

// ImportColumns lists the known CSV columns.
var ImportColumns = []string{"topic", "type", "difficulty", "learning_level", "stem_md", "option_a", "option_b", "option_c",
	"option_d", "correct", "numeric_min", "numeric_max", "units", "explanation_md"}

// RowError is one problem in the file.
type RowError struct {
	Row     int    `json:"row"` // 1 = first data row (the line after the header)
	Field   string `json:"field"`
	Message string `json:"message"`
}

const maxImportBytes = 2 << 20
const maxImportRows = 500

var errRollback = errors.New("rollback")

func (h *Handler) importQuestions(w http.ResponseWriter, r *http.Request) {
	dryRun := r.URL.Query().Get("dryRun") != "false"
	rd := csv.NewReader(http.MaxBytesReader(w, r.Body, maxImportBytes))
	rd.FieldsPerRecord = -1
	rd.TrimLeadingSpace = true
	records, err := rd.ReadAll()
	if err != nil {
		httpx.ValidationError(w, map[string]string{"file": "This is not a readable CSV file (UTF-8, comma separated, under 2 MB)."})
		return
	}
	if len(records) < 2 {
		httpx.ValidationError(w, map[string]string{"file": "The file needs a header row and at least one question."})
		return
	}
	if len(records)-1 > maxImportRows {
		httpx.ValidationError(w, map[string]string{"file": fmt.Sprintf("Import at most %d questions at a time.", maxImportRows)})
		return
	}
	col := map[string]int{}
	for i, name := range records[0] {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))] = i
	}
	for _, need := range []string{"topic", "type", "difficulty", "stem_md"} {
		if _, ok := col[need]; !ok {
			httpx.ValidationError(w, map[string]string{"file": "Missing column " + need + ". Columns: " + strings.Join(ImportColumns, ", ")})
			return
		}
	}

	var rowErrs []RowError
	created := 0
	err = pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		for n, rec := range records[1:] {
			row := n + 1
			get := func(name string) string {
				if i, ok := col[name]; ok && i < len(rec) {
					return strings.TrimSpace(rec[i])
				}
				return ""
			}
			in, errs := parseRow(get)
			topicID, terr := h.resolveTopic(r, q, get("topic"))
			if terr != "" {
				errs = append(errs, RowError{Field: "topic", Message: terr})
			} else {
				in.TopicIDs = []uuid.UUID{topicID}
			}
			if len(errs) == 0 {
				// A savepoint per row keeps one bad row from aborting the rest.
				err := pgx.BeginFunc(r.Context(), tx, func(sp pgx.Tx) error {
					_, err := content.CreateDraftQuestion(r.Context(), store.New(sp), &in, me(r))
					return err
				})
				if fe := content.FieldErrors(err); fe != nil {
					for f, m := range fe {
						errs = append(errs, RowError{Field: f, Message: m})
					}
				} else if err != nil {
					return err
				} else {
					created++
				}
			}
			for _, e := range errs {
				e.Row = row
				rowErrs = append(rowErrs, e)
			}
		}
		if dryRun || len(rowErrs) > 0 {
			return errRollback // nothing is saved unless every row is valid
		}
		return audit(r.Context(), q, me(r), "question.import", "question", "", map[string]int{"created": created})
	})
	if err != nil && !errors.Is(err, errRollback) {
		h.fail(w, "import questions", err)
		return
	}
	if rowErrs == nil {
		rowErrs = []RowError{}
	}
	saved := !dryRun && len(rowErrs) == 0
	if !saved {
		created = 0
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"rows": len(records) - 1, "valid": len(records) - 1 - countRows(rowErrs),
		"created": created, "saved": saved, "dryRun": dryRun, "errors": rowErrs})
}

func countRows(errs []RowError) int {
	seen := map[int]bool{}
	for _, e := range errs {
		seen[e.Row] = true
	}
	return len(seen)
}

// parseRow turns one CSV row into a question draft.
func parseRow(get func(string) string) (content.QuestionInput, []RowError) {
	var errs []RowError
	add := func(f, m string) { errs = append(errs, RowError{Field: f, Message: m}) }
	in := content.QuestionInput{Type: get("type"), StemMd: get("stem_md"), ExplanationMd: get("explanation_md"),
		LearningLevel: get("learning_level")}
	if in.LearningLevel == "" {
		in.LearningLevel = "gate"
	}
	d, err := strconv.Atoi(get("difficulty"))
	if err != nil || d < 1 || d > 5 {
		add("difficulty", "Use a whole number from 1 to 5.")
	}
	in.Difficulty = int16(d)
	if u := get("units"); u != "" {
		in.Units = &u
	}
	switch in.Type {
	case "numeric":
		lo, err1 := strconv.ParseFloat(get("numeric_min"), 64)
		hi, err2 := strconv.ParseFloat(get("numeric_max"), 64)
		if err1 != nil || err2 != nil {
			add("numeric_min", "Give numeric_min and numeric_max as numbers.")
		}
		in.Numeric = &content.NumericInput{Min: lo, Max: hi, Units: in.Units}
	case "mcq_single", "mcq_multi":
		correct := map[string]bool{}
		for _, c := range strings.FieldsFunc(strings.ToUpper(get("correct")), func(r rune) bool { return r == ';' || r == ',' || r == ' ' }) {
			correct[c] = true
		}
		for _, letter := range []string{"A", "B", "C", "D"} {
			body := get("option_" + strings.ToLower(letter))
			if body == "" {
				if correct[letter] {
					add("correct", "Option "+letter+" is marked correct but is empty.")
				}
				continue
			}
			in.Options = append(in.Options, content.OptionInput{BodyMd: body, IsCorrect: correct[letter]})
		}
		if len(correct) == 0 {
			add("correct", "Say which option is correct, e.g. A or A;C.")
		}
	default:
		add("type", "Use mcq_single, mcq_multi or numeric.")
	}
	return in, errs
}

func (h *Handler) resolveTopic(r *http.Request, q *store.Queries, ref string) (uuid.UUID, string) {
	if ref == "" {
		return uuid.Nil, "Give a topic id or slug."
	}
	if id, err := uuid.Parse(ref); err == nil {
		return id, ""
	}
	ids, err := q.TopicIDsBySlug(r.Context(), ref)
	switch {
	case err != nil || len(ids) == 0:
		return uuid.Nil, "Unknown topic " + ref + "."
	case len(ids) > 1:
		return uuid.Nil, "Topic slug " + ref + " is used in more than one chapter. Use the topic id."
	}
	return ids[0], ""
}
