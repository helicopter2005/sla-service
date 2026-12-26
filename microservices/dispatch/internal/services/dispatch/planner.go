package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"os/exec"
	"sla/microservices/dispatch/internal/models"
	"sort"
	"time"
	_ "time/tzdata"
)

var unavailable = errors.New("planner unavailable")

type edge struct{ From, To models.Point }
type roads map[edge]int

func (m roads) seconds(a, b models.Point) int {
	if a == b {
		return 0
	}
	n, ok := m[edge{a, b}]
	if !ok {
		return -1
	}
	return n
}
func (m roads) load(ctx context.Context, s models.Shift, target models.Point) error {
	points := []models.Point{}
	add := func(p models.Point) {
		for _, v := range points {
			if v == p {
				return
			}
		}
		points = append(points, p)
	}
	add(s.Depot)
	add(target)
	for _, v := range s.Visits {
		add(v.Point)
	}
	needed := false
	for _, a := range points {
		for _, b := range points {
			if _, ok := m[edge{a, b}]; a != b && !ok {
				needed = true
			}
		}
	}
	if !needed {
		return nil
	}
	body, _ := json.Marshal(map[string]any{"points": points})
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://geo:8080/v1/matrix", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	var table struct{ Durations [][]*float64 }
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&table) != nil || len(table.Durations) != len(points) {
		return unavailable
	}
	for i, row := range table.Durations {
		if len(row) != len(points) {
			return unavailable
		}
		for j, v := range row {
			m[edge{points[i], points[j]}] = plannedSeconds(v, models.Rules(ctx).Factor)
		}
	}
	return nil
}

// Apply the dispatch policy once at the raw matrix boundary, before rounding.
func plannedSeconds(raw *float64, travelFactor float64) int {
	if raw == nil || *raw < 0 {
		return -1
	}

	return int(math.Ceil(*raw * travelFactor))
}

func after(t time.Time, n int) time.Time { return t.Add(time.Duration(n) * time.Second) }

// Check the entire itinerary independently of the insertion cost.
func valid(s models.Shift, m roads, visits []models.Visit, now time.Time) bool {
	t, p := s.Ready, s.Depot
	for _, v := range visits {
		n := m.seconds(p, v.Point)
		if n < 0 || !v.Start.Before(v.End) || after(t, n).After(v.Start) {
			return false
		}
		if v.Start.After(now) && t.Before(now) && after(now, n).After(v.Start) {
			return false
		}
		t, p = v.End, v.Point
	}
	if s.FinishOnSite {
		return !t.After(s.End)
	}
	n := m.seconds(p, s.Depot)
	return n >= 0 && !after(t, n).After(s.End)
}
func options(s models.Shift, m roads, target models.Point, now, limit time.Time, step time.Duration, groups map[time.Time][]models.Choice) {
	duration := time.Duration(s.Minutes) * time.Minute
	for i := 0; i <= len(s.Visits); i++ {
		prev, next := s.Depot, s.Depot
		ready, deadline := s.Ready, s.End
		if i > 0 {
			prev = s.Visits[i-1].Point
			ready = s.Visits[i-1].End
		}
		if i < len(s.Visits) {
			next = s.Visits[i].Point
			deadline = s.Visits[i].Start
		}
		if ready.Before(now) {
			ready = now
		}
		a, b, old := m.seconds(prev, target), m.seconds(target, next), m.seconds(prev, next)
		if s.FinishOnSite && i == len(s.Visits) {
			b, old = 0, 0
		}
		if a < 0 || b < 0 || old < 0 {
			continue
		}
		first := after(ready, a).UTC().Add(step - time.Nanosecond).Truncate(step)
		for t := first; t.Before(limit) && !after(t.Add(duration), b).After(deadline); t = t.Add(step) {
			v := append([]models.Visit{}, s.Visits[:i]...)
			v = append(v, models.Visit{Start: t, End: t.Add(duration), Point: target})
			v = append(v, s.Visits[i:]...)
			if valid(s, m, v, now) {
				groups[t] = append(groups[t], models.Choice{Shift: s, Index: i, Start: t, Destination: target, Cost: a + b - old, Travel: a, Next: b})
			}
		}
	}
}
func solve(ctx context.Context, groups map[time.Time][]models.Choice) ([]models.Choice, error) {
	slots := make([]time.Time, 0, len(groups))
	for t := range groups {
		slots = append(slots, t)
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Before(slots[j]) })
	if len(slots) == 0 {
		return nil, nil
	}
	costs := make([][]int, len(slots))
	for i, t := range slots {
		for _, c := range groups[t] {
			costs[i] = append(costs[i], c.Cost)
		}
	}
	input, _ := json.Marshal(costs)
	cmd := exec.CommandContext(ctx, "python", "/solve.py")
	cmd.Stdin = bytes.NewReader(input)
	out, e := cmd.Output()
	if e != nil {
		return nil, e
	}
	var ranks []int
	if json.Unmarshal(out, &ranks) != nil || len(ranks) != len(slots) {
		return nil, unavailable
	}
	result := []models.Choice{}
	for i, k := range ranks {
		choices := groups[slots[i]]
		if k < 0 || k >= len(choices) {
			return nil, unavailable
		}
		result = append(result, choices[k])
	}
	return result, nil
}
func (s Service) Search(ctx context.Context, q *models.Query) ([]models.Choice, error) {
	if q.Days < 1 || q.Days > models.Rules(ctx).Horizon {
		return nil, models.Invalid
	}
	target, e := Resolve(ctx, q.Address)
	if e != nil {
		return nil, e
	}
	q.Branch, e = s.Resources.Nearest(ctx, target, q.Service)
	if e != nil || q.Branch == "" {
		return nil, e
	}
	shifts, e := s.Resources.Shifts(ctx, *q)
	if e != nil {
		return nil, e
	}
	groups := map[time.Time][]models.Choice{}
	m := roads{}
	for _, shift := range shifts {
		zone, e := time.LoadLocation(shift.Zone)
		if e != nil {
			return nil, e
		}
		now := time.Now().In(zone)
		limit := time.Date(now.Year(), now.Month(), now.Day()+q.Days, 0, 0, 0, 0, zone)
		if e = m.load(ctx, shift, target); e != nil {
			return nil, e
		}
		options(shift, m, target, time.Now(), limit, time.Minute*time.Duration(models.Rules(ctx).Step), groups)
	}
	return solve(ctx, groups)
}
