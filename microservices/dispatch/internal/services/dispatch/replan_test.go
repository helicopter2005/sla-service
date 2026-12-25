package dispatch

import (
	"sla/microservices/dispatch/internal/models"
	"testing"
	"time"
)

func TestReplanConstraints(t *testing.T) {
	now := time.Unix(100000, 0)
	depot := models.Point{Latitude: 57}
	site := models.Point{Latitude: 58}
	m := roads{edge{depot, site}: 60, edge{site, depot}: 120}
	s := models.Route{ID: "shift", Depot: depot, Ready: now, End: after(now, 780), Capacity: map[string]int{"tool": 1, "parts": 3}, Skills: []string{"install"}}
	j := models.Job{Point: site, Start: after(now, 60), End: after(now, 660), Skills: []string{"install"}, Tools: map[string]int{"tool": 1}, Consume: map[string]int{"parts": 2}}
	v := network(s, now, []models.Job{j}, m)
	if len(v.Arcs) != 3 {
		t.Fatal("exact return at shift end must fit")
	}
	s.End = after(s.End, -1)
	if len(network(s, now, []models.Job{j}, m).Arcs) != 2 {
		t.Fatal("late return allowed")
	}
	s.Jobs = []models.Job{j}
	p := start(s, now)
	if p.fits(s, j) || p.stock["tool"] != 1 || s.Capacity["parts"] != 3 {
		t.Fatal("pinned stock")
	}
	j.Consume = nil
	j.Skills = []string{"repair"}
	if p.fits(s, j) {
		t.Fatal("missing skill")
	}
	j.Skills = nil
	j.Tools["tool"] = 2
	if p.fits(s, j) {
		t.Fatal("missing tools")
	}
}
