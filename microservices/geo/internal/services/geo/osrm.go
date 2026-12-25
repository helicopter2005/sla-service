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
	keys := []string{"routes"}
	if path == "table" {
		keys = []string{"durations", "distances"}
	}
	out := map[string]json.RawMessage{}
	for _, k := range keys {
		if len(result[k]) == 0 || strings.Contains(string(result[k]), "null") {
			return nil, false
		}
		out[k] = result[k]
	}
	return out, true
}
