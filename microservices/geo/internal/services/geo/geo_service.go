package geo

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

type location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type entry struct{ label, key string }
type Service struct {
	Mock    bool
	points  map[string]location
	entries []entry
	City    bool
}

func New(mock bool, graph string) (Service, error) {
	s := Service{Mock: mock, City: graph == "tyumen"}
	if s.City {
		if mock {
			return s, fmt.Errorf("city requires real roads")
		}
		data, e := os.ReadFile("/graph/addresses.json")
		if e != nil {
			return s, e
		}
		if e = json.Unmarshal(data, &s.points); e != nil || len(s.points) == 0 {
			return s, fmt.Errorf("invalid address index")
		}
	} else {
		s.points = map[string]location{"Фикстура": {57.16, 65.53}, "Фикстура 2": {57.16, 65.54}, "Фикстура 3": {57.1522, 65.54}}
	}
	for label, p := range s.points {
		if p.Latitude < 56.98 || p.Latitude > 57.36 || p.Longitude < 65.2 || p.Longitude > 65.95 {
			return s, fmt.Errorf("address out of bounds")
		}
		s.entries = append(s.entries, entry{label, normalize(label)})
	}
	sort.Slice(s.entries, func(i, j int) bool { return s.entries[i].label < s.entries[j].label })
	return s, nil
}

func normalize(v string) string {
	fields := strings.FieldsFunc(strings.ReplaceAll(strings.ToLower(v), "ё", "е"), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	keep := fields[:0]
	for _, f := range fields {
		switch f {
		case "тюмень", "г", "улица", "ул", "д", "дом":
			continue
		}
		keep = append(keep, f)
	}
	return strings.Join(keep, " ")
}

func (s Service) Suggest(query string) []string {
	q := normalize(query)
	exact, partial := []string{}, []string{}
	if len([]rune(q)) < 2 {
		return exact
	}
	tokens := strings.Fields(q)
	for _, e := range s.entries {
		match := true
		for _, t := range tokens {
			if !strings.Contains(" "+e.key, " "+t) {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		if e.key == q {
			exact = append(exact, e.label)
		} else if len(partial) < 8 {
			partial = append(partial, e.label)
		}
	}
	out := append(exact, partial...)
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func (s Service) Geocode(address string) (location, bool) {
	p, ok := s.points[address]
	return p, ok
}
