package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"sla/internal/trip"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
)

func trips(mux *http.ServeMux, svc dispatch.Service) {
	mux.HandleFunc("POST /internal/v1/trip", func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("TRIP_SECRET")
		if len(key) < 32 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
			w.WriteHeader(403)
			return
		}
		var q trip.Query
		if !decode(r, &q) || !(uuid.MatchString(q.Order) || q.Order == "" && uuid.MatchString(q.Shift) && uuid.MatchString(q.Employee) && !q.RecordedAt.IsZero()) {
			w.WriteHeader(400)
			return
		}
		state, e := svc.Resources.Trip(r.Context(), q)
		if e == models.Forbidden {
			w.WriteHeader(403)
			return
		}
		if e != nil {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	})
}
