package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"events-service/internal/handlers"
	router "events-service/internal/http"
	"events-service/internal/models"
	"events-service/internal/service"
)

type fakeService struct {
	list   func(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error)
	start  func(ctx context.Context, eventType string) (*models.Event, error)
	finish func(ctx context.Context, eventType string) (*models.Event, error)
}

func (f *fakeService) ListEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error) {
	return f.list(ctx, eventType, offset, limit)
}
func (f *fakeService) StartEvent(ctx context.Context, eventType string) (*models.Event, error) {
	return f.start(ctx, eventType)
}
func (f *fakeService) FinishEvent(ctx context.Context, eventType string) (*models.Event, error) {
	return f.finish(ctx, eventType)
}

func TestGetEvents_OK(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		list: func(_ context.Context, _ string, _, _ int) ([]models.Event, error) {
			return []models.Event{{Type: "task", State: 0}}, nil
		},
	})
	h := router.NewRouter(s)
	r := httptest.NewRequest(http.MethodGet, "/v1", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var out []models.EventResponse
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(out) != 1 || out[0].Type != "task" {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestStartEvent_BadBody(t *testing.T) {
	s := handlers.NewServer(&fakeService{})
	h := router.NewRouter(s)
	r := httptest.NewRequest(http.MethodPost, "/v1/start", bytes.NewBufferString("{"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestStartEvent_InvalidType(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		start: func(ctx context.Context, eventType string) (*models.Event, error) { return nil, service.ErrInvalidType },
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"BAD_"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/start", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestStartEvent_InternalError(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		start: func(ctx context.Context, eventType string) (*models.Event, error) {
			return nil, context.DeadlineExceeded
		},
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"ok"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/start", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected JSON content type, got %s", ct)
	}
}

func TestFinishEvent_InvalidType(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		finish: func(ctx context.Context, eventType string) (*models.Event, error) { return nil, service.ErrInvalidType },
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"BAD_"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/finish", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestFinishEvent_NotFound(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		finish: func(ctx context.Context, eventType string) (*models.Event, error) { return nil, service.ErrNotFound },
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"task"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/finish", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestFinishEvent_InternalError(t *testing.T) {
	s := handlers.NewServer(&fakeService{
		finish: func(ctx context.Context, eventType string) (*models.Event, error) {
			return nil, context.DeadlineExceeded
		},
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"task"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/finish", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestFinishEvent_Success(t *testing.T) {
	evt := &models.Event{Type: "task", State: 1}
	s := handlers.NewServer(&fakeService{
		finish: func(ctx context.Context, eventType string) (*models.Event, error) { return evt, nil },
	})
	h := router.NewRouter(s)
	body := bytes.NewBufferString(`{"type":"task"}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/finish", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetEvents_PaginationClampAndType(t *testing.T) {
	captured := struct {
		offset, limit int
		typ           string
	}{}
	s := handlers.NewServer(&fakeService{
		list: func(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error) {
			captured.offset, captured.limit, captured.typ = offset, limit, eventType
			return []models.Event{}, nil
		},
	})
	h := router.NewRouter(s)
	r := httptest.NewRequest(http.MethodGet, "/v1?offset=-10&limit=500&type=abc", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if captured.offset != 0 || captured.limit != 100 || captured.typ != "abc" {
		t.Fatalf("unexpected clamp or type: %+v", captured)
	}
}

func TestRouter_NotFound_JSON(t *testing.T) {
	s := handlers.NewServer(&fakeService{})
	h := router.NewRouter(s)
	r := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected JSON content type, got %s", ct)
	}
}
