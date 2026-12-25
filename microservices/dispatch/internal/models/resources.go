package models

import (
	"errors"
	"time"
)

var Conflict = errors.New("shift unavailable or incomplete issue")

type Issue struct {
	Shift      string         `json:"shift"`
	Quantities map[string]int `json:"quantities"`
}
type Search struct {
	Branch  string    `json:"branch"`
	Service string    `json:"service"`
	At      time.Time `json:"at"`
}
type Candidate struct {
	Shift    string `json:"shift"`
	Engineer string `json:"engineer"`
	Version  int    `json:"version"`
	Minutes  int    `json:"minutes"`
}
