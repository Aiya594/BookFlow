package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
)

type AuthHandler struct {
	svc    services.AuthSVC
	logger *slog.Logger
	ctx    context.Context
}

func NewAuthHandler(svc services.AuthSVC, logger *slog.Logger, ctx context.Context) *AuthHandler {
	return &AuthHandler{
		svc:    svc,
		logger: logger,
		ctx:    ctx,
	}
}

// Register POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("failed to read request body", "error", err)
		sendError(w, err)
		return
	}
	defer r.Body.Close()

	var req services.RegisterInputs
	if err := json.Unmarshal(body, &req); err != nil {
		h.logger.Error("invalid json", "error", err)
		sendError(w, err)
		return
	}

	err = h.svc.Register(r.Context(), &req)
	if err != nil {
		h.logger.Error("register failed", "error", err)
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(map[string]any{
		"message": "registered",
	})
	if err != nil {
		h.logger.Error("couldnt send meassage", "error", err)
		sendError(w, err)
	}
}

func sendError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, repositories.ErrUserAlreadyExists):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

}
