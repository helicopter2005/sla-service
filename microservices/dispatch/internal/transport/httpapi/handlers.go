package httpapi

import (
	"encoding/json"
	"net/http"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"time"
)

func Register(mux *http.ServeMux, svc dispatch.Service) {
	operations(mux, svc)
	resources(mux, svc)
	platform.Handle(mux, "reports", "dispatcher", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var q struct{ Branch, From, To string }
		if !decode(r, &q) || !uuid.MatchString(q.Branch) {
			fail(400)
			return
		}
		a, e := time.Parse(time.DateOnly, q.From)
		b, f := time.Parse(time.DateOnly, q.To)
		if e != nil || f != nil || a.Year() < 1 || b.Before(a) || b.Sub(a) > 365*24*time.Hour {
			fail(400)
			return
		}
		out, err := svc.Resources.Report(r.Context(), q.Branch, q.From, q.To)
		if err != nil {
			fail(503)
			return
		}
		w.Write(out)
	})
	catalog(mux, svc)
	booking(mux, svc)
	planning(mux, svc)
	trips(mux, svc)
	platform.Handle(mux, "plan", "engineer", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		out, e := svc.Resources.Plan(r.Context(), platform.Employee(r.Context()).ID)
		if e != nil {
			fail(503)
			return
		}
		w.Write(out)
	})
	platform.Handle(mux, "status", "engineer", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var v models.Event
		if !decode(r, &v) || !uuid.MatchString(v.EventID) || !uuid.MatchString(v.Shift) || !uuid.MatchString(v.Order) || v.RecordedAt.IsZero() || v.Version < 1 || v.Status == "" {
			fail(400)
			return
		}
		duplicate, e := svc.Resources.Transition(r.Context(), platform.Employee(r.Context()).ID, v)
		switch e {
		case models.Forbidden:
			fail(403)
		case models.Conflict:
			fail(409)
		case nil:
			json.NewEncoder(w).Encode(map[string]bool{"accepted": true, "duplicate": duplicate})
		default:
			fail(503)
		}
	})
}
