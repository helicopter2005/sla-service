package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"strings"
)

func catalog(mux *http.ServeMux, svc dispatch.Service) {
	for path, role := range map[string]string{"catalog": "", "resources": "admin"} {
		platform.Handle(mux, path, role, func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			out, e := svc.Resources.Catalog(r.Context(), role != "")
			if e != nil {
				fail(503)
				return
			}
			w.Write(out)
		})
	}
	platform.Handle(mux, "create", "admin", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var c models.Catalog
		if !decode(r, &c) || c.Kind != "shift" && strings.TrimSpace(c.Name) == "" || c.Kind == "branch" && (strings.TrimSpace(c.Address) == "" || c.Latitude < -90 || c.Latitude > 90 || c.Longitude < -180 || c.Longitude > 180) || c.Kind == "shift" && (c.Start.IsZero() || !c.Start.Before(c.End)) || c.Minutes < 0 || c.Minutes > 1440 {
			fail(400)
			return
		}
		id, e := svc.Resources.Create(r.Context(), c)
		switch {
		case errors.Is(e, models.Invalid):
			fail(400)
		case errors.Is(e, models.Conflict):
			fail(409)
		case e != nil:
			fail(503)
		default:
			json.NewEncoder(w).Encode(map[string]string{"id": id})
		}
	})
}
