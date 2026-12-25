package dispatch

import (
	"context"
	"sla/microservices/dispatch/internal/models"
)

type Resources interface {
	Issue(context.Context, models.Issue) error
	Candidates(context.Context, models.Search) ([]models.Candidate, error)
}
