package dispatch

import (
	"context"
	"encoding/json"
	"sla/microservices/dispatch/internal/models"
)

type Resources interface {
	Shifts(context.Context, models.Query) ([]models.Shift, error)
	Receipt(context.Context, string, string) (*models.Receipt, error)
	Commit(context.Context, models.Booking, string, models.Choice) (*models.Receipt, error)
	Catalog(context.Context, bool) (json.RawMessage, error)
	Create(context.Context, models.Catalog) (string, error)
	Issue(context.Context, models.Issue) error
	Candidates(context.Context, models.Search) ([]models.Candidate, error)
}
