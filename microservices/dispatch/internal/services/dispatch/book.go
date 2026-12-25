package dispatch

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sla/microservices/dispatch/internal/models"
	"time"
)

func (s Service) Confirm(ctx context.Context, b models.Booking) (*models.Receipt, []models.Choice, error) {
	b.Branch = "" // never trust a client-selected branch
	b.Window = b.Window.UTC()
	data, _ := json.Marshal(b)
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	for attempt := 0; attempt < 3; attempt++ {
		if saved, e := s.Resources.Receipt(ctx, b.Key, hash); saved != nil || e != nil {
			return saved, nil, e
		}
		choices, e := s.Search(ctx, &b.Query)
		if e != nil {
			return nil, nil, e
		}
		var selected *models.Choice
		for _, c := range choices {
			if c.Start.Equal(b.Window) {
				selected = &c
				break
			}
		}
		if selected == nil || attempt == 2 {
			if saved, e := s.Resources.Receipt(ctx, b.Key, hash); saved != nil || e != nil {
				return saved, nil, e
			}
			return nil, choices, models.Conflict
		}
		if time.Until(selected.Start) <= time.Duration(selected.Travel)*time.Second {
			continue
		}
		saved, e := s.Resources.Commit(ctx, b, hash, *selected)
		if !errors.Is(e, models.Conflict) {
			return saved, nil, e
		}
	}
	return nil, nil, models.Conflict
}
