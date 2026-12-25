package dispatch

import (
	"context"
	"encoding/json"
	"sla/microservices/dispatch/internal/models"
)

type Resources interface {
	Catalog(context.Context, bool) (json.RawMessage, error)
	Create(context.Context, models.Catalog) (string, error)
	Issue(context.Context, models.Issue) error
	Candidates(context.Context, models.Search) ([]models.Candidate, error)
}
