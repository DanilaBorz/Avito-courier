package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"service-courier/internal/httpapi/couriers"
	"service-courier/internal/httpapi/deliveries"
	"service-courier/internal/service/mocks"

	"github.com/stretchr/testify/require"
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

	mux := NewMux(couriersHandler, deliveriesHandler, &nopLogger{})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}
