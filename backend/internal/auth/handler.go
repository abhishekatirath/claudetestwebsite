package auth

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/ratelimit"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// RefreshCookie is the httpOnly cookie that carries the refresh token. It is
// only sent to the auth endpoints.
const (
	RefreshCookie     = "eq_refresh"
	refreshCookiePath = "/api/v1/auth"
)

// Handler exposes the auth endpoints.
type Handler struct {
	svc          *Service
	log          *slog.Logger
	cookieSecure bool
	limiter      *ratelimit.Limiter
	// refreshLimiter is looser: the web app refreshes on every page load and
	// in every open tab, and refresh tokens cannot be guessed anyway.
	refreshLimiter *ratelimit.Limiter
}

// NewHandler wires the auth HTTP endpoints. limiter guards register and
// login; pass nil to use the default (5 quick tries, then 1 every 12s).
// Refresh has its own looser limit (30 quick, then 1 every 2s).
func NewHandler(svc *Service, log *slog.Logger, cookieSecure bool, limiter *ratelimit.Limiter) *Handler {
	if limiter == nil {
		limiter = ratelimit.New(12*time.Second, 5)
	}
	return &Handler{svc: svc, log: log, cookieSecure: cookieSecure, limiter: limiter,
		refreshLimiter: ratelimit.New(2*time.Second, 30)}
}

// Mount adds the routes under /api/v1.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.With(h.limiter.ByIP).Post("/register", h.register)
		r.With(h.limiter.ByIP).Post("/login", h.login)
		r.With(h.refreshLimiter.ByIP).Post("/refresh", h.refresh)
		r.Post("/logout", h.logout)
	})
	r.With(RequireAuth).Get("/me", h.me)
}

type registerRequest struct {
	Email       string `json:"email" validate:"required,email,max=254"`
	Password    string `json:"password" validate:"required,min=10,max=128"`
	DisplayName string `json:"displayName" validate:"required,min=1,max=60"`
	InviteCode  string `json:"inviteCode,omitempty"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,max=254"`
	Password string `json:"password" validate:"required,max=128"`
}

type sessionResponse struct {
	AccessToken          string    `json:"accessToken"`
	AccessTokenExpiresAt time.Time `json:"accessTokenExpiresAt"`
	User                 User      `json:"user"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.DisplayName == "" {
		httpx.ValidationError(w, map[string]string{"displayName": "This field is required."})
		return
	}
	if strings.TrimSpace(req.Password) == "" {
		httpx.ValidationError(w, map[string]string{"password": "Choose a password with letters, numbers or symbols."})
		return
	}
	sess, err := h.svc.Register(r.Context(), req.Email, req.Password, req.DisplayName, req.InviteCode, clientOf(r))
	if errors.Is(err, ErrInviteRequired) {
		httpx.ValidationError(w, map[string]string{"inviteCode": "This app is invite-only during the pilot. Enter a valid invite code."})
		return
	}
	if errors.Is(err, ErrEmailTaken) {
		httpx.Error(w, http.StatusConflict, "email_taken", "An account with this email already exists. Try logging in.")
		return
	}
	if err != nil {
		h.log.Error("register failed", "err", err)
		httpx.InternalError(w)
		return
	}
	h.writeSession(w, http.StatusCreated, sess)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	sess, err := h.svc.Login(r.Context(), req.Email, req.Password, clientOf(r))
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.")
	case errors.Is(err, ErrAccountDisabled):
		httpx.Error(w, http.StatusForbidden, "account_disabled", "This account is not active. Contact support.")
	case err != nil:
		h.log.Error("login failed", "err", err)
		httpx.InternalError(w)
	default:
		h.writeSession(w, http.StatusOK, sess)
	}
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	raw := ""
	if c, err := r.Cookie(RefreshCookie); err == nil {
		raw = c.Value
	}
	sess, err := h.svc.Refresh(r.Context(), raw, clientOf(r))
	switch {
	case errors.Is(err, ErrInvalidRefresh), errors.Is(err, ErrAccountDisabled):
		h.clearCookie(w)
		httpx.Error(w, http.StatusUnauthorized, "invalid_refresh", "Your session has ended. Please log in again.")
	case err != nil:
		h.log.Error("refresh failed", "err", err)
		httpx.InternalError(w)
	default:
		h.writeSession(w, http.StatusOK, sess)
	}
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(RefreshCookie); err == nil {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			h.log.Error("logout failed", "err", err)
		}
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

type meResponse struct {
	User    User         `json:"user"`
	Profile *profileView `json:"profile"`
}

type profileView struct {
	ExamID           *string `json:"examId"`
	EducationLevelID *string `json:"educationLevelId"`
	TrackID          *string `json:"trackId"`
	TargetExamDate   *string `json:"targetExamDate"`
	DailyMinutes     *int32  `json:"dailyMinutes"`
	TimeZone         string  `json:"timeZone"`
	Language         string  `json:"language"`
	LeaderboardOptIn bool    `json:"leaderboardOptIn"`
	OnboardingStep   string  `json:"onboardingStep"`
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p, _ := FromContext(r.Context())
	u, prof, err := h.svc.Me(r.Context(), p.UserID)
	if err != nil {
		h.log.Error("load current user failed", "err", err)
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Please log in again.")
		return
	}
	httpx.JSON(w, http.StatusOK, meResponse{User: u, Profile: toProfileView(prof)})
}

func toProfileView(p store.StudentProfile) *profileView {
	if p.UserID.String() == "00000000-0000-0000-0000-000000000000" {
		return nil
	}
	v := &profileView{TimeZone: p.TimeZone, Language: p.Language, LeaderboardOptIn: p.LeaderboardOptIn, OnboardingStep: p.OnboardingStep}
	if p.ExamID.Valid {
		s := p.ExamID.UUID.String()
		v.ExamID = &s
	}
	if p.EducationLevelID.Valid {
		s := p.EducationLevelID.UUID.String()
		v.EducationLevelID = &s
	}
	if p.TrackID.Valid {
		s := p.TrackID.UUID.String()
		v.TrackID = &s
	}
	if p.TargetExamDate.Valid {
		s := p.TargetExamDate.Time.Format("2006-01-02")
		v.TargetExamDate = &s
	}
	if p.DailyMinutes.Valid {
		v.DailyMinutes = &p.DailyMinutes.Int32
	}
	return v
}

func (h *Handler) writeSession(w http.ResponseWriter, status int, s *Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookie,
		Value:    s.RefreshToken,
		Path:     refreshCookiePath,
		Expires:  s.RefreshExpiresAt,
		MaxAge:   int(time.Until(s.RefreshExpiresAt).Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
	httpx.JSON(w, status, sessionResponse{AccessToken: s.AccessToken, AccessTokenExpiresAt: s.AccessExpiresAt, User: s.User})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: RefreshCookie, Value: "", Path: refreshCookiePath, MaxAge: -1,
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func clientOf(r *http.Request) Client {
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	return Client{UserAgent: r.UserAgent(), IP: ip}
}
