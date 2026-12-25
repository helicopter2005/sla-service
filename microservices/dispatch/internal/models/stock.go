package models

// Reserved covers outstanding visits only. Reusable tools are shared by sequential visits.
type Stock struct {
	ID                               string
	Planned                          *int
	Issued, Used, Returned, Reserved int
	Consumable                       bool
}

func (s Stock) Available(active bool) int {
	var capacity int
	if active {
		capacity = s.Issued - s.Used - s.Returned
	} else if s.Planned != nil {
		capacity = *s.Planned
	}
	if capacity < s.Reserved {
		return 0
	}
	if s.Consumable {
		return capacity - s.Reserved
	}
	return capacity
}
func (s Stock) CanIssue(quantity int) bool {
	return s.Planned != nil && quantity >= s.Reserved && quantity <= *s.Planned && s.Issued == 0 && s.Used == 0 && s.Returned == 0
}
