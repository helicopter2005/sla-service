package geo

import "encoding/json"

type metric struct{ Duration, Distance *float64 }

func (m metric) valid() bool {
	return m.Duration != nil && m.Distance != nil && *m.Duration >= 0 && *m.Distance >= 0
}

func validRoute(raw json.RawMessage, n int) bool {
	var routes []struct {
		metric
		Legs     []metric
		Geometry struct {
			Type        string
			Coordinates [][]float64
		}
	}
	if json.Unmarshal(raw, &routes) != nil || len(routes) != 1 {
		return false
	}
	r := routes[0]
	if !r.valid() || len(r.Legs) != n-1 || r.Geometry.Type != "LineString" || len(r.Geometry.Coordinates) < 2 {
		return false
	}
	for _, leg := range r.Legs {
		if !leg.valid() {
			return false
		}
	}
	for _, p := range r.Geometry.Coordinates {
		if len(p) != 2 || p[0] < -180 || p[0] > 180 || p[1] < -90 || p[1] > 90 {
			return false
		}
	}
	return true
}

// OSRM returns null for an unreachable directed pair. Keep other pairs usable.
func validTable(durations, distances json.RawMessage, n int) bool {
	var d, m [][]*float64
	if json.Unmarshal(durations, &d) != nil || json.Unmarshal(distances, &m) != nil || len(d) != n || len(m) != n {
		return false
	}
	for i, row := range d {
		if len(row) != n || len(m[i]) != n {
			return false
		}
		for j, v := range row {
			if v == nil && m[i][j] == nil {
				continue
			}
			if !(metric{v, m[i][j]}).valid() {
				return false
			}
		}
	}
	return true
}
