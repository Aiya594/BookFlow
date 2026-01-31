package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
)

type SlotHandler struct {
	svc services.SlotSVC
}

func NewSlotHandler(svc services.SlotSVC) *SlotHandler {
	return &SlotHandler{svc: svc}
}

func (h *SlotHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, err := parseServiceIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid service id", http.StatusBadRequest)
		return
	}

	var in services.CreateSlotInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	slot, err := h.svc.Create(r.Context(), userID, serviceID, in)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(slot)
}

func (h *SlotHandler) ListPublic(w http.ResponseWriter, r *http.Request) {
	serviceID, err := parseServiceIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid service id", http.StatusBadRequest)
		return
	}

	items, err := h.svc.ListPublic(r.Context(), serviceID)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
}

func (h *SlotHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, err := parseServiceIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid service id", http.StatusBadRequest)
		return
	}
	slotID, err := parseSlotIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid slot id", http.StatusBadRequest)
		return
	}

	var in services.UpdateSlotInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	slot, err := h.svc.Update(r.Context(), userID, serviceID, slotID, in)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(slot)
}

func (h *SlotHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, err := parseServiceIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid service id", http.StatusBadRequest)
		return
	}
	slotID, err := parseSlotIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid slot id", http.StatusBadRequest)
		return
	}

	if err := h.svc.Delete(r.Context(), userID, serviceID, slotID); err != nil {
		sendError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseServiceIDFromPath(r *http.Request) (int64, error) {
	s := r.PathValue("serviceId")
	if s == "" {
		s = r.PathValue("service_id")
	}
	return strconv.ParseInt(s, 10, 64)
}

func parseSlotIDFromPath(r *http.Request) (int64, error) {
	s := r.PathValue("slotId")
	if s == "" {
		s = r.PathValue("slot_id")
	}
	return strconv.ParseInt(s, 10, 64)
}
