package port

import (
	"context"

	"github.com/EzequielAS/go-events-api/core/domain"
)

type EventService interface {
	CreateEvent(ctx context.Context, event *domain.Event) (*domain.Event, error)
	ListEvents(ctx context.Context) ([]domain.Event, error)
}

type EventRepository interface {
	CreateEvent(ctx context.Context, event *domain.Event) (*domain.Event, error)
	ListEvents(ctx context.Context) ([]domain.Event, error)
}
