package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewMux_RegistersRoutesAndHandlesPing(t *testing.T) {
	couriersHandler := NewCouriersHandler(&couriersUsecaseMock{})
	deliveriesHandler := NewDeliveriesHandler(&deliveryUsecaseMock{})

	mux := NewMux(couriersHandler, deliveriesHandler)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}
