package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Point struct{ Latitude, Longitude *float64 }

func route(w http.ResponseWriter, r *http.Request, path string, mock bool, fail func(int)) {
	var body struct{ Points []Point }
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
		if len(coords) != 2 {
			fail(400)
			return
		}
		if path == "matrix" {
			fmt.Fprint(w, `{"durations":[[0,60],[75,0]],"distances":[[0,500],[640,0]]}`)
		} else {
			fmt.Fprintf(w, `{"routes":[{"duration":60,"distance":500,"legs":[{"duration":60,"distance":500}],"geometry":{"type":"LineString","coordinates":[[%s],[%s]]}}]}`, coords[0], coords[1])
		}
		return
	}
	query := "?geometries=geojson&overview=full&steps=false"
	if path == "matrix" {
		path = "table"
		ids := strings.Join(idx, ";")
		query = "?annotations=duration,distance&sources=" + ids + "&destinations=" + ids
	}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "http://osrm:5000/"+path+"/v1/driving/"+strings.Join(coords, ";")+query, nil)
	res, e := client.Do(req)
	if e != nil {
		fail(503)
		return
	}
	defer res.Body.Close()
	data, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	var result map[string]json.RawMessage
	if e != nil || res.StatusCode != 200 || json.Unmarshal(data, &result) != nil || string(result["code"]) != "\"Ok\"" {
		fail(503)
		return
	}
	keys := []string{"routes"}
	if path == "table" {
		keys = []string{"durations", "distances"}
	}
	out := map[string]json.RawMessage{}
	for _, k := range keys {
		if len(result[k]) == 0 || strings.Contains(string(result[k]), "null") {
			fail(503)
			return
		}
		out[k] = result[k]
	}
	json.NewEncoder(w).Encode(out)
}
