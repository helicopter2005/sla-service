package httpapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sla/internal/platform"
	"sla/microservices/tracking/internal/models"
	"sla/microservices/tracking/internal/services/tracking"
)

var uuid = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func Register(mux *http.ServeMux, svc tracking.Service) {
	for path, role := range map[string]string{"fleet-position": "dispatcher", "gps": "engineer", "position": "", "tracking-link": "dispatcher", "revoke": "dispatcher"} {
		platform.Handle(mux, path, role, func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			var result any
			var e error
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			switch path {
			case "gps":
				var g models.GPS
				if dec.Decode(&g) != nil || !uuid.MatchString(g.Shift) || !uuid.MatchString(g.EventID) || g.RecordedAt.IsZero() || g.Latitude == nil || g.Longitude == nil || *g.Latitude < -90 || *g.Latitude > 90 || *g.Longitude < -180 || *g.Longitude > 180 || g.Accuracy != nil && *g.Accuracy < 0 {
					fail(400)
					return
				}
				var dup bool
				dup, e = svc.GPS(r.Context(), platform.Employee(r.Context()).ID, g)
				result = map[string]bool{"accepted": true, "duplicate": dup}
			case "position":
				var q struct{ Token string }
				if dec.Decode(&q) != nil || len(q.Token) > 128 {
					fail(400)
					return
				}
				result, e = svc.Position(r.Context(), q.Token)
			default:
				var q struct{ Order string }
				if dec.Decode(&q) != nil || !uuid.MatchString(q.Order) {
					fail(400)
					return
				}
				if path == "fleet-position" {
					result, e = svc.Fleet(r.Context(), q.Order)
				} else if path == "revoke" {
					e = svc.Revoke(r.Context(), q.Order)
					result = map[string]bool{"revoked": true}
				} else {
					var token string
					token, e = svc.Link(r.Context(), q.Order)
					result = map[string]string{"token": token}
				}
			}
			switch e {
			case models.Closed:
				if path == "position" {
					fail(410)
				} else {
					fail(403)
				}
			case models.Conflict:
				fail(409)
			case nil:
				json.NewEncoder(w).Encode(result)
			default:
				fail(503)
			}
		})
	}
}
