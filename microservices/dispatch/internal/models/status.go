package models

import (
	"errors"
	"time"
)

var Forbidden = errors.New("not assigned")

type Event struct {
	EventID    string    `json:"eventId"`
	Order      string    `json:"order"`
	Shift      string    `json:"shift"`
	Version    int       `json:"version"`
	Status     string    `json:"status"`
	RecordedAt time.Time `json:"recordedAt"`
}

func (e Event) Follows(previous string) bool {
	return e.Status != "" && map[string]string{"confirmed": "en_route", "en_route": "arrived", "arrived": "in_progress", "in_progress": "completed"}[previous] == e.Status
}
