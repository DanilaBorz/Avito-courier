package deliveries

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	"service-courier/internal/service"

	"go.uber.org/zap"
)

const requestTimeout = 1 * time.Second

type DeliveriesHandler struct {
	usecase service.DeliveryUsecase
	logger  *zap.Logger
}

func NewDeliveriesHandler(uc service.DeliveryUsecase, logger *zap.Logger) *DeliveriesHandler {
	return &DeliveriesHandler{
		usecase: uc,
		logger:  logger,
	}
}

func (h *DeliveriesHandler) Assign(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	in, err := h.parseAssignRequest(r)
	if err != nil {
		h.writeAssignParseError(w, err)
		return
	}

	d, c, err := h.usecase.Assign(ctx, in.OrderID, time.Now().UTC())
	if err != nil {
		h.writeAssignDomainError(w, err)
		return
	}

	out := h.deliveryToAssignResponse(d, c)
	writeJSON(w, http.StatusOK, out)
}

func (h *DeliveriesHandler) Unassign(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	in, err := h.parseUnassignRequest(r)
	if err != nil {
		h.writeUnassignParseError(w, err)
		return
	}

	courierID, err := h.usecase.Unassign(ctx, in.OrderID)
	if err != nil {
		h.writeUnassignDomainError(w, err)
		return
	}

	out := h.unassignToResponse(in.OrderID, courierID)
	writeJSON(w, http.StatusOK, out)
}

func (h *DeliveriesHandler) parseAssignRequest(r *http.Request) (assignRequest, error) {
	var in assignRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return assignRequest{}, apperr.ErrValidation
	}
	if in.OrderID == "" {
		return assignRequest{}, apperr.ErrValidation
	}
	return in, nil
}

func (h *DeliveriesHandler) parseUnassignRequest(r *http.Request) (unassignRequest, error) {
	var in unassignRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return unassignRequest{}, apperr.ErrValidation
	}
	if in.OrderID == "" {
		return unassignRequest{}, apperr.ErrValidation
	}
	return in, nil
}

func (h *DeliveriesHandler) writeAssignParseError(w http.ResponseWriter, err error) {
	h.logger.Warn("assign parse failed", zap.Error(err))
	http.Error(w, "bad json", http.StatusBadRequest)
}

func (h *DeliveriesHandler) writeAssignDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperr.ErrValidation):
		h.logger.Info("assign validation failed", zap.Error(err))
		http.Error(w, "validation failed", http.StatusBadRequest)
	case errors.Is(err, apperr.ErrConflict):
		h.logger.Info("assign failed: no couriers available", zap.Error(err))
		http.Error(w, "no available couriers", http.StatusConflict)
	default:
		h.logger.Error("assign internal error", zap.Error(err))
		http.Error(w, "assign failed", http.StatusInternalServerError)
	}
}

func (h *DeliveriesHandler) writeUnassignParseError(w http.ResponseWriter, err error) {
	h.logger.Warn("unassign parse failed", zap.Error(err))
	http.Error(w, "bad json", http.StatusBadRequest)
}

func (h *DeliveriesHandler) writeUnassignDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperr.ErrValidation):
		h.logger.Info("unassign validation failed", zap.Error(err))
		http.Error(w, "validation failed", http.StatusBadRequest)
	case errors.Is(err, apperr.ErrNotFound):
		h.logger.Info("unassign: order not found", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	default:
		h.logger.Error("unassign internal error", zap.Error(err))
		http.Error(w, "unassign failed", http.StatusInternalServerError)
	}
}

func (h *DeliveriesHandler) deliveryToAssignResponse(d domain.Delivery, c domain.Courier) assignResponse {
	return assignResponse{
		CourierID:     c.ID,
		OrderID:       d.OrderID,
		TransportType: string(c.TransportType),
		DeadlineISO:   d.Deadline.UTC().Format(time.RFC3339),
	}
}

func (h *DeliveriesHandler) unassignToResponse(orderID string, courierID int64) unassignResponse {
	return unassignResponse{
		OrderID:   orderID,
		Status:    "unassigned",
		CourierID: courierID,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
