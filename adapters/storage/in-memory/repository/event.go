package repository

import (
	"context"

	"github.com/EzequielAS/go-events-api/core/domain"
)

var events = []domain.Event{}

type EventInMemoryRepository struct{}

func NewEventInMemoryRepository() *EventInMemoryRepository {
	return &EventInMemoryRepository{}
}

func (er EventInMemoryRepository) CreateEvent(ctx context.Context, event *domain.Event) (*domain.Event, error) {
	currentEvent := *event
	events = append(events, currentEvent)

	return &currentEvent, nil
}

func (er EventInMemoryRepository) ListEvents(ctx context.Context) ([]domain.Event, error) {
	return events, nil
}
