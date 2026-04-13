package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
)

type ServiceHandler struct {
	svc services.ServiceSVC
}

func NewServiceHandler(svc services.ServiceSVC) *ServiceHandler {
	return &ServiceHandler{svc: svc}
}

// POST /api/v1/services (provider)
func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var in services.CreateServiceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	s, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(s)
}

// GET /api/v1/services
func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	f := parseServiceFilter(r)

	items, err := h.svc.List(r.Context(), f)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
}

// GET /api/v1/services/{id}
func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	s, err := h.svc.Get(r.Context(), id)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

// PATCH /api/v1/services/{id} (provider owner)
func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := parseIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var in services.UpdateServiceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	s, err := h.svc.Update(r.Context(), userID, id, in)
	if err != nil {
		sendError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

// DELETE /api/v1/services/{id} (provider owner)
func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := parseIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		sendError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

//helpers

func parseIDFromPath(r *http.Request) (int64, error) {

	idStr := r.PathValue("id")
	return strconv.ParseInt(idStr, 10, 64)
}

func parseServiceFilter(r *http.Request) *models.ServiceFilter {
	q := r.URL.Query()
	f := &models.ServiceFilter{}

	if s := q.Get("q"); s != "" {
		f.Query = &s
	}
	if s := q.Get("type"); s != "" {
		f.Type = &s
	}
	if s := q.Get("location"); s != "" {
		f.Location = &s
	}
	if s := q.Get("provider_id"); s != "" {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			f.ProviderID = &v
		}
	}
	if s := q.Get("min_price"); s != "" {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			f.MinPrice = &v
		}
	}
	if s := q.Get("max_price"); s != "" {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			f.MaxPrice = &v
		}
	}

	limit := 20
	offset := 0
	if s := q.Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			limit = v
		}
	}
	if s := q.Get("offset"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			offset = v
		}
	}
	f.Limit = limit
	f.Offset = offset

	return f
}
