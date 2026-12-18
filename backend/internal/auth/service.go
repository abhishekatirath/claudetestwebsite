package auth

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Errors the handler turns into HTTP responses.
var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrInvalidRefresh     = errors.New("invalid refresh token")
	ErrInviteRequired     = errors.New("a valid invite code is required")
)

// Service implements registration, login and sessions.
type Service struct {
	pool       *pgxpool.Pool
	tokens     *TokenIssuer
	pw         PasswordParams
	refreshTTL time.Duration
	now        func() time.Time
	dummyHash  string
	// InviteOnly makes Register require an unused, unexpired invite code.
	InviteOnly bool
}

// NewService builds the auth service. pw may be zero to use defaults.
func NewService(pool *pgxpool.Pool, tokens *TokenIssuer, refreshTTL time.Duration, pw PasswordParams) (*Service, error) {
	if pw == (PasswordParams{}) {
		pw = DefaultPasswordParams
	}
	// Used when an email is unknown, so login takes the same time either way
	// and does not reveal which emails are registered.
	dummy, err := HashPassword("not-a-real-password-"+uuid.NewString(), pw)
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, tokens: tokens, pw: pw, refreshTTL: refreshTTL, now: time.Now, dummyHash: dummy}, nil
}

// User is the safe public view of an account.
type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	DisplayName   string    `json:"displayName"`
	Roles         []string  `json:"roles"`
	EmailVerified bool      `json:"emailVerified"`
	CreatedAt     time.Time `json:"createdAt"`
}

// Session is what a successful login or refresh returns.
type Session struct {
	User             User
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// Client describes where a request came from (stored with refresh tokens).
type Client struct {
	UserAgent string
	IP        string
}

// Register creates a student account and signs them in.
func (s *Service) Register(ctx context.Context, email, password, displayName, inviteCode string, c Client) (*Session, error) {
	hash, err := HashPassword(password, s.pw)
	if err != nil {
		return nil, err
	}
	var sess *Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		u, err := q.CreateUser(ctx, store.CreateUserParams{Email: normaliseEmail(email), PasswordHash: hash, DisplayName: displayName})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrEmailTaken
			}
			return err
		}
		if s.InviteOnly {
			code := strings.ToUpper(strings.TrimSpace(inviteCode))
			n, err := q.UseInviteCode(ctx, code)
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrInviteRequired
			}
			if err := q.SetUserInviteCode(ctx, store.SetUserInviteCodeParams{ID: u.ID, InviteCode: pgtype.Text{String: code, Valid: true}}); err != nil {
				return err
			}
		}
		if err := q.AddUserRole(ctx, store.AddUserRoleParams{UserID: u.ID, RoleCode: RoleStudent}); err != nil {
			return err
		}
		if err := q.CreateStudentProfile(ctx, u.ID); err != nil {
			return err
		}
		if err := q.InsertAuditLog(ctx, store.InsertAuditLogParams{
			ActorID: uuid.NullUUID{UUID: u.ID, Valid: true}, Action: "user.register", Entity: "user",
			EntityID: pgtype.Text{String: u.ID.String(), Valid: true},
		}); err != nil {
			return err
		}
		sess, err = s.startSession(ctx, q, u, []string{RoleStudent}, uuid.New(), c)
		return err
	})
	return sess, err
}

