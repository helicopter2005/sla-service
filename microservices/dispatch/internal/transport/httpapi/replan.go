package httpapi

import (
	"encoding/json"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"time"
)

func planning(mux *http.ServeMux, svc dispatch.Service) {
	for _, path := range []string{"schedule", "optimize", "cancel", "delay", "assign", "release", "admin-schedule"} {
		role := "dispatcher"
		if path == "assign" || path == "release" || path == "admin-schedule" {
			role = "admin"
		}
		platform.Handle(mux, path, role, func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			var c models.Change
			if !decode(r, &c) || !uuid.MatchString(c.Branch) {
				fail(400)
				return
			}
			if _, e := time.Parse("2006-01-02", c.Day); e != nil {
				fail(400)
				return
			}
			if path == "cancel" && !uuid.MatchString(c.Order) || path == "delay" && (c.Until == nil || !((uuid.MatchString(c.Shift) && c.Order == "") || (uuid.MatchString(c.Order) && c.Shift == ""))) {
				fail(400)
				return
			}
			if (path == "assign" || path == "release") && (!uuid.MatchString(c.Order) || !uuid.MatchString(c.From) || c.Version < 1 || path == "assign" && !uuid.MatchString(c.Shift)) {
				fail(400)
				return
			}
			c.Action = path
			if path == "admin-schedule" {
				c.Action = "schedule"
			}
			c.Actor = platform.Employee(r.Context()).ID
			result, e := svc.Replan(r.Context(), c)
			switch e {
			case models.Invalid:
				fail(400)
				return
			case models.Conflict:
				if result.Conflict == "" {
					fail(409)
					return
				}
				w.WriteHeader(409)
			case nil:
			default:
				fail(503)
				return
			}
			json.NewEncoder(w).Encode(result)
		})
	}
}
