package service

import (
	"context"
	"errors"
	"testing"

	"events-service/internal/models"
)

type mockStore struct {
	findEvents           func(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error)
	findUnfinishedByType func(ctx context.Context, eventType string) (*models.Event, error)
	createEvent          func(ctx context.Context, eventType string) (*models.Event, error)
	finishEvent          func(ctx context.Context, event *models.Event) error
}

func (m *mockStore) FindEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error) {
	return m.findEvents(ctx, eventType, offset, limit)
}
func (m *mockStore) FindUnfinishedByType(ctx context.Context, eventType string) (*models.Event, error) {
	return m.findUnfinishedByType(ctx, eventType)
}
func (m *mockStore) CreateEvent(ctx context.Context, eventType string) (*models.Event, error) {
	return m.createEvent(ctx, eventType)
}
func (m *mockStore) FinishEvent(ctx context.Context, event *models.Event) error {
	return m.finishEvent(ctx, event)
}

func TestStartEvent_InvalidType(t *testing.T) {
	svc := NewEventService(&mockStore{})
	if _, err := svc.StartEvent(context.Background(), "Invalid_"); err == nil || !errors.Is(err, ErrInvalidType) {
		t.Fatalf("expected ErrInvalidType, got %v", err)
	}
}

func TestStartEvent_ReturnsExisting(t *testing.T) {
	existing := &models.Event{Type: "task", State: 0}
	svc := NewEventService(&mockStore{
		findUnfinishedByType: func(ctx context.Context, eventType string) (*models.Event, error) { return existing, nil },
	})
	got, err := svc.StartEvent(context.Background(), "task")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != existing {
		t.Fatalf("expected existing event returned")
	}
}

func TestStartEvent_CreatesNew(t *testing.T) {
	created := &models.Event{Type: "task", State: 0}
	svc := NewEventService(&mockStore{
		findUnfinishedByType: func(ctx context.Context, eventType string) (*models.Event, error) { return nil, nil },
		createEvent:          func(ctx context.Context, eventType string) (*models.Event, error) { return created, nil },
	})
	got, err := svc.StartEvent(context.Background(), "task")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != created {
		t.Fatalf("expected created event returned")
	}
}

func TestFinishEvent_InvalidType(t *testing.T) {
	svc := NewEventService(&mockStore{})
	if _, err := svc.FinishEvent(context.Background(), "Bad_"); err == nil || !errors.Is(err, ErrInvalidType) {
		t.Fatalf("expected ErrInvalidType, got %v", err)
	}
}

func TestFinishEvent_NotFound(t *testing.T) {
	svc := NewEventService(&mockStore{
		findUnfinishedByType: func(ctx context.Context, eventType string) (*models.Event, error) { return nil, nil },
	})
	if _, err := svc.FinishEvent(context.Background(), "task"); err == nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestFinishEvent_Success(t *testing.T) {
	evt := &models.Event{Type: "task", State: 0}
	finishedCalled := false
	svc := NewEventService(&mockStore{
		findUnfinishedByType: func(ctx context.Context, eventType string) (*models.Event, error) { return evt, nil },
		finishEvent: func(ctx context.Context, event *models.Event) error {
			finishedCalled = true
			event.State = 1
			return nil
		},
	})
	got, err := svc.FinishEvent(context.Background(), "task")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !finishedCalled || got.State != 1 {
		t.Fatalf("expected finish called and state updated")
	}
}
