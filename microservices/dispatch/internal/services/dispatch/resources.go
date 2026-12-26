package dispatch

import (
	"context"
	"encoding/json"
	"sla/internal/trip"
	"sla/microservices/dispatch/internal/models"
	"time"
)

type Resources interface {
	Policy(context.Context, *models.Policy) (models.Policy, error)
	Card(context.Context, models.Operation) (models.Card, error)
	SaveCard(context.Context, models.Operation) error
	Warehouse(context.Context, models.Operation) (json.RawMessage, error)
	Activity(context.Context) (json.RawMessage, error)
	Report(context.Context, string, string, string) (json.RawMessage, error)
	Trip(context.Context, trip.Query) (trip.State, error)
	ZoneSites(context.Context) (json.RawMessage, error)
	Nearest(context.Context, models.Point, string) (string, error)
	Plan(context.Context, string) (json.RawMessage, error)
	Transition(context.Context, string, models.Event) (bool, error)
	Schedule(context.Context, models.Change) ([]models.Route, error)
	Apply(context.Context, models.Change, []models.Route, []models.Route, time.Time) error
	Edit(context.Context, models.Edit) error
	Shifts(context.Context, models.Query) ([]models.Shift, error)
	Receipt(context.Context, string, string) (*models.Receipt, error)
	Commit(context.Context, models.Booking, string, models.Choice) (*models.Receipt, error)
	Catalog(context.Context, bool) (json.RawMessage, error)
	Create(context.Context, models.Catalog) (string, error)
	Issue(context.Context, models.Issue) error
	Candidates(context.Context, models.Search) ([]models.Candidate, error)
}
