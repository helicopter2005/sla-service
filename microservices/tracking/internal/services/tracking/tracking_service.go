package tracking

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sla/internal/trip"
	"sla/microservices/tracking/internal/models"
	"sla/microservices/tracking/internal/storage/pgstorage"
	"time"
)

type Service struct{ Store pgstorage.Store }

func digest(raw string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(raw))) }
func verify(ctx context.Context, q trip.Query) (trip.State, error) {
	var s trip.State
	data, _ := json.Marshal(q)
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://dispatch:8080/internal/v1/trip", bytes.NewReader(data))
	req.Header.Set("Authorization", "Bearer "+os.Getenv("TRIP_SECRET"))
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return s, e
	}
	defer res.Body.Close()
	if res.StatusCode == 403 {
		return s, models.Closed
	}
	if res.StatusCode != 200 {
		return s, errors.New("dispatch unavailable")
	}
	return s, json.NewDecoder(res.Body).Decode(&s)
}
func (s Service) GPS(ctx context.Context, employee string, g models.GPS) (bool, error) {
	t, e := verify(ctx, trip.Query{Employee: employee, Shift: g.Shift, RecordedAt: g.RecordedAt})
	if e != nil {
		return false, e
	}
	data, _ := json.Marshal(g)
	return s.Store.Save(ctx, t.Engineer, digest(employee+string(data)), g)
}
func (s Service) Link(ctx context.Context, order string) (string, error) {
	t, e := verify(ctx, trip.Query{Order: order})
	if e != nil {
		return "", e
	}
	token := rand.Text() + rand.Text()
	return token, s.Store.Replace(ctx, order, t.Assignment, digest(token), t.End)
}
func (s Service) Revoke(ctx context.Context, order string) error {
	return s.Store.Replace(ctx, order, "", "", time.Time{})
}
func (s Service) Position(ctx context.Context, token string) (any, error) {
	hash := digest(token)
	grant, e := s.Store.Grant(ctx, hash)
	if e != nil {
		return nil, e
	}
	return s.position(ctx, grant, hash)
}
func (s Service) Fleet(ctx context.Context, order string) (any, error) {
	t, e := verify(ctx, trip.Query{Order: order})
	if e != nil {
		return nil, e
	}
	return s.position(ctx, models.Grant{Order: order, Assignment: t.Assignment}, "")
}
func (s Service) position(ctx context.Context, grant models.Grant, hash string) (any, error) {
	check := func() (trip.State, error) {
		t, e := verify(ctx, trip.Query{Order: grant.Order})
		if e == models.Closed || e == nil && t.Assignment != grant.Assignment {
			if hash != "" {
				s.Store.Close(ctx, grant)
			}
			return t, models.Closed
		}
		return t, e
	}
	t, e := check()
	if e != nil {
		return nil, e
	}
	if t.Status == "confirmed" {
		return map[string]string{"state": "pending"}, nil
	}
	if t.Status != "en_route" || t.Start == nil {
		return nil, models.Closed
	}
	p, e := s.Store.Current(ctx, grant, t)
	if e != nil {
		return nil, e
	}
	if p == nil {
		return map[string]string{"state": "stale"}, nil
	}
	again, e := check()
	if e != nil {
		return nil, e
	}
	if again.Status != "en_route" || again.Start == nil || !again.Start.Equal(*t.Start) || again.Engineer != t.Engineer || again.Shift != t.Shift {
		return nil, models.Closed
	}
	if hash != "" {
		if _, e = s.Store.Grant(ctx, hash); e != nil {
			return nil, e
		}
	}
	ttl := min(time.Until(p.RecordedAt.Add(2*time.Minute)), time.Until(t.End))
	if ttl <= 0 {
		return map[string]string{"state": "stale"}, nil
	}
	return map[string]any{"state": "live", "position": p, "ttlMs": ttl.Milliseconds()}, nil
}
