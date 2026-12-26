package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"time"
	"unicode/utf8"
)

func withPolicy(r **http.Request, s dispatch.Service) bool {
	ctx := (*r).Context()
	p, e := s.Resources.Policy(ctx, nil)
	if e != nil {
		return false
	}
	*r = (*r).WithContext(models.WithPolicy(ctx, p))
	return true
}
func operations(mux *http.ServeMux, svc dispatch.Service) {
	for action, role := range map[string]string{"card": "dispatcher", "manage": "", "warehouse": "dispatcher", "policy": "admin", "activity": "admin"} {
		platform.Handle(mux, action, role, func(w http.ResponseWriter, r *http.Request, fail func(int)) {
			ctx := r.Context()
			respond := func(out any, e error) {
				switch e {
				case nil:
					json.NewEncoder(w).Encode(out)
				case models.Forbidden:
					fail(403)
				case models.Invalid:
					fail(400)
				case models.Conflict:
					fail(409)
				default:
					fail(503)
				}
			}
			if action == "activity" {
				respond(svc.Resources.Activity(ctx))
				return
			}
			if action == "policy" {
				var p models.Policy
				if !decode(r, &p) {
					fail(400)
					return
				}
				respond(svc.Resources.Policy(ctx, &p))
				return
			}
			var x models.Operation
			if !decode(r, &x) {
				fail(400)
				return
			}
			x.Actor = platform.Employee(ctx).ID
			if action == "warehouse" {
				if !uuid.MatchString(x.Branch) || x.Action == "adjust" && (!uuid.MatchString(x.Equipment) || x.Delta == 0 || x.Delta < -1000000 || x.Delta > 1000000) || (x.Action == "close" || x.Action == "return" || x.Action == "exchange") && !uuid.MatchString(x.Shift) {
					fail(400)
					return
				}
				if x.Action == "exchange" {
					if x.KitRevision == nil || *x.KitRevision < 0 || len(x.Deltas) == 0 {
						fail(400)
						return
					}
					for item, delta := range x.Deltas {
						if !uuid.MatchString(item) || delta == 0 || delta < -1000000 || delta > 1000000 {
							fail(400)
							return
						}
					}
				}
				out, err := svc.Resources.Warehouse(ctx, x)
				if errors.Is(err, models.Conflict) {
					message := "Проверьте свободный складской остаток и резервы."
					if x.Action == "close" {
						message = "У смены остались незавершённые визиты. Обновите список смен и проверьте заявки."
					}
					if x.Action == "exchange" {
						message = "Комплект изменился или количества превышают свободный остаток. Обновите смену и проверьте резерв."
					}
					w.WriteHeader(409)
					json.NewEncoder(w).Encode(map[string]string{"error": "Conflict", "conflict": message})
					return
				}
				respond(out, err)
				return
			}
			if !uuid.MatchString(x.Order) || action == "manage" && !uuid.MatchString(x.Code) {
				fail(400)
				return
			}
			c, e := svc.Resources.Card(ctx, x)
			if e != nil {
				respond(nil, e)
				return
			}
			switch x.Action {
			case "":
			case "edit":
				if action != "card" {
					fail(403)
					return
				}
				if !x.Details.Valid() || !namePattern.MatchString(x.Name) || utf8.RuneCountInString(x.Name) > 100 || !phonePattern.MatchString(x.Contact) {
					fail(400)
					return
				}
				e = svc.Resources.SaveCard(ctx, x)
			case "cancel", "move":
				if !withPolicy(&r, svc) {
					fail(503)
					return
				}
				change := models.Change{Actor: x.Actor, Order: x.Order, Branch: c.Branch, Day: c.Day, From: c.Shift, Version: c.Version, Action: x.Action, Until: x.Until}
				if x.Action == "move" {
					p := models.Rules(r.Context())
					z := time.FixedZone("Tyumen", 18000)
					now := time.Now().In(z)
					limit := time.Date(now.Year(), now.Month(), now.Day()+p.Horizon, 0, 0, 0, 0, z)
					if x.Until == nil || !x.Until.Before(limit) || !x.Until.After(now) || x.Until.In(z).Minute()%p.Step != 0 || x.Until.Second() != 0 || x.Until.Nanosecond() != 0 {
						fail(400)
						return
					}
					change.NewDay = x.Until.In(z).Format(time.DateOnly)
				}
				_, e = svc.Replan(r.Context(), change)
			default:
				fail(400)
				return
			}
			if e != nil {
				respond(nil, e)
				return
			}
			if x.Action != "" {
				c, e = svc.Resources.Card(ctx, x)
				if e != nil {
					respond(nil, e)
					return
				}
			}
			if action == "manage" {
				c.Assignments = json.RawMessage("[]")
				c.Engineer = ""
				c.Branch = ""
				c.Shift = ""
				c.Items = json.RawMessage("[]")
			}
			respond(c, nil)
		})
	}
}
