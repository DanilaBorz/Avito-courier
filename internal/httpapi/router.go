package httpapi

import (
	"net/http"

	"service-courier/internal/httpapi/couriers"
	"service-courier/internal/httpapi/deliveries"

	"github.com/gorilla/mux"
)

func NewMux(
	couriersHandler *couriers.CouriersHandler,
	deliveriesHandler *deliveries.DeliveriesHandler,
) http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/ping", Ping).Methods(http.MethodGet)
	r.HandleFunc("/healthcheck", Healthcheck).Methods(http.MethodGet, http.MethodHead)
	r.HandleFunc("/delivery/assign", deliveriesHandler.Assign).Methods(http.MethodPost)
	r.HandleFunc("/delivery/unassign", deliveriesHandler.Unassign).Methods(http.MethodPost)

	r.HandleFunc("/couriers", couriersHandler.List).Methods(http.MethodGet)
	r.HandleFunc("/courier", couriersHandler.Create).Methods(http.MethodPost)
	r.HandleFunc("/courier", couriersHandler.Update).Methods(http.MethodPut)
	r.HandleFunc("/courier/{id}", couriersHandler.GetByID).Methods(http.MethodGet)

	return r
}
