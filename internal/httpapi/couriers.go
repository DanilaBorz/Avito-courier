package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"service-courier/internal/domain"
	"service-courier/internal/storage"
)

type CouriersHandler struct {
	Repo *storage.Repository
}

func (h *CouriersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	_, p := path.Split(r.URL.Path)
	id, err := strconv.ParseInt(p, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	c, err := h.Repo.GetCourier(ctx, id)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *CouriersHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	cs, err := h.Repo.ListCouriers(ctx)
	if err != nil {
		http.Error(w, "failed to list", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

var phoneRx = regexp.MustCompile(`^(?:\+7|8)\d{10}$`)

var nameRx = regexp.MustCompile(`^[A-Za-zА-Яа-яЁё][A-Za-zА-Яа-яЁё \-]{1,49}$`)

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
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Status = strings.TrimSpace(in.Status)

	if in.Name == "" || in.Phone == "" || in.Status == "" ||
		!nameRx.MatchString(in.Name) ||
		!phoneRx.MatchString(in.Phone) ||
		!validStatus(in.Status) {
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}
	c := &domain.Courier{Name: in.Name, Phone: in.Phone, Status: in.Status}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := h.Repo.CreateCourier(ctx, c)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
			strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "phone already exists", http.StatusConflict)
			return
		}
		http.Error(w, "create failed", http.StatusInternalServerError)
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
	if in.ID <= 0 {
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}
	if in.Name == nil && in.Phone == nil && in.Status == nil {
		http.Error(w, "nothing to update", http.StatusBadRequest)
		return
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if !nameRx.MatchString(name) {
			http.Error(w, "validation failed", http.StatusBadRequest)
			return
		}
		in.Name = &name
	}
	if in.Phone != nil {
		phone := strings.TrimSpace(*in.Phone)
		if !phoneRx.MatchString(phone) {
			http.Error(w, "validation failed", http.StatusBadRequest)
			return
		}
		in.Phone = &phone
	}
	if in.Status != nil {
		status := strings.TrimSpace(*in.Status)
		if !validStatus(status) {
			http.Error(w, "validation failed", http.StatusBadRequest)
			return
		}
		in.Status = &status
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	updated, err := h.Repo.UpdateCourierPartial(ctx, in.ID, in.Name, in.Phone, in.Status)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		case errors.Is(err, storage.ErrPhoneConflict):
			http.Error(w, "phone already exists", http.StatusConflict)
			return
		default:
			http.Error(w, "update failed", http.StatusInternalServerError)
			return
		}
	}

	writeJSON(w, http.StatusOK, updated)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func validStatus(s string) bool {
	switch s {
	case "available", "busy", "paused":
		return true
	default:
		return false
	}
}
