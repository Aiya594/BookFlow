package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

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

	// TODO: Email verification disabled - uncomment verification_required: true to re-enable
	err = json.NewEncoder(w).Encode(map[string]any{
		"message": "registered",
		// "verification_required": true,
	})
	if err != nil {
		h.logger.Error("couldnt send meassage", "error", err)
		sendError(w, err)
	}

}

// TODO: Email verification disabled - uncomment to re-enable
// VerifyEmail POST /api/v1/auth/verify
// func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
// 	var req struct {
// 		Email string `json:"email"`
// 		Code  string `json:"code"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		h.logger.Error("invalid json", "error", err)
// 		sendError(w, err)
// 		return
// 	}
// 	if err := h.svc.VerifyEmail(r.Context(), req.Email, req.Code); err != nil {
// 		h.logger.Error("email verification failed", "error", err)
// 		sendError(w, err)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	_ = json.NewEncoder(w).Encode(map[string]any{"message": "verified"})
// }

// TODO: Email verification disabled - uncomment to re-enable
// ResendVerification POST /api/v1/auth/resend-verification
// func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
// 	var req struct {
// 		Email string `json:"email"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		h.logger.Error("invalid json", "error", err)
// 		sendError(w, err)
// 		return
// 	}
// 	if err := h.svc.ResendVerification(r.Context(), req.Email); err != nil {
// 		h.logger.Error("resend verification failed", "error", err)
// 		sendError(w, err)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	_ = json.NewEncoder(w).Encode(map[string]any{"message": "sent"})
// }

// Login POST /api/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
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
		"language":     user.Lang,
	})
	if err != nil {
		h.logger.Error("couldnt send meassage", "error", err)
		sendError(w, err)
		return
	}
}

// POST /api/auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}
