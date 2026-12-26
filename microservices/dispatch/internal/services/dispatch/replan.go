package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os/exec"
	"sla/microservices/dispatch/internal/models"
	"slices"
	"sort"
	"time"
)

type vehicle struct {
	Planned  bool           `json:"planned"`
	Fixed    map[string]int `json:"fixed"`
	ID       string         `json:"id"`
	Eligible []int          `json:"eligible"`
	Arcs     [][3]int       `json:"arcs"`
	Capacity map[string]int `json:"capacity"`
}
type cursor struct {
	at    time.Time
	point models.Point
	stock map[string]int
}

func (p *cursor) fits(s models.Route, j models.Job) bool {
	for _, skill := range j.Skills {
		if !slices.Contains(s.Skills, skill) {
			return false
		}
	}
	for k, n := range j.Consume {
		if p.stock[k] < n {
			return false
		}
	}
	for k, n := range j.Tools {
		if p.stock[k] < n {
			return false
		}
	}
	return true
}
func (p *cursor) use(j models.Job) {
	for k, n := range j.Consume {
		p.stock[k] -= n
	}
}
func latest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
func start(s models.Route, now time.Time) cursor {
	p := cursor{at: latest(s.Ready, now), point: s.Depot, stock: maps.Clone(s.Capacity)}
	for _, j := range s.Jobs {
		p.point = j.Point
		p.at = latest(p.at, j.End)
		if j.Forecast != nil {
			p.at = latest(p.at, *j.Forecast)
		}
		if j.Status != "completed" {
			p.use(j)
		}
	}
	if s.Available != nil {
		p.at = latest(p.at, *s.Available)
	}
	return p
}
func network(s models.Route, now time.Time, jobs []models.Job, m roads) vehicle {
	p := start(s, now)
	v := vehicle{ID: s.ID, Eligible: []int{}, Arcs: [][3]int{}, Capacity: p.stock, Planned: s.State == "planned", Fixed: map[string]int{}}
	for _, j := range s.Jobs {
		if j.Status == "completed" {
			continue
		}
		for k, n := range j.Consume {
			v.Fixed[k] += n
		}
		for k, n := range j.Tools {
			v.Fixed[k] = max(v.Fixed[k], n)
		}
	}
	arc := func(i, k int, a, b models.Point, t, limit time.Time) {
		n := m.seconds(a, b)
		if k == -1 && s.FinishOnSite {
			n = 0
		}
		if n >= 0 && !after(t, n).After(limit) {
			v.Arcs = append(v.Arcs, [3]int{i, k, n})
		}
	}
	if !s.End.After(now) && len(s.Jobs) == 0 {
		v.Arcs = append(v.Arcs, [3]int{-1, -1, 0})
		return v
	}
	arc(-1, -1, p.point, s.Depot, p.at, s.End)
	for i, j := range jobs {
		if j.LockedTo != "" && j.LockedTo != s.ID || !p.fits(s, j) || j.Start.Before(p.at) || j.End.After(s.End) {
			continue
		}
		arc(-1, i, p.point, j.Point, p.at, j.Start)
		arc(i, -1, j.Point, s.Depot, j.End, s.End)
		for _, k := range v.Eligible {
			a := jobs[k]
			arc(k, i, a.Point, j.Point, a.End, j.Start)
		}
		v.Eligible = append(v.Eligible, i)
	}
	return v
}
func global(ctx context.Context, jobs []models.Job, vehicles []vehicle, warehouse map[string]int) (string, []string, error) {
	var answer struct {
		Status      string
		Assignments []string
	}
	body, e := json.Marshal(map[string]any{"jobs": jobs, "vehicles": vehicles, "warehouse": warehouse})
	if e != nil {
		return "", nil, e
	}
	cmd := exec.CommandContext(ctx, "python", "/global_plan.py")
	cmd.Stdin = bytes.NewReader(body)
	raw, e := cmd.Output()
	if e != nil {
		return "", nil, e
	}
	if json.Unmarshal(raw, &answer) != nil {
		return "", nil, unavailable
	}
	if answer.Status == "INFEASIBLE" {
		return answer.Status, nil, models.Conflict
	}
	if len(answer.Assignments) != len(jobs) || (answer.Status != "OPTIMAL" && answer.Status != "FEASIBLE") {
		return "", nil, unavailable
	}
	return answer.Status, answer.Assignments, nil
}
func (s Service) Replan(ctx context.Context, c models.Change) (models.Revision, error) {
	old, e := s.Resources.Schedule(ctx, c)
	result := models.Revision{Routes: old, Status: "current"}
	if e == nil && c.Action == "schedule" {
		m := roads{}
		for i := range old {
			v := &old[i]
			if v.FinishOnSite {
				continue
			}
			if len(v.Jobs) == 0 {
				v.ReturnSeconds = new(int)
				continue
			}
			last := v.Jobs[len(v.Jobs)-1].Point
			if m.load(ctx, models.Shift{Depot: v.Depot}, last) == nil {
				n := m.seconds(last, v.Depot)
				if n >= 0 {
					v.ReturnSeconds = &n
				}
			}
		}
		return result, nil
	}
	if e != nil {
		return result, e
	}
	if len(old) == 0 {
		return result, models.Invalid
	}
	now := time.Now()
	routes := slices.Clone(old)
	jobs := []models.Job{}
	found := c.Action == "optimize"
	points := models.Shift{Depot: old[0].Depot}
	for i := range routes {
		v := &routes[i]
		v.Jobs = []models.Job{}
		if c.Action == "delay" && c.Shift == v.ID {
			if !c.Until.After(now) || c.Until.Before(v.Ready) {
				return result, models.Invalid
			}
			if c.Until.After(v.End) {
				return result, models.Invalid
			}
			v.Available = c.Until
			found = true
		}
		for _, j := range old[i].Jobs {
			movable := j.Status == "confirmed" && j.Start.After(now) && j.Forecast == nil
			if c.Action == "move" && j.ID == c.Order {
				if !movable || j.Manual || c.Until == nil || !c.Until.After(now) || c.Version != v.Version || c.From != v.ID {
					return result, models.Conflict
				}
				j.End = c.Until.Add(j.End.Sub(j.Start))
				j.Start = *c.Until
				found = true
			}
			if c.Action == "cancel" && j.ID == c.Order {
				if c.From != "" && (c.From != v.ID || c.Version != v.Version) {
					return result, models.Conflict
				}
				if !movable {
					return result, models.Conflict
				}
				found = true
				continue
			}
			if c.Action == "delay" && j.ID == c.Order {
				if j.Status != "in_progress" || !c.Until.After(j.End) || !c.Until.After(now) {
					return result, models.Invalid
				}
				j.Forecast = c.Until
				found = true
			}
			points.Visits = append(points.Visits, models.Visit{Point: j.Point})
			if movable {
				if (c.Action == "move" && j.ID != c.Order) || j.Manual || c.Action == "assign" || c.Action == "release" {
					j.LockedTo = v.ID
				}
				if (c.Action == "assign" || c.Action == "release") && j.ID == c.Order {
					if c.From != v.ID || c.Version != v.Version {
						return result, models.Conflict
					}
					found = true
					j.Manual = c.Action == "assign"
					if j.Manual {
						j.LockedTo = c.Shift
					}
				}
				jobs = append(jobs, j)
			} else {
				v.Jobs = append(v.Jobs, j)
			}
		}
	}
	if !found {
		return result, models.Invalid
	}
	sort.Slice(jobs, func(i, j int) bool {
		if jobs[i].Start.Equal(jobs[j].Start) {
			return jobs[i].ID < jobs[j].ID
		}
		return jobs[i].Start.Before(jobs[j].Start)
	})
	m := roads{}
	if e = m.load(ctx, points, points.Depot); e != nil {
		return result, e
	}
	fleet := []vehicle{}
	for _, v := range routes {
		fleet = append(fleet, network(v, now, jobs, m))
	}
	status, ids, e := global(ctx, jobs, fleet, old[0].Warehouse)
	if e == models.Conflict {
		result.Status = "conflict"
		result.Conflict = "Нельзя сохранить все окна и ограничения смен. Добавьте смену с нужными навыками и комплектом или согласуйте перенос."
		for _, j := range jobs {
			result.Notify = append(result.Notify, j.ID)
		}
		return result, e
	}
	if e != nil {
		return result, e
	}
	// Revalidate the solver result using the actual sequence and remaining quantities.
	seen := 0
	for i := range routes {
		v := &routes[i]
		p := start(*v, now)
		for k, id := range ids {
			if id != v.ID {
				continue
			}
			j := jobs[k]
			if j.LockedTo != "" && id != j.LockedTo {
				return result, unavailable
			}
			j.LockedTo = ""
			j.Travel = m.seconds(p.point, j.Point)
			if !p.fits(*v, j) || j.Travel < 0 || after(p.at, j.Travel).After(j.Start) || !j.End.After(j.Start) {
				return result, unavailable
			}
			p.use(j)
			p.at = j.End
			p.point = j.Point
			if j.Previous != v.ID {
				result.Moved++
			}
			v.Jobs = append(v.Jobs, j)
			result.Seconds += j.Travel
			seen++
		}
		if len(v.Jobs) == 0 && !v.End.After(now) {
			continue
		}
		back := m.seconds(p.point, v.Depot)
		if v.FinishOnSite {
			back = 0
		}
		if back < 0 || after(p.at, back).After(v.End) {
			return result, unavailable
		}
		result.Seconds += back
	}
	if seen != len(jobs) {
		return result, unavailable
	}
	if e = s.Resources.Apply(ctx, c, old, routes, now); e != nil {
		return result, e
	}
	result.Status = status
	result.Routes = routes
	return result, nil
}
