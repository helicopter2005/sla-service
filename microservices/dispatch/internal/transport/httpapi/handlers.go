package httpapi

import (
	"fmt"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/services/dispatch"
)

func Register(mux *http.ServeMux, svc dispatch.Service) {
	resources(mux, svc)
	catalog(mux, svc)
	booking(mux, svc)
	planning(mux, svc)
	platform.Handle(mux, "plan", "engineer", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		data, ok := svc.Plan()
		if !ok {
			fail(503)
			return
		}
		w.Header().Set("X-Mock", "true")
		fmt.Fprint(w, data)
	})
	platform.Handle(mux, "status", "engineer", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		data, ok := svc.Status()
		if !ok {
			fail(503)
			return
		}
		w.Header().Set("X-Mock", "true")
		fmt.Fprint(w, data)
	})
}
