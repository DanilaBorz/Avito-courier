package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"service-courier/internal/httpapi/couriers"
	"service-courier/internal/httpapi/deliveries"
	"service-courier/internal/service/mocks"
)

type nopLogger struct{}

func (n *nopLogger) Debug(msg string, args ...any) {}
func (n *nopLogger) Info(msg string, args ...any)  {}
func (n *nopLogger) Warn(msg string, args ...any)  {}
func (n *nopLogger) Error(msg string, args ...any) {}

func TestNewMux_PingRoute(t *testing.T) {
	couriersUC := mocks.NewCouriersUsecase(t)
	deliveriesUC := mocks.NewDeliveryUsecase(t)

	couriersHandler := couriers.NewCouriersHandler(couriersUC, &nopLogger{})
	deliveriesHandler := deliveries.NewDeliveriesHandler(deliveriesUC, &nopLogger{})

	mux := NewMux(couriersHandler, deliveriesHandler, &nopLogger{}, 100, 100)

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestNewMux_RateLimit(t *testing.T) {
	couriersUC := mocks.NewCouriersUsecase(t)
	deliveriesUC := mocks.NewDeliveryUsecase(t)

	couriersHandler := couriers.NewCouriersHandler(couriersUC, &nopLogger{})
	deliveriesHandler := deliveries.NewDeliveriesHandler(deliveriesUC, &nopLogger{})

	mux := NewMux(couriersHandler, deliveriesHandler, &nopLogger{}, 1, 1)

	req1 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusTooManyRequests, w2.Code)
}
