package models

import (
	"context"
	"encoding/json"
	"time"
	"unicode/utf8"
)

type Policy struct {
	Factor                             float64
	Horizon, Step, Preparation, Target int
}
type key struct{}

func WithPolicy(ctx context.Context, p Policy) context.Context {
	return context.WithValue(ctx, key{}, p)
}
func Rules(ctx context.Context) Policy { p, _ := ctx.Value(key{}).(Policy); return p }

type Details struct{ Entrance, Floor, Apartment, Intercom, Note string }

func (d Details) Valid() bool {
	for _, v := range []string{d.Entrance, d.Floor, d.Apartment, d.Intercom} {
		if utf8.RuneCountInString(v) > 32 {
			return false
		}
	}
	return utf8.RuneCountInString(d.Note) <= 500
}

type Operation struct {
	Deltas                                                       map[string]int
	KitRevision                                                  *int64
	CancelExpired                                                bool
	Order, Code, Action, Branch, Shift, Equipment, Name, Contact string
	Until                                                        *time.Time
	Details                                                      Details
	Delta                                                        int
	Actor                                                        string `json:"-"`
}
type Card struct {
	Branch, Day, Shift, Status, Name, Contact, Address, Service, Engineer string
	Version                                                               int
	Window, End                                                           time.Time
	Details                                                               Details
	Events, Items, Assignments                                            json.RawMessage
}
