package admin

import (
	"net/http"
	"slices"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/auth"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
	"github.com/abhishekatirath/claudetestwebsite/backend/internal/store"
)

// Day 46: users and roles. Students are never deleted from here; an admin
// can suspend an account, which also signs it out everywhere.
func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1, 1, 1000)
	rows, err := store.New(h.pool).AdminListUsers(r.Context(), store.AdminListUsersParams{
		Q: r.URL.Query().Get("q"), Lim: 50, Off: int32((page - 1) * 50)})
	if err != nil {
		h.fail(w, "list users", err)
		return
	}
	type user struct {
		ID          string   `json:"id"`
		Email       string   `json:"email"`
		DisplayName string   `json:"displayName"`
		Status      string   `json:"status"`
		Roles       []string `json:"roles"`
		CreatedAt   string   `json:"createdAt"`
		LastLoginAt *string  `json:"lastLoginAt"`
	}
	out := make([]user, 0, len(rows))
	for _, u := range rows {
		x := user{ID: u.ID.String(), Email: u.Email, DisplayName: u.DisplayName, Status: u.Status, Roles: u.Roles,
			CreatedAt: u.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")}
		if u.LastLoginAt != nil {
			s := u.LastLoginAt.UTC().Format("2006-01-02T15:04:05Z")
			x.LastLoginAt = &s
		}
		out = append(out, x)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out, "page": page})
}

var staffRoles = []string{auth.RoleAuthor, auth.RoleReviewer, auth.RoleAdmin}

func (h *Handler) setRoles(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "set roles", err)
		return
	}
	var in struct {
		Roles []string `json:"roles"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	for _, role := range in.Roles {
		if !slices.Contains(staffRoles, role) {
			httpx.ValidationError(w, map[string]string{"roles": "Roles can be author, reviewer and admin. Everyone keeps student."})
			return
		}
	}
	if id == me(r) && !slices.Contains(in.Roles, auth.RoleAdmin) {
		httpx.Error(w, http.StatusConflict, "own_admin", "You cannot remove your own admin role. Ask another admin.")
		return
	}
	var roles []string
	err = h.tx(r.Context(), func(q *store.Queries) error {
		if n, err := q.AdminUserExists(r.Context(), id); err != nil || n == 0 {
			if err == nil {
				err = &httpErr{http.StatusNotFound, "user_not_found", "User not found."}
			}
			return err
		}
		if err := q.AdminDeleteUserRoles(r.Context(), id); err != nil {
			return err
		}
		for _, role := range in.Roles {
			if err := q.AdminGrantRole(r.Context(), store.AdminGrantRoleParams{UserID: id, GrantedBy: nullUUID(me(r)), Role: role}); err != nil {
				return err
			}
		}
		// Role changes take effect at the next sign-in; end the old sessions now.
		if err := q.RevokeAllUserTokens(r.Context(), id); err != nil {
			return err
		}
		var err error
		if roles, err = q.AdminGetUserRoles(r.Context(), id); err != nil {
			return err
		}
		return audit(r.Context(), q, me(r), "user.roles", "user", id.String(), map[string]any{"roles": roles})
	})
	if err != nil {
		h.fail(w, "set roles", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "roles": roles})
}

func (h *Handler) setUserStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		h.fail(w, "set status", err)
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "suspended" {
		httpx.ValidationError(w, map[string]string{"status": "Choose active or suspended."})
		return
	}
	if id == me(r) {
		httpx.Error(w, http.StatusConflict, "own_account", "You cannot suspend your own account.")
		return
	}
	err = h.tx(r.Context(), func(q *store.Queries) error {
		n, err := q.AdminSetUserStatus(r.Context(), store.AdminSetUserStatusParams{ID: id, Status: in.Status})
		if err != nil {
			return err
		}
		if n == 0 {
			return &httpErr{http.StatusNotFound, "user_not_found", "User not found."}
		}
		if in.Status == "suspended" {
			if err := q.RevokeAllUserTokens(r.Context(), id); err != nil {
				return err
			}
		}
		return audit(r.Context(), q, me(r), "user.status", "user", id.String(), in)
	})
	if err != nil {
		h.fail(w, "set status", err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "status": in.Status})
}
