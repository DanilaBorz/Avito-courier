package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"strconv"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

const requestTimeout = 1 * time.Second

type couriersUsecase interface {
	GetByID(ctx context.Context, id int64) (domain.Courier, error)
	List(ctx context.Context) ([]domain.Courier, error)
	Create(ctx context.Context, name, phone, status string) (*domain.Courier, error)
	Update(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error)
}

type CouriersHandler struct {
	usecase couriersUsecase
}

func NewCouriersHandler(uc couriersUsecase) *CouriersHandler {
	return &CouriersHandler{usecase: uc}
}

func toCourierResponse(c domain.Courier) courierResponse {
	return courierResponse{
		ID:     c.ID,
		Name:   c.Name,
		Phone:  c.Phone,
		Status: c.Status,
	}
}

func toCourierResponseSlice(list []domain.Courier) []courierResponse {
	out := make([]courierResponse, 0, len(list))
	for _, c := range list {
		out = append(out, toCourierResponse(c))
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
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

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	c, err := h.usecase.GetByID(ctx, id)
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

	writeJSON(w, http.StatusOK, toCourierResponse(c))
}

func (h *CouriersHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	cs, err := h.usecase.List(ctx)
	if err != nil {
		http.Error(w, "failed to list", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, toCourierResponseSlice(cs))
}

func (h *CouriersHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var in CreateCourierRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := in.Validate(); err != nil {
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	c, err := h.usecase.Create(ctx, in.Name, in.Phone, in.Status)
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

	writeJSON(w, http.StatusCreated, toCourierResponse(*c))
}

func (h *CouriersHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var in UpdateCourierRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := in.Validate(); err != nil {
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	updated, err := h.usecase.Update(ctx, in.ID, in.Name, in.Phone, in.Status)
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

	writeJSON(w, http.StatusOK, toCourierResponse(*updated))
}
