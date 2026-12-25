package geo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 4 * time.Second}

func Calculate(ctx context.Context, path string, coords, idx []string) (map[string]json.RawMessage, bool) {
	query := "?geometries=geojson&overview=full&steps=false"
	if path == "matrix" {
		path = "table"
		ids := strings.Join(idx, ";")
		query = "?annotations=duration,distance&sources=" + ids + "&destinations=" + ids
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://osrm:5000/"+path+"/v1/driving/"+strings.Join(coords, ";")+query, nil)
	res, e := client.Do(req)
	if e != nil {
		return nil, false
	}
	defer res.Body.Close()
	data, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	var result map[string]json.RawMessage
	if e != nil || res.StatusCode != 200 || json.Unmarshal(data, &result) != nil || string(result["code"]) != "\"Ok\"" {
		return nil, false
	}
	if path == "table" {
		if !validTable(result["durations"], result["distances"], len(coords)) {
			return nil, false
		}
		return map[string]json.RawMessage{"durations": result["durations"], "distances": result["distances"]}, true
	}
	if !validRoute(result["routes"], len(coords)) {
		return nil, false
	}
	return map[string]json.RawMessage{"routes": result["routes"]}, true
}
