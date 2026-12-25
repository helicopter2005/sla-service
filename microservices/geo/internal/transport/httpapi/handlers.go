package httpapi

import (
	"encoding/json"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/geo/internal/services/geo"
	"strings"
)

func Register(mux *http.ServeMux, svc geo.Service) {
	platform.Handle(mux, "route", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		route(w, r, "route", svc.Mock, fail)
	})
	platform.Handle(mux, "matrix", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		route(w, r, "matrix", svc.Mock, fail)
	})
	platform.Handle(mux, "suggest", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var q struct{ Query string }
		if json.NewDecoder(r.Body).Decode(&q) != nil || len(q.Query) > 256 || len([]rune(strings.TrimSpace(q.Query))) < 2 {
			fail(400)
			return
		}
		source := "fixture"
		if svc.City {
			source = "osm"
		}
		json.NewEncoder(w).Encode(map[string]any{"addresses": svc.Suggest(q.Query), "source": source})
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
		if svc.City {
			w.Header().Set("X-Source", "osm")
		} else {
			w.Header().Set("X-Mock", "true")
		}
		json.NewEncoder(w).Encode(data)
	})
}
