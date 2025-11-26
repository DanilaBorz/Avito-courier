package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type deliveryUsecaseMock struct {
	assignFunc   func(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error)
	unassignFunc func(ctx context.Context, orderID string) (int64, error)
}

func (m *deliveryUsecaseMock) Assign(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error) {
	if m.assignFunc == nil {
		return domain.Delivery{}, domain.Courier{}, errors.New("not implemented")
	}
	return m.assignFunc(ctx, orderID, now)
}

func (m *deliveryUsecaseMock) Unassign(ctx context.Context, orderID string) (int64, error) {
	if m.unassignFunc == nil {
		return 0, errors.New("not implemented")
	}
	return m.unassignFunc(ctx, orderID)
}

func (m *deliveryUsecaseMock) StartOverdueWatcher(ctx context.Context, interval time.Duration) {
}

func TestDeliveriesHandler_Assign_WrongMethod(t *testing.T) {
	h := NewDeliveriesHandler(&deliveryUsecaseMock{})

	req := httptest.NewRequest(http.MethodGet, "/delivery/assign", nil)
	rr := httptest.NewRecorder()

	h.Assign(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestDeliveriesHandler_Assign_BadJSON(t *testing.T) {
	h := NewDeliveriesHandler(&deliveryUsecaseMock{})

	for _, body := range []string{"{bad json", `{"order_id":""}`} {
		req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
		rr := httptest.NewRecorder()

		h.Assign(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("body %q: expected %d, got %d", body, http.StatusBadRequest, rr.Code)
		}
	}
}

func TestDeliveriesHandler_Assign_UsecaseErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"conflict", apperr.ErrConflict, http.StatusConflict},
		{"generic", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			uc := &deliveryUsecaseMock{
				assignFunc: func(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error) {
					return domain.Delivery{}, domain.Courier{}, tt.err
				},
			}
			h := NewDeliveriesHandler(uc)

			req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(`{"order_id":"o-1"}`))
			rr := httptest.NewRecorder()

			h.Assign(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

func TestDeliveriesHandler_Assign_Success(t *testing.T) {
	now := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	d := domain.Delivery{
		ID:        1,
		OrderID:   "o-1",
		CourierID: 10,
		Deadline:  now.Add(5 * time.Minute),
	}
	c := domain.Courier{
		ID:            10,
		Status:        "busy",
		TransportType: domain.TransportScooter,
	}

	uc := &deliveryUsecaseMock{
		assignFunc: func(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error) {
			if orderID != "o-1" {
				t.Fatalf("unexpected orderID: %q", orderID)
			}
			return d, c, nil
		},
	}
	h := NewDeliveriesHandler(uc)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(`{"order_id":"o-1"}`))
	rr := httptest.NewRecorder()

	h.Assign(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var resp assignResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.CourierID != c.ID || resp.OrderID != d.OrderID || resp.TransportType != string(c.TransportType) {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.DeadlineISO == "" {
		t.Fatalf("expected non-empty deadline")
	}
}

func TestDeliveriesHandler_Unassign_WrongMethod(t *testing.T) {
	h := NewDeliveriesHandler(&deliveryUsecaseMock{})

	req := httptest.NewRequest(http.MethodGet, "/delivery/unassign", nil)
	rr := httptest.NewRecorder()

	h.Unassign(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestDeliveriesHandler_Unassign_BadJSON(t *testing.T) {
	h := NewDeliveriesHandler(&deliveryUsecaseMock{})

	for _, body := range []string{"{bad json", `{"order_id":""}`} {
		req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
		rr := httptest.NewRecorder()

		h.Unassign(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("body %q: expected %d, got %d", body, http.StatusBadRequest, rr.Code)
		}
	}
}

func TestDeliveriesHandler_Unassign_UsecaseErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"not_found", apperr.ErrNotFound, http.StatusNotFound},
		{"generic", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			uc := &deliveryUsecaseMock{
				unassignFunc: func(ctx context.Context, orderID string) (int64, error) {
					return 0, tt.err
				},
			}
			h := NewDeliveriesHandler(uc)

			req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(`{"order_id":"o-1"}`))
			rr := httptest.NewRecorder()

			h.Unassign(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

func TestDeliveriesHandler_Unassign_Success(t *testing.T) {
	uc := &deliveryUsecaseMock{
		unassignFunc: func(ctx context.Context, orderID string) (int64, error) {
			return 10, nil
		},
	}
	h := NewDeliveriesHandler(uc)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(`{"order_id":"o-1"}`))
	rr := httptest.NewRecorder()

	h.Unassign(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var resp unassignResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.OrderID != "o-1" || resp.Status != "unassigned" || resp.CourierID != 10 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