// Login checks credentials and starts a new session.
func (s *Service) Login(ctx context.Context, email, password string, c Client) (*Session, error) {
	q := store.New(s.pool)
	u, err := q.GetUserByEmail(ctx, normaliseEmail(email))
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(password, s.dummyHash)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	ok, err := VerifyPassword(password, u.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}
	if u.Status != "active" {
		return nil, ErrAccountDisabled
	}
	roles, err := q.ListUserRoles(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	if err := q.TouchLastLogin(ctx, u.ID); err != nil {
		return nil, err
	}
	return s.startSession(ctx, q, u, roles, uuid.New(), c)
}

// Refresh swaps a valid refresh token for a new access token and a new
// refresh token (rotation). Re-using an old token revokes the whole session
// family, which protects against stolen tokens.
func (s *Service) Refresh(ctx context.Context, raw string, c Client) (*Session, error) {
	if raw == "" {
		return nil, ErrInvalidRefresh
	}
	var sess *Session
	reused := uuid.Nil
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		old, err := q.GetRefreshTokenByHash(ctx, HashRefreshToken(raw))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidRefresh
		}
		if err != nil {
			return err
		}
		if old.RevokedAt != nil {
			reused = old.FamilyID
			return ErrInvalidRefresh
		}
		if !s.now().Before(old.ExpiresAt) {
			return ErrInvalidRefresh
		}
		u, err := q.GetUserByID(ctx, old.UserID)
		if err != nil {
			return err
		}
		if u.Status != "active" {
			reused = old.FamilyID
			return ErrAccountDisabled
		}
		roles, err := q.ListUserRoles(ctx, u.ID)
		if err != nil {
			return err
		}
		sess, err = s.startSession(ctx, q, u, roles, old.FamilyID, c)
		if err != nil {
			return err
		}
		newTok, err := q.GetRefreshTokenByHash(ctx, HashRefreshToken(sess.RefreshToken))
		if err != nil {
			return err
		}
		n, err := q.RevokeRefreshToken(ctx, store.RevokeRefreshTokenParams{ID: old.ID, ReplacedBy: uuid.NullUUID{UUID: newTok.ID, Valid: true}})
		if err != nil {
			return err
		}
		if n == 0 { // another request used this token at the same moment
			reused = old.FamilyID
			return ErrInvalidRefresh
		}
		return nil
	})
	if reused != uuid.Nil {
		// Outside the rolled-back transaction, so the revocation sticks.
		if rerr := store.New(s.pool).RevokeTokenFamily(ctx, reused); rerr != nil {
			return nil, rerr
		}
	}
	return sess, err
}

// Logout revokes the given refresh token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	q := store.New(s.pool)
	t, err := q.GetRefreshTokenByHash(ctx, HashRefreshToken(raw))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = q.RevokeRefreshToken(ctx, store.RevokeRefreshTokenParams{ID: t.ID})
	return err
}

// Me returns the current user's account and profile.
func (s *Service) Me(ctx context.Context, id uuid.UUID) (User, store.StudentProfile, error) {
	q := store.New(s.pool)
	u, err := q.GetUserByID(ctx, id)
	if err != nil {
		return User{}, store.StudentProfile{}, err
	}
	roles, err := q.ListUserRoles(ctx, id)
	if err != nil {
		return User{}, store.StudentProfile{}, err
	}
	p, err := q.GetStudentProfile(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, store.StudentProfile{}, err
	}
	return toUser(u, roles), p, nil
}

func (s *Service) startSession(ctx context.Context, q *store.Queries, u store.User, roles []string, family uuid.UUID, c Client) (*Session, error) {
	access, accessExp, err := s.tokens.Issue(u.ID, roles)
	if err != nil {
		return nil, err
	}
	raw, hash, err := NewRefreshToken()
	if err != nil {
		return nil, err
	}
	refreshExp := s.now().Add(s.refreshTTL)
	params := store.InsertRefreshTokenParams{
		UserID: u.ID, FamilyID: family, TokenHash: hash, ExpiresAt: refreshExp,
		UserAgent: pgtype.Text{String: truncate(c.UserAgent, 300), Valid: c.UserAgent != ""},
	}
	if ip, err := netip.ParseAddr(c.IP); err == nil {
		params.Ip = &ip
	}
	if _, err := q.InsertRefreshToken(ctx, params); err != nil {
		return nil, err
	}
	return &Session{User: toUser(u, roles), AccessToken: access, AccessExpiresAt: accessExp, RefreshToken: raw, RefreshExpiresAt: refreshExp}, nil
}

func toUser(u store.User, roles []string) User {
	return User{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Roles: roles, EmailVerified: u.EmailVerifiedAt != nil, CreatedAt: u.CreatedAt}
}

func normaliseEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
