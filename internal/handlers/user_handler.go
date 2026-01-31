package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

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
