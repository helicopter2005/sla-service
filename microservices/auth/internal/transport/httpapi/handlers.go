package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"sla/internal/platform"
	"sla/microservices/auth/internal/services/auth"
)

func Register(mux *http.ServeMux, svc auth.Service) {
	issuer := os.Getenv("KC_ISSUER")
	platform.Handle(mux, "access", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		json.NewEncoder(w).Encode(map[string]string{"issuer": issuer})
	})
	platform.Handle(mux, "employees", "admin", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		people, ok := auth.Engineers(r.Context(), r.Header.Get("Authorization"))
		if issuer == "" || !ok {
			fail(503)
			return
		}
		json.NewEncoder(w).Encode(people)
	})
	platform.Handle(mux, "login", "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		if issuer != "" {
			id, status := auth.Verify(r.Context(), r.Header.Get("Authorization"))
			if status != 200 {
				fail(status)
				return
			}
			json.NewEncoder(w).Encode(id)
			return
		}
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
