package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"strings"
	"time"
)

func catalog(mux *http.ServeMux, svc dispatch.Service) {
	platform.Handle(mux, "service-zones", "admin", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var input struct{ Address string }
		if !decode(r, &input) {
			fail(400)
			return
		}
		if os.Getenv("GRAPH") != "tyumen" {
			json.NewEncoder(w).Encode(map[string]any{"sites": []string{}})
			return
		}
		ctx := r.Context()
		sites, err := svc.Resources.ZoneSites(ctx)
		if err != nil {
			fail(503)
			return
		}
		result := map[string]any{"sites": sites}
		if input.Address != "" {
			point, err := dispatch.Resolve(ctx, input.Address)
			if errors.Is(err, models.Invalid) {
				fail(400)
				return
			}
			if err != nil {
				fail(503)
				return
			}
			branch, err := svc.Resources.Nearest(ctx, point, "")
			if err != nil {
				fail(503)
				return
			}
			result["match"] = map[string]any{"branch": branch, "latitude": point.Latitude, "longitude": point.Longitude}
		}
		json.NewEncoder(w).Encode(result)
	})
	for path, role := range map[string]string{"catalog": "", "resources": "admin|dispatcher"} {
		platform.Handle(mux, path, role, func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			out, e := svc.Resources.Catalog(r.Context(), role != "")
			if e != nil {
				fail(503)
				return
			}
			w.Write(out)
		})
	}
	platform.Handle(mux, "edit", "admin|dispatcher", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var in models.Edit
		if !decode(r, &in) || !uuid.MatchString(in.ID) {
			fail(400)
			return
		}
		if (in.Kind == "shift") != (platform.Employee(r.Context()).Role == "dispatcher") {
			fail(403)
			return
		}
		if in.Kind == "engineer" && in.Changes["branch"] != nil {
			var branch string
			if json.Unmarshal(in.Changes["branch"], &branch) != nil || !uuid.MatchString(branch) {
				fail(400)
				return
			}
		}
		for k, v := range in.Changes {
			if k == "name" || k == "address" || k == "start" || k == "end" {
				var s string
				if json.Unmarshal(v, &s) != nil || strings.TrimSpace(s) == "" {
					fail(400)
					return
				}
				if k == "start" || k == "end" {
					if _, e := time.Parse(time.RFC3339, s); e != nil {
						fail(400)
						return
					}
				}
			}
		}
		if in.Kind == "branch" && os.Getenv("GRAPH") == "tyumen" {
			if in.Changes["address"] != nil {
				var address string
				if json.Unmarshal(in.Changes["address"], &address) != nil {
					fail(400)
					return
				}
				point, e := dispatch.Resolve(r.Context(), address)
				if e != nil {
					if e == models.Invalid {
						fail(400)
					} else {
						fail(503)
					}
					return
				}
				in.Changes["latitude"], _ = json.Marshal(point.Latitude)
				in.Changes["longitude"], _ = json.Marshal(point.Longitude)
			} else if in.Changes["latitude"] != nil || in.Changes["longitude"] != nil {
				fail(400)
				return
			}
		}
		switch e := svc.Resources.Edit(r.Context(), in); e {
		case models.Invalid:
			fail(400)
		case models.Conflict:
			if in.Kind == "engineer" && in.Changes["branch"] != nil {
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(map[string]string{"error": "Conflict", "conflict": "У инженера есть активные или запланированные смены. Освободите его расписание перед переводом."})
				return
			}
			fail(409)
		case nil:
			json.NewEncoder(w).Encode(map[string]string{"id": in.ID})
		default:
			fail(503)
		}
	})
	platform.Handle(mux, "create", "admin|dispatcher", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var c models.Catalog
		if !decode(r, &c) {
			fail(400)
			return
		}
		if (c.Kind == "shift") != (platform.Employee(r.Context()).Role == "dispatcher") {
			fail(403)
			return
		}
		if c.Kind == "engineer" && !uuid.MatchString(c.Branch) {
			fail(400)
			return
		}
		for id, n := range c.Equipment {
			if !uuid.MatchString(id) || n < 1 || n > 2147483647 {
				fail(400)
				return
			}
		}
		if c.Kind != "shift" && strings.TrimSpace(c.Name) == "" || c.Kind == "branch" && (strings.TrimSpace(c.Address) == "" || c.Latitude < -90 || c.Latitude > 90 || c.Longitude < -180 || c.Longitude > 180) || c.Kind == "shift" && (c.Start.IsZero() || !c.Start.Before(c.End)) || c.Minutes < 0 || c.Minutes > 1440 {
			fail(400)
			return
		}
		if c.Kind == "branch" && os.Getenv("GRAPH") == "tyumen" {
			point, e := dispatch.Resolve(r.Context(), c.Address)
			if e != nil {
				if e == models.Invalid {
					fail(400)
				} else {
					fail(503)
				}
				return
			}
			c.Latitude, c.Longitude = point.Latitude, point.Longitude
		}
		id, e := svc.CreateResource(r.Context(), c, r.Header.Get("Authorization"))
		switch {
		case errors.Is(e, dispatch.AccountExists):
			w.WriteHeader(409)
			json.NewEncoder(w).Encode(map[string]string{"error": "Conflict", "conflict": "Логин или email уже есть в Keycloak. Выберите готовый аккаунт инженера либо укажите другие данные."})
		case errors.Is(e, dispatch.AccountForbidden):
			w.WriteHeader(403)
			json.NewEncoder(w).Encode(map[string]string{"error": "Forbidden", "conflict": "Keycloak не разрешил создать пользователя или назначить роль engineer. Проверьте права администратора."})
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
