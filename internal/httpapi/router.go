// Package httpapi реализует маршрутизацию и регистрацию эндпойнтов.
package httpapi

import "net/http"

func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", Ping)
	mux.HandleFunc("/healthcheck", Healthcheck)
	return mux
}
