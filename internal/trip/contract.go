// Package trip is the wire contract for Dispatch's internal K6 endpoint.
package trip

import "time"

type Query struct {
	Order      string
	Shift      string
	Employee   string
	RecordedAt time.Time
}
type State struct {
	Assignment string
	Shift      string
	Engineer   string
	Status     string
	Start      *time.Time
	End        time.Time
}
