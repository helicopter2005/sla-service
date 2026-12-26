package models

import (
	"encoding/json"
	"errors"
	"time"
)

var Invalid = errors.New("invalid request")
var Reused = errors.New("key reused")

type Point struct{ Latitude, Longitude float64 }
type Query struct {
	Branch  string `json:"branch"`
	Service string `json:"service"`
	Address string `json:"address"`
	Days    int    `json:"days"`
}
type Booking struct {
	Query
	Key     string    `json:"key"`
	Window  time.Time `json:"window"`
	Name    string    `json:"name"`
	Contact string    `json:"contact"`
	Details Details   `json:"details,omitzero"`
}
type Visit struct {
	Start, End time.Time
	Point
}
type Shift struct {
	FinishOnSite     bool
	ID, Zone         string
	Ready, End       time.Time
	Minutes, Version int
	Depot            Point
	Visits           []Visit
}
type Choice struct {
	Shift                     Shift
	Start                     time.Time
	Index, Travel, Next, Cost int
	Destination               Point
}
type Receipt struct {
	Code   string    `json:"code"`
	Order  string    `json:"order"`
	Status string    `json:"status"`
	Window time.Time `json:"window"`
}
type EngineerAccount struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Catalog struct {
	Account      *EngineerAccount `json:"account,omitempty"`
	FinishOnSite bool             `json:"finishOnSite"`
	Employee     string           `json:"employee"`
	Kind         string           `json:"kind"`
	Name         string           `json:"name"`
	Address      string           `json:"address"`
	Latitude     float64          `json:"latitude"`
	Longitude    float64          `json:"longitude"`
	Branch       string           `json:"branch"`
	Engineer     string           `json:"engineer"`
	Minutes      int              `json:"minutes"`
	Start        time.Time        `json:"start"`
	End          time.Time        `json:"end"`
	Consumable   bool             `json:"consumable"`
	Skills       []string         `json:"skills"`
	Equipment    map[string]int   `json:"equipment"`
}
type Edit struct {
	Kind    string
	ID      string
	Changes map[string]json.RawMessage
}
