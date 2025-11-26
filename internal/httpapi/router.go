package httpapi

import (
	"net/http"

	"github.com/gorilla/mux"
)

func NewMux(couriers *CouriersHandler, deliveries *DeliveriesHandler) http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/ping", Ping).Methods(http.MethodGet)
	r.HandleFunc("/healthcheck", Healthcheck).Methods(http.MethodHead)

	r.HandleFunc("/delivery/assign", deliveries.Assign).Methods(http.MethodPost)
	r.HandleFunc("/delivery/unassign", deliveries.Unassign).Methods(http.MethodPost)

	r.HandleFunc("/couriers", couriers.List).Methods(http.MethodGet)

	r.HandleFunc("/courier", couriers.Create).Methods(http.MethodPost)

	r.HandleFunc("/courier", couriers.Update).Methods(http.MethodPut)

	r.HandleFunc("/courier/{id}", couriers.GetByID).Methods(http.MethodGet)

	return r
}
