package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
	"sla/microservices/dispatch/internal/services/dispatch"
	"strings"
	"time"
	"unicode/utf8"
)

var phonePattern = regexp.MustCompile(`^(?:(?:\+7|8)[ -]?)?(?:\([0-9]{3}\)|[0-9]{3})[ -]?[0-9]{3}[ -]?[0-9]{2}[ -]?[0-9]{2}$`)
var namePattern = regexp.MustCompile(`^[\p{L}][\p{L} .’'-]*$`)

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
			if !withPolicy(&r, svc) {
				fail(503)
				return
			}
			var b models.Booking
			var target any = &b.Query
			if path == "book" {
				target = &b
			}
			if !decode(r, target) || !uuid.MatchString(b.Service) {
				fail(400)
				return
			}
			var result any
			var e error
			var list []models.Choice
			if path == "windows" {
				list, e = svc.Search(r.Context(), &b.Query)
				result = map[string]any{"windows": slots(list), "branch": b.Branch}
			} else {
				b.Name = strings.TrimSpace(b.Name)
				b.Contact = strings.TrimSpace(b.Contact)
				if !b.Details.Valid() || len(b.Key) < 16 || len(b.Key) > 128 || !namePattern.MatchString(b.Name) || utf8.RuneCountInString(b.Name) > 100 || !phonePattern.MatchString(b.Contact) || b.Window.IsZero() {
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
