package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/service"
)

type DeliveriesHandler struct {
	usecase service.DeliveryUsecase
}

func NewDeliveriesHandler(uc service.DeliveryUsecase) *DeliveriesHandler {
	return &DeliveriesHandler{usecase: uc}
}

func (h *DeliveriesHandler) Assign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var in assignRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OrderID == "" {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	d, c, err := h.usecase.Assign(ctx, in.OrderID, time.Now().UTC())
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			http.Error(w, "validation failed", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrConflict):
			http.Error(w, "no available couriers", http.StatusConflict)
		default:
			http.Error(w, "assign failed", http.StatusInternalServerError)
		}
		return
	}

	out := assignResponse{
		CourierID:     c.ID,
		OrderID:       d.OrderID,
		TransportType: string(c.TransportType),
		DeadlineISO:   d.Deadline.Format(time.RFC3339),
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *DeliveriesHandler) Unassign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var in unassignRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OrderID == "" {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	courierID, err := h.usecase.Unassign(ctx, in.OrderID)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrValidation):
			http.Error(w, "validation failed", http.StatusBadRequest)
		case errors.Is(err, apperr.ErrNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		default:
			http.Error(w, "unassign failed", http.StatusInternalServerError)
		}
		return
	}

	out := unassignResponse{
		OrderID:   in.OrderID,
		Status:    "unassigned",
		CourierID: courierID,
	}
	writeJSON(w, http.StatusOK, out)
}
