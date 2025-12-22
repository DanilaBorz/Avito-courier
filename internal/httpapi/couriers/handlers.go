package couriers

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
	"service-courier/internal/service"
)

const requestTimeout = 1 * time.Second

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type CouriersHandler struct {
	usecase service.CouriersUsecase
	logger  Logger
}

func NewCouriersHandler(uc service.CouriersUsecase, logger Logger) *CouriersHandler {
	return &CouriersHandler{
		usecase: uc,
		logger:  logger,
	}
}

func (h *CouriersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	_, p := path.Split(r.URL.Path)
	id, err := strconv.ParseInt(p, 10, 64)
	if err != nil || id <= 0 {
		h.logger.Info("invalid id format", "path_param", p)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	c, err := h.usecase.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			h.logger.Info("courier is not found", "id", id)
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		default:
			h.logger.Error("get courier ", "id", id, err)
			http.Error(w, "get ", http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, toCourierResponse(c))
}

func (h *CouriersHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	cs, err := h.usecase.List(ctx)
	if err != nil {
		h.logger.Error("list couriers ", err)
		http.Error(w, " to list", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, toCourierResponseSlice(cs))
}

func (h *CouriersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in CreateCourierRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.logger.Warn("can't decode json", err)
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := in.Validate(); err != nil {
		h.logger.Info("create courier validation ", err)
		http.Error(w, "validation ", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	c, err := h.usecase.Create(ctx, in.Name, in.Phone, in.Status, in.TransportType)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			h.logger.Info("validation ", err)
			http.Error(w, "validation ", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrConflict):
			h.logger.Info("courier conflict", "phone", in.Phone)
			http.Error(w, "phone already exists", http.StatusConflict)
		default:
			h.logger.Error(" to create courier", err)
			http.Error(w, "create ", http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusCreated, toCourierResponse(*c))
}

func (h *CouriersHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in UpdateCourierRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.logger.Warn("can't decode json", err)
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := in.Validate(); err != nil {
		h.logger.Info("update validation ", err)
		http.Error(w, "validation ", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	updated, err := h.usecase.Update(ctx, in.ID, in.Name, in.Phone, in.Status, in.TransportType)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			h.logger.Info("validation ", err)
			http.Error(w, "validation ", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrNotFound):
			h.logger.Info("courier is not found for update", "id", in.ID)
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		case errors.Is(err, apperr.ErrConflict):
			h.logger.Info("courier update conflict", "id", in.ID)
			http.Error(w, "phone already exists", http.StatusConflict)
		default:
			h.logger.Error("update courier ", "id", in.ID, err)
			http.Error(w, "update ", http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, toCourierResponse(*updated))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func toCourierResponse(c domain.Courier) courierResponse {
	return courierResponse{
		ID:            c.ID,
		Name:          c.Name,
		Phone:         c.Phone,
		Status:        c.Status,
		TransportType: string(c.TransportType),
	}
}

func toCourierResponseSlice(list []domain.Courier) []courierResponse {
	out := make([]courierResponse, 0, len(list))
	for _, c := range list {
		out = append(out, toCourierResponse(c))
	}
	return out
}
