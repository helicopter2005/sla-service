package httpapi

import (
	"fmt"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/tracking/internal/services/tracking"
)

func Register(mux *http.ServeMux, svc tracking.Service) {
	platform.Handle(mux, "gps", "engineer", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		data, ok := svc.Gps()
		if !ok {
			fail(503)
			return
		}
		w.Header().Set("X-Mock", "true")
		fmt.Fprint(w, data)
	})
	platform.Handle(mux, "position", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		fail(503)
	})
}
