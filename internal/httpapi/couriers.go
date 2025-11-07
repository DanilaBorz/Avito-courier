package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"strconv"

	"service-courier/internal/apperr"
	"service-courier/internal/service"
)

type CouriersHandler struct {
	SVC service.CouriersUsecase
}

func (h *CouriersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	_, p := path.Split(r.URL.Path)
	id, err := strconv.ParseInt(p, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	c, err := h.SVC.GetByID(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			http.Error(w, "invalid id", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		default:
			http.Error(w, "get failed", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *CouriersHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	cs, err := h.SVC.List(r.Context())
	if err != nil {
		http.Error(w, "failed to list", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (h *CouriersHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Name   string `json:"name"`
		Phone  string `json:"phone"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	c, err := h.SVC.Create(r.Context(), in.Name, in.Phone, in.Status)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			http.Error(w, "validation failed", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrConflict):
			http.Error(w, "phone already exists", http.StatusConflict)
		default:
			http.Error(w, "create failed", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *CouriersHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		ID     int64   `json:"id"`
		Name   *string `json:"name,omitempty"`
		Phone  *string `json:"phone,omitempty"`
		Status *string `json:"status,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	updated, err := h.SVC.Update(r.Context(), in.ID, in.Name, in.Phone, in.Status)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			http.Error(w, "validation failed", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		case errors.Is(err, apperr.ErrConflict):
			http.Error(w, "phone already exists", http.StatusConflict)
		default:
			http.Error(w, "update failed", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
