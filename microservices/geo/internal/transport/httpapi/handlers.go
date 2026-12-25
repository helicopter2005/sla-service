package httpapi

import (
	"fmt"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/geo/internal/services/geo"
)

func Register(mux *http.ServeMux, svc geo.Service) {
	platform.Handle(mux, "route", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		route(w, r, "route", svc.Mock, fail)
	})
	platform.Handle(mux, "matrix", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		route(w, r, "matrix", svc.Mock, fail)
	})
	platform.Handle(mux, "geocode", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		data, ok := svc.Geocode()
		if !ok {
			fail(503)
			return
		}
		w.Header().Set("X-Mock", "true")
		fmt.Fprint(w, data)
	})
}
