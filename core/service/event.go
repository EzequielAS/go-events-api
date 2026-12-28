package service

import (
	"context"

	"github.com/EzequielAS/go-events-api/core/domain"
	"github.com/EzequielAS/go-events-api/core/port"
)

type EventService struct {
	eventRepository port.EventRepository
}

func NewEventService(eventRepository port.EventRepository) *EventService {
	return &EventService{
		eventRepository,
	}
}

func (es EventService) CreateEvent(ctx context.Context, event *domain.Event) (*domain.Event, error) {
	event, err := es.eventRepository.CreateEvent(ctx, event)

	if err != nil {
		return &domain.Event{}, domain.ErrInternal
	}

	return event, nil
}

func (es EventService) ListEvents(ctx context.Context) ([]domain.Event, error) {
	events, err := es.eventRepository.ListEvents(ctx)

	if err != nil {
		return []domain.Event{}, domain.ErrInternal
	}

	return events, nil
}
