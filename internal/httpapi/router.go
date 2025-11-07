// Package httpapi реализует маршрутизацию и регистрацию эндпоинтов.
package httpapi

import "net/http"

func NewMux(couriers *CouriersHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", Ping)
	mux.HandleFunc("/healthcheck", Healthcheck)
	mux.HandleFunc("/courier/", couriers.GetByID)
	mux.HandleFunc("/couriers", couriers.List)
	mux.HandleFunc("/courier", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			couriers.Create(w, r)
		case http.MethodPut:
			couriers.Update(w, r)
		default:
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	})

	return mux
}
