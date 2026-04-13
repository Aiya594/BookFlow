package handlers

import (
	"errors"
	"net/http"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
)

func sendError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput) ||
		errors.Is(err, services.ErrInvalidTransition):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, repositories.ErrUserAlreadyExists) ||
		errors.Is(err, repositories.ErrSlotLocked) ||
		errors.Is(err, repositories.ErrSlotDuplicateStart) ||
		errors.Is(err, services.ErrSlotNotAvailable) ||
		errors.Is(err, services.ErrSlotMismatch) ||
		errors.Is(err, services.ErrDuplicateService) ||
		errors.Is(err, services.ErrHaveBookings):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case errors.Is(err, repositories.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, services.ErrInvalidPassword):
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	case errors.Is(err, services.ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case errors.Is(err, services.ErrEmailNotVerified):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case errors.Is(err, services.ErrVerificationInvalid) || errors.Is(err, services.ErrVerificationExpired):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return

	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}
