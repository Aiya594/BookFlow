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

// Login POST /api/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	//email := r.URL.Query().Get("email")
	//password := r.URL.Query().Get("password")

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid json", "error", err)
		sendError(w, err)
		return
	}
	token, user, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.logger.Error("failed to login", "error", err)
		sendError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]any{
		"access_token": token,
		"name":         user.Name,
		"email":        user.Email,
		"role":         user.Role,
		"lang":         user.Lang,
	})
	if err != nil {
		h.logger.Error("couldnt send meassage", "error", err)
		sendError(w, err)
		return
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
	case errors.Is(err, repositories.ErrUserNotFound) ||
		errors.Is(err, repositories.ErrServiceNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, services.ErrInvalidPassword):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, services.ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, repositories.ErrServiceNotFound) ||
		errors.Is(err, repositories.ErrSlotNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, repositories.ErrSlotLocked):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}
