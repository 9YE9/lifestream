package service

import (
	"context"
	"unicode"

	"events-service/internal/models"
)

type EventService struct {
	repo EventStore
}

func NewEventService(repo EventStore) *EventService {
	return &EventService{repo: repo}
}

type EventStore interface {
	FindEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error)
	FindUnfinishedByType(ctx context.Context, eventType string) (*models.Event, error)
	CreateEvent(ctx context.Context, eventType string) (*models.Event, error)
	FinishEvent(ctx context.Context, event *models.Event) error
}

func (s *EventService) ListEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error) {
	return s.repo.FindEvents(ctx, eventType, offset, limit)
}

func (s *EventService) StartEvent(ctx context.Context, eventType string) (*models.Event, error) {
	if !validateEventType(eventType) {
		return nil, ErrInvalidType
	}

	existing, err := s.repo.FindUnfinishedByType(ctx, eventType)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	return s.repo.CreateEvent(ctx, eventType)
}

func (s *EventService) FinishEvent(ctx context.Context, eventType string) (*models.Event, error) {
	if !validateEventType(eventType) {
		return nil, ErrInvalidType
	}

	event, err := s.repo.FindUnfinishedByType(ctx, eventType)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrNotFound
	}

	if err := s.repo.FinishEvent(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func validateEventType(t string) bool {
	if t == "" {
		return false
	}
	for _, r := range t {
		if !(unicode.IsLower(r) || unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}

var (
	ErrInvalidType = &DomainError{Message: "Invalid event type. Must contain only lowercase letters and numbers"}
	ErrNotFound    = &DomainError{Message: "No unfinished event of specified type found"}
)

type DomainError struct{ Message string }

func (e *DomainError) Error() string { return e.Message }
