package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"strings"
	"time"
)

func slots(list []models.Choice) []time.Time {
	times := []time.Time{}
	for _, c := range list {
		times = append(times, c.Start)
	}
	return times
}
func booking(mux *http.ServeMux, svc dispatch.Service) {
	for _, path := range []string{"windows", "book"} {
		platform.Handle(mux, path, "", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			var b models.Booking
			var target any = &b.Query
			if path == "book" {
				target = &b
			}
			if !decode(r, target) || !uuid.MatchString(b.Service) || !uuid.MatchString(b.Branch) {
				fail(400)
				return
			}
			var result any
			var e error
			var list []models.Choice
			if path == "windows" {
				list, e = svc.Search(r.Context(), b.Query)
				result = map[string]any{"windows": slots(list)}
			} else {
				if len(b.Key) < 16 || len(b.Key) > 128 || strings.TrimSpace(b.Name) == "" || len(b.Name) > 200 || strings.TrimSpace(b.Contact) == "" || len(b.Contact) > 32 || b.Window.IsZero() {
					fail(400)
					return
				}
				result, list, e = svc.Confirm(r.Context(), b)
			}
			switch {
			case errors.Is(e, models.Invalid):
				fail(400)
			case errors.Is(e, models.Reused):
				fail(409)
			case errors.Is(e, models.Conflict):
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(map[string]any{"error": "Окно недоступно", "windows": slots(list)})
			case e != nil:
				fail(503)
			default:
				json.NewEncoder(w).Encode(result)
			}
		})
	}
}
