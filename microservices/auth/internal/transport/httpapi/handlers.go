package httpapi

import (
	"encoding/json"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/auth/internal/services/auth"
)

func Register(mux *http.ServeMux, svc auth.Service) {
	platform.Handle(mux, "login", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		login, pwd, ok := r.BasicAuth()
		if !ok {
			fail(401)
			return
		}
		id, ok := svc.Login(r.Context(), login, pwd)
		if !ok {
			fail(401)
			return
		}
		json.NewEncoder(w).Encode(id)
	})
}
