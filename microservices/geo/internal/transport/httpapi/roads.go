package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sla/microservices/geo/internal/models"
	"sla/microservices/geo/internal/services/geo"
)

func route(w http.ResponseWriter, r *http.Request, path string, mock bool, fail func(int)) {
	var body struct{ Points []models.Point }
	if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Points) < 2 || len(body.Points) > 100 {
		fail(400)
		return
	}
	var coords, idx []string
	for i, p := range body.Points {
		if p.Latitude == nil || p.Longitude == nil || *p.Latitude > 90 || *p.Latitude < -90 || *p.Longitude > 180 || *p.Longitude < -180 {
			fail(400)
			return
		}
		coords = append(coords, fmt.Sprintf("%.7f,%.7f", *p.Longitude, *p.Latitude))
		idx = append(idx, fmt.Sprint(i))
	}
	if mock {
		w.Header().Set("X-Mock", "true")
		if path == "matrix" {
			n := len(coords)
			times, meters := make([][]int, n), make([][]int, n)
			for i, a := range coords {
				times[i] = make([]int, n)
				meters[i] = make([]int, n)
				for j, b := range coords {
					if a < b {
						times[i][j] = 60
						meters[i][j] = 500
					} else if a > b {
						times[i][j] = 75
						meters[i][j] = 640
					}
				}
			}
			json.NewEncoder(w).Encode(map[string]any{"durations": times, "distances": meters})
		} else {
			if len(coords) != 2 {
				fail(400)
				return
			}
			fmt.Fprintf(w, `{"routes":[{"duration":60,"distance":500,"legs":[{"duration":60,"distance":500}],"geometry":{"type":"LineString","coordinates":[[%s],[%s]]}}]}`, coords[0], coords[1])
		}
		return
	}
	out, ok := geo.Calculate(r.Context(), path, coords, idx)
	if !ok {
		fail(503)
		return
	}
	json.NewEncoder(w).Encode(out)
}
