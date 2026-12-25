package models

import (
	"errors"
	"time"
)

type GPS struct {
	EventID    string    `json:"eventId"`
	Shift      string    `json:"shift"`
	RecordedAt time.Time `json:"recordedAt"`
	Latitude   *float64  `json:"latitude"`
	Longitude  *float64  `json:"longitude"`
	Accuracy   *float64  `json:"accuracyMeters,omitempty"`
}
type Position struct {
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	RecordedAt time.Time `json:"recordedAt"`
}
type Grant struct{ Order, Assignment string }

var Closed = errors.New("access closed")
var Conflict = errors.New("event conflict")
