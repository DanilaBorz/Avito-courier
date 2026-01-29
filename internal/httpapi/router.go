package httpapi

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"service-courier/internal/httpapi/couriers"
	"service-courier/internal/httpapi/deliveries"
)

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

func NewMux(
	couriersHandler *couriers.CouriersHandler,
	deliveriesHandler *deliveries.DeliveriesHandler,
	logger Logger,
	rps float64,
	burst int,
) http.Handler {
	r := mux.NewRouter()

	limiter := NewRateLimiter(rps, burst)

	r.Use(ObservabilityMiddleware(logger))
	r.Use(RateLimitMiddleware(limiter, logger))

	r.HandleFunc("/ping", Ping).Methods(http.MethodGet)
	r.HandleFunc("/healthcheck", Healthcheck).Methods(http.MethodGet, http.MethodHead)
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	r.HandleFunc("/delivery/assign", deliveriesHandler.Assign).Methods(http.MethodPost)
	r.HandleFunc("/delivery/unassign", deliveriesHandler.Unassign).Methods(http.MethodPost)

	r.HandleFunc("/couriers", couriersHandler.List).Methods(http.MethodGet)
	r.HandleFunc("/courier", couriersHandler.Create).Methods(http.MethodPost)
	r.HandleFunc("/courier", couriersHandler.Update).Methods(http.MethodPut)
	r.HandleFunc("/courier/{id}", couriersHandler.GetByID).Methods(http.MethodGet)

	return r
}
