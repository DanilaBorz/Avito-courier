package deliveries

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	"service-courier/internal/service/mocks"
)

type nopLogger struct{}

func (n *nopLogger) Debug(msg string, args ...any) {}
func (n *nopLogger) Info(msg string, args ...any)  {}
func (n *nopLogger) Warn(msg string, args ...any)  {}
func (n *nopLogger) Error(msg string, args ...any) {}

func TestDeliveriesHandler_Assign_OK(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	deadline := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

	delivery := domain.Delivery{
		OrderID:   "ord-1",
		CourierID: 10,
		Deadline:  deadline,
	}

	courier := domain.Courier{
		ID:            10,
		TransportType: domain.TransportScooter,
	}

	mockUC.
		On("Assign",
			mock.Anything,
			"ord-1",
			mock.AnythingOfType("time.Time"),
		).
		Return(delivery, courier, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var respBody map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&respBody))

	require.EqualValues(t, 10, respBody["courier_id"])
	require.Equal(t, "ord-1", respBody["order_id"])
	require.Equal(t, "scooter", respBody["transport_type"])
	require.Equal(t, deadline.Format(time.RFC3339), respBody["delivery_deadline"])

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Assign_BadJSON(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id":`

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Assign")
}

func TestDeliveriesHandler_Assign_EmptyOrderID(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": ""}`

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Assign")
}

func TestDeliveriesHandler_Assign_ValidationError(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Assign",
			mock.Anything,
			"ord-1",
			mock.AnythingOfType("time.Time"),
		).
		Return(domain.Delivery{}, domain.Courier{}, apperr.ErrValidation)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Assign_Conflict(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Assign",
			mock.Anything,
			"ord-1",
			mock.AnythingOfType("time.Time"),
		).
		Return(domain.Delivery{}, domain.Courier{}, apperr.ErrConflict)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusConflict, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Assign_UnexpectedError(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Assign",
			mock.Anything,
			"ord-1",
			mock.AnythingOfType("time.Time"),
		).
		Return(domain.Delivery{}, domain.Courier{}, errors.New("db down"))

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Assign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Unassign_OK(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-123"}`

	mockUC.
		On("Unassign",
			mock.Anything,
			"ord-123",
		).
		Return(int64(55), nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&respBody))

	require.Equal(t, "ord-123", respBody["order_id"])
	require.Equal(t, "unassigned", respBody["status"])
	require.EqualValues(t, 55, respBody["courier_id"])

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Unassign_BadJSON(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id":`

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Unassign")
}

func TestDeliveriesHandler_Unassign_EmptyOrderID(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": ""}`

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Unassign")
}

func TestDeliveriesHandler_Unassign_ValidationError(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Unassign",
			mock.Anything,
			"ord-1",
		).
		Return(int64(0), apperr.ErrValidation)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Unassign_NotFound(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Unassign",
			mock.Anything,
			"ord-1",
		).
		Return(int64(0), apperr.ErrNotFound)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestDeliveriesHandler_Unassign_UnexpectedError(t *testing.T) {
	mockUC := mocks.NewDeliveryUsecase(t)
	h := NewDeliveriesHandler(mockUC, &nopLogger{})

	body := `{"order_id": "ord-1"}`

	mockUC.
		On("Unassign",
			mock.Anything,
			"ord-1",
		).
		Return(int64(0), errors.New("db down"))

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Unassign(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}
