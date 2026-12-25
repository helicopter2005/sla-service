package models

import "testing"

func TestStock(t *testing.T) {
	planned := 10
	s := Stock{Planned: &planned, Reserved: 3, Consumable: true}
	if s.Available(false) != 7 || s.CanIssue(2) || !s.CanIssue(8) || s.CanIssue(11) {
		t.Fatal("planned capacity")
	}
	s.Issued = 8
	s.Used = 2
	s.Returned = 1
	if s.Available(true) != 2 || s.CanIssue(8) {
		t.Fatal("active balance or repeated issue")
	}
	s.Consumable = false
	if s.Available(true) != 5 {
		t.Fatal("reusable tools")
	}
	s.Reserved = 6
	if s.Available(true) != 0 {
		t.Fatal("shortage")
	}
	if (Stock{}).Available(false) != 0 {
		t.Fatal("unknown plan")
	}
}
