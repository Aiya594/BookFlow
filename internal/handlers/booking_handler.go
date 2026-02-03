package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
)

type BookingHandler struct {
	svc    services.BookingSVC
	logger *slog.Logger
}

func NewBookingHandler(svc services.BookingSVC, logger *slog.Logger) *BookingHandler {
	return &BookingHandler{svc: svc, logger: logger}
}

// POST /api/v1/bookings
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	clientID, ok := middleware.UserIDFromContext(r.Context())
	log := h.logger.With("layer", "handler", "op", "booking.create", "client_id", clientID)

	if !ok || clientID <= 0 {
		log.Info("unauthorized", "duration", time.Since(start))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		ServiceID int64 `json:"service_id"`
		SlotID    int64 `json:"slot_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Info("invalid body", "err", err, "duration", time.Since(start))
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	log = log.With("service_id", req.ServiceID, "slot_id", req.SlotID)

	booking, err := h.svc.Create(r.Context(), clientID, req.ServiceID, req.SlotID)
	if err != nil {
		log.Info("create failed", "err", err, "duration", time.Since(start))
		sendError(w, err)
		return
	}

	log.Info("created", "booking_id", booking.ID, "duration", time.Since(start))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(booking)
}

// GET /api/v1/bookings/me
func (h *BookingHandler) GetMy(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	clientID, ok := middleware.UserIDFromContext(r.Context())
	log := h.logger.With("layer", "handler", "op", "booking.get_my", "client_id", clientID)

	if !ok || clientID <= 0 {
		log.Info("unauthorized", "duration", time.Since(start))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	list, err := h.svc.GetMy(r.Context(), clientID)
	if err != nil {
		log.Error("get my failed", "err", err, "duration", time.Since(start))
		http.Error(w, "failed to fetch bookings", http.StatusInternalServerError)
		return
	}

	log.Info("ok", "count", len(list), "duration", time.Since(start))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

// GET /api/v1/provider/bookings
func (h *BookingHandler) GetForProvider(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	providerID, ok := middleware.ProviderIDFromContext(r.Context())
	log := h.logger.With("layer", "handler", "op", "booking.get_for_provider", "provider_id", providerID)

	if !ok || providerID <= 0 {
		log.Info("unauthorized", "duration", time.Since(start))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	list, err := h.svc.GetForProvider(r.Context(), providerID)
	if err != nil {
		log.Error("get for provider failed", "err", err, "duration", time.Since(start))
		http.Error(w, "failed to fetch bookings", http.StatusInternalServerError)
		return
	}

	log.Info("ok", "count", len(list), "duration", time.Since(start))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

// PUT /api/v1/bookings/{id}/status
func (h *BookingHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	providerID, ok := middleware.ProviderIDFromContext(r.Context())

	idStr := r.PathValue("id")
	bookingID, parseErr := strconv.ParseInt(idStr, 10, 64)

	log := h.logger.With("layer", "handler", "op", "booking.update_status", "provider_id", providerID, "booking_id", bookingID)

	if !ok || providerID <= 0 {
		log.Info("unauthorized", "duration", time.Since(start))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if parseErr != nil {
		log.Info("invalid booking id", "err", parseErr, "raw_id", idStr, "duration", time.Since(start))
		http.Error(w, "invalid booking id", http.StatusBadRequest)
		return
	}

	var req struct {
		Status models.BookStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Info("invalid body", "err", err, "duration", time.Since(start))
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	log = log.With("new_status", string(req.Status))

	if err := h.svc.UpdateStatus(r.Context(), providerID, bookingID, req.Status); err != nil {
		log.Info("update status failed", "err", err, "duration", time.Since(start))
		sendError(w, err)
		return
	}

	log.Info("updated", "duration", time.Since(start))
	w.WriteHeader(http.StatusOK)
}

// POST /api/v1/provider/bookings
func (h *BookingHandler) CreateForClient(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	providerID, ok := middleware.ProviderIDFromContext(r.Context())
	log := h.logger.With("layer", "handler", "op", "booking.create_for_client", "provider_id", providerID)

	if !ok || providerID <= 0 {
		log.Info("unauthorized", "duration", time.Since(start))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		ServiceID   int64  `json:"service_id"`
		SlotID      int64  `json:"slot_id"`
		ClientEmail string `json:"client_email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Info("invalid body", "err", err, "duration", time.Since(start))
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	log = log.With("service_id", req.ServiceID, "slot_id", req.SlotID, "client_email", req.ClientEmail)

	booking, err := h.svc.CreateForClientByEmail(r.Context(), providerID, req.ServiceID, req.SlotID, req.ClientEmail)
	if err != nil {
		log.Info("create failed", "err", err, "duration", time.Since(start))
		sendError(w, err)
		return
	}

	log.Info("created", "booking_id", booking.ID, "duration", time.Since(start))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(booking)
}

func (h *BookingHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	clientID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || clientID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := r.PathValue("id") // Go 1.22+ mux pattern {id}
	bookingID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || bookingID <= 0 {
		http.Error(w, "invalid booking id", http.StatusBadRequest)
		return
	}

	b, err := h.svc.ConfirmBooking(r.Context(), clientID, bookingID)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(b)
	if err != nil {
		sendError(w, err)
		return
	}
}
