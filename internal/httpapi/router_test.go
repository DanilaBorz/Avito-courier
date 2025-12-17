package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"service-courier/internal/httpapi/couriers"
	"service-courier/internal/httpapi/deliveries"
	"service-courier/internal/service/mocks"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewMux_PingRoute(t *testing.T) {
	couriersUC := mocks.NewCouriersUsecase(t)
	deliveriesUC := mocks.NewDeliveryUsecase(t)

	couriersHandler := couriers.NewCouriersHandler(couriersUC, zap.NewNop())
	deliveriesHandler := deliveries.NewDeliveriesHandler(deliveriesUC, zap.NewNop())

	mux := NewMux(couriersHandler, deliveriesHandler, zap.NewNop())

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}
