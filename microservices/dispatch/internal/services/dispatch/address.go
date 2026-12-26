package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sla/microservices/dispatch/internal/models"
)

func Resolve(ctx context.Context, address string) (models.Point, error) {
	var point models.Point
	body, _ := json.Marshal(map[string]string{"address": address})
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://geo:8080/v1/geocode", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return point, e
	}
	defer res.Body.Close()
	if res.StatusCode == 400 {
		return point, models.Invalid
	}
	var coords struct{ Latitude, Longitude *float64 }
	if res.StatusCode != 200 || (res.Header.Get("X-Mock") != "true" && res.Header.Get("X-Source") != "osm") || json.NewDecoder(res.Body).Decode(&coords) != nil || coords.Latitude == nil || coords.Longitude == nil {
		return point, unavailable
	}
	return models.Point{Latitude: *coords.Latitude, Longitude: *coords.Longitude}, nil
}
