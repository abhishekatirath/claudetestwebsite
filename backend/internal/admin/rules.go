package admin

import (
	"encoding/json"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// XPRule is one XP rule as admins see it.
type XPRule struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	BaseXP      int32  `json:"baseXp"`
	DailyCap    *int32 `json:"dailyCap"`
	Active      bool   `json:"active"`
}

func toRule(x store.XpRule) XPRule {
	out := XPRule{Code: x.Code, Description: x.Description, BaseXP: x.BaseXp, Active: x.IsActive}
	if x.DailyCap.Valid {
		v := x.DailyCap.Int32
		out.DailyCap = &v
	}
	return out
}

// Day 45: game rules are data, so admins can tune them without a release.
func (h *Handler) gameRules(w http.ResponseWriter, r *http.Request) {
	q := store.New(h.pool)
	rules, err := q.ListXPRules(r.Context())
	if err != nil {
		h.fail(w, "game rules", err)
		return
	}
	cfg, err := q.GetActiveMasteryConfigRow(r.Context())
	if err != nil {
		h.fail(w, "game rules", err)
		return
	}
	out := make([]XPRule, 0, len(rules))
	for _, x := range rules {
		out = append(out, toRule(x))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"xpRules": out,
		"mastery": map[string]any{"version": cfg.Version, "settings": json.RawMessage(cfg.Settings)}})
}

func (h *Handler) updateXPRule(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BaseXP   int32  `json:"baseXp"`
		DailyCap *int32 `json:"dailyCap"`
		Active   bool   `json:"active"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	errs := map[string]string{}
	if in.BaseXP < 0 || in.BaseXP > 500 {
		errs["baseXp"] = "Use 0 to 500 XP."
	}
	if in.DailyCap != nil && (*in.DailyCap < 1 || *in.DailyCap > 5000) {
		errs["dailyCap"] = "Use 1 to 5000, or leave empty for no cap."
	}
	if len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	code := chi.URLParam(r, "code")
	var out store.XpRule
	err := h.tx(r.Context(), func(q *store.Queries) error {
		cap := pgtype.Int4{}
		if in.DailyCap != nil {
			cap = pgtype.Int4{Int32: *in.DailyCap, Valid: true}
		}
		var err error
		if out, err = q.UpdateXPRule(r.Context(), store.UpdateXPRuleParams{Code: code, BaseXp: in.BaseXP, DailyCap: cap, IsActive: in.Active}); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "xp_rule.update", "xp_rule", code, in)
	})
	if err != nil {
		h.fail(w, "update xp rule", err)
		return
	}
	httpx.JSON(w, http.StatusOK, toRule(out))
}

// CheckMastery validates mastery settings before they become the active
// version. Unknown keys are kept as they are.
func CheckMastery(raw map[string]any) map[string]string {
	errs := map[string]string{}
	num := func(key string, lo, hi float64) float64 {
		v, ok := raw[key].(float64)
		if !ok || v < lo || v > hi || math.IsNaN(v) {
			errs[key] = "Must be a number from " + trim(lo) + " to " + trim(hi) + "."
		}
		return v
	}
	weights, ok := raw["weights"].(map[string]any)
	if !ok {
		errs["weights"] = "Give recent_accuracy, overall_accuracy and speed weights."
	} else {
		sum := 0.0
		for _, k := range []string{"recent_accuracy", "overall_accuracy", "speed"} {
			v, ok := weights[k].(float64)
			if !ok || v < 0 || v > 1 {
				errs["weights."+k] = "Must be a number from 0 to 1."
			}
			sum += v
		}
		if math.Abs(sum-1) > 0.001 {
			errs["weights"] = "The three weights must add up to 1."
		}
	}
	if w := num("recent_window", 3, 50); w != math.Trunc(w) {
		errs["recent_window"] = "Must be a whole number."
	}
	num("mastered_threshold", 0.5, 1)
	if m := num("mastered_min_attempts", 1, 500); m != math.Trunc(m) {
		errs["mastered_min_attempts"] = "Must be a whole number."
	}
	if iv, ok := raw["revision_intervals_days"].([]any); ok {
		prev := 0.0
		for _, x := range iv {
			v, ok := x.(float64)
			if !ok || v <= prev || v != math.Trunc(v) || v > 365 {
				errs["revision_intervals_days"] = "Use whole days, each longer than the one before, up to 365."
				break
			}
			prev = v
		}
	} else {
		errs["revision_intervals_days"] = "Give the revision intervals in days."
	}
	return errs
}

func trim(f float64) string {
	b, _ := json.Marshal(f)
	return string(b)
}

func (h *Handler) updateMastery(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Settings map[string]any `json:"settings"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if errs := CheckMastery(in.Settings); len(errs) > 0 {
		httpx.ValidationError(w, errs)
		return
	}
	b, _ := json.Marshal(in.Settings)
	var out store.MasteryConfig
	err := h.tx(r.Context(), func(q *store.Queries) error {
		if err := q.DeactivateMasteryConfigs(r.Context()); err != nil {
			return err
		}
		var err error
		if out, err = q.InsertMasteryConfig(r.Context(), b); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "mastery_config.create", "mastery_config", trim(float64(out.Version)), in.Settings)
	})
	if err != nil {
		h.fail(w, "update mastery", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"version": out.Version, "settings": json.RawMessage(out.Settings)})
}
