package httpapi

import (
	"encoding/json"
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
		var q struct{ Address string }
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			fail(400)
			return
		}
		data, ok := svc.Geocode(q.Address)
		if !ok {
			fail(400)
			return
		}
		w.Header().Set("X-Mock", "true")
		fmt.Fprint(w, data)
	})
}
