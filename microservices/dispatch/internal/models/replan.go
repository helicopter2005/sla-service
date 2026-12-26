package models

import "time"

type Change struct {
	NewDay  string `json:"-"`
	From    string
	Version int
	Branch  string
	Day     string
	Shift   string
	Order   string
	Until   *time.Time
	Action  string `json:"-"`
	Actor   string `json:"-"`
}
type Job struct {
	Manual           bool
	LockedTo         string `json:"-"`
	Address, Service string
	Arrived          *time.Time
	ID, Status       string
	Start, End       time.Time
	Forecast         *time.Time
	Point
	Skills         []string
	Consume, Tools map[string]int
	Previous       string `json:"previous"`
	Travel         int
}
type Route struct {
	Warehouse     map[string]int `json:"-"`
	FinishOnSite  bool
	Name, State   string
	ReturnSeconds *int
	ID, Engineer  string
	Version       int
	Depot         Point
	Ready, End    time.Time
	Available     *time.Time
	Skills        []string
	Capacity      map[string]int
	Jobs          []Job
}
type Revision struct {
	Status   string   `json:"status"`
	Routes   []Route  `json:"routes"`
	Seconds  int      `json:"seconds"`
	Moved    int      `json:"moved"`
	Conflict string   `json:"conflict,omitempty"`
	Notify   []string `json:"notify,omitempty"`
}
