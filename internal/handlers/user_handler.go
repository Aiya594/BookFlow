package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

type UserHandler struct {
	users  repositories.UserRepo
	logger *slog.Logger
}

func NewUserHandler(users repositories.UserRepo, logger *slog.Logger) *UserHandler {
	return &UserHandler{users: users, logger: logger}
}

// Me GET /api/v1/users/me
func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	u, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		sendError(w, err)
		return
	}

	resp := map[string]any{
		"id":       u.ID,
		"name":     u.Name,
		"email":    u.Email,
		"role":     u.Role,
		"language": u.Lang,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// AdminList GET /api/v1/admin/users?search=&limit=&offset=
func (h *UserHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := q.Get("search")

	limit := 50
	offset := 0
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = n
		}
	}

	users, err := h.users.List(r.Context(), search, limit, offset)
	if err != nil {
		sendError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(users))
	for _, u := range users {
		items = append(items, map[string]any{
			"id":             u.ID,
			"name":           u.Name,
			"email":          u.Email,
			"role":           u.Role,
			"language":       u.Lang,
			"email_verified": u.EmailVerified,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items":  items,
		"limit":  limit,
		"offset": offset,
	})
}

// AdminDelete DELETE /api/v1/admin/users/{id}
func (h *UserHandler) AdminDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	u, err := h.users.GetByID(r.Context(), id)
	if err != nil {
		sendError(w, err)
		return
	}
	if string(u.Role) == "admin" {
		http.Error(w, "cannot delete admin user", http.StatusForbidden)
		return
	}

	if err := h.users.DeleteByID(r.Context(), id); err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"message": "deleted"})
}
