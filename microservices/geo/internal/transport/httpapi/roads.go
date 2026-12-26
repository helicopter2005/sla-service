package httpapi

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"net/http"
	"os"
	"sla/microservices/geo/internal/models"
	"sla/microservices/geo/internal/services/geo"
	"time"
)

var cache = redis.NewClient(&redis.Options{Addr: "redis:6379", DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, WriteTimeout: 100 * time.Millisecond, MaxRetries: -1})
var graph, _ = os.ReadFile("/graph/metadata.json")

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
	key := ""
	if path == "route" && len(graph) > 0 {
		key = fmt.Sprintf("route:v1:%x:%x", sha256.Sum256(graph), sha256.Sum256([]byte(fmt.Sprint(coords))))
		if b, err := cache.Get(r.Context(), key).Bytes(); err == nil && json.Valid(b) {
			w.Header().Set("X-Cache", "HIT")
			w.Write(b)
			return
		}
	}
	out, ok := geo.Calculate(r.Context(), path, coords, idx)
	if !ok {
		fail(503)
		return
	}
	if key != "" {
		if b, e := json.Marshal(out); e == nil {
			cache.Set(r.Context(), key, b, 5*time.Minute)
		}
	}
	json.NewEncoder(w).Encode(out)
}
