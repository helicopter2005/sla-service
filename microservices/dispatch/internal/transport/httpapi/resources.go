package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
)

var uuid = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")

func decode(r *http.Request, target any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(target) == nil && d.Decode(new(any)) == io.EOF
}
func resources(mux *http.ServeMux, svc dispatch.Service) {
	platform.Handle(mux, "candidates", "dispatcher", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var q models.Search
		if !decode(r, &q) || !uuid.MatchString(q.Service) || !uuid.MatchString(q.Branch) || q.At.IsZero() {
			fail(400)
			return
		}
		list, e := svc.Resources.Candidates(r.Context(), q)
		if e != nil {
			fail(503)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"candidates": list})
	})
	platform.Handle(mux, "issue", "dispatcher", func(w http.ResponseWriter, r *http.Request, fail func(int)) {
		var in models.Issue
		if !decode(r, &in) || !uuid.MatchString(in.Shift) || in.Quantities == nil {
			fail(400)
			return
		}
		for id, n := range in.Quantities {
			if !uuid.MatchString(id) || n < 0 || n > 2147483647 {
				fail(400)
				return
			}
		}
		e := svc.Resources.Issue(r.Context(), in)
		if errors.Is(e, models.Conflict) {
			fail(409)
			return
		}
		if e != nil {
			fail(503)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "active"})
	})
}
