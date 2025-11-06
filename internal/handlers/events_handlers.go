package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"events-service/internal/models"
	"events-service/internal/service"
)

type Server struct {
	service EventUseCase
}

func NewServer(svc EventUseCase) *Server {
	return &Server{service: svc}
}

type EventUseCase interface {
	ListEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error)
	StartEvent(ctx context.Context, eventType string) (*models.Event, error)
	FinishEvent(ctx context.Context, eventType string) (*models.Event, error)
}

func (s *Server) GetEventsHandler(w http.ResponseWriter, r *http.Request) {
	offset := 0
	if offStr := r.URL.Query().Get("offset"); offStr != "" {
		if v, err := strconv.Atoi(offStr); err == nil {
			offset = v
		}
	}
	limit := 100
	if limStr := r.URL.Query().Get("limit"); limStr != "" {
		if v, err := strconv.Atoi(limStr); err == nil {
			limit = v
		}
	}
	eventType := r.URL.Query().Get("type")

	limit = clamp(limit, 1, 100)
	offset = maxInt(offset, 0)

	events, err := s.service.ListEvents(r.Context(), eventType, offset, limit)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Message: "Internal server error"})
		return
	}

	response := make([]models.EventResponse, len(events))
	for i, event := range events {
		response[i] = models.EventToResponse(event)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *Server) StartEventHandler(w http.ResponseWriter, r *http.Request) {
	var req models.EventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Message: "Invalid request body"})
		return
	}

	event, err := s.service.StartEvent(r.Context(), req.Type)
	if err != nil {
		if derr, ok := err.(*service.DomainError); ok {
			w.Header().Set("Content-Type", "application/json")
			if derr == service.ErrInvalidType {
				w.WriteHeader(http.StatusBadRequest)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			json.NewEncoder(w).Encode(models.ErrorResponse{Message: derr.Message})
			return
		}
		log.Printf("Error creating event: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Message: "Internal server error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.EventToResponse(*event))
}

func (s *Server) FinishEventHandler(w http.ResponseWriter, r *http.Request) {
	var req models.EventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Message: "Invalid request body"})
		return
	}

	event, err := s.service.FinishEvent(r.Context(), req.Type)
	if err != nil {
		if derr, ok := err.(*service.DomainError); ok {
			w.Header().Set("Content-Type", "application/json")
			switch derr {
			case service.ErrInvalidType:
				w.WriteHeader(http.StatusBadRequest)
			case service.ErrNotFound:
				w.WriteHeader(http.StatusNotFound)
			default:
				w.WriteHeader(http.StatusInternalServerError)
			}
			json.NewEncoder(w).Encode(models.ErrorResponse{Message: derr.Message})
			return
		}
		log.Printf("Error finishing event: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Message: "Internal server error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.EventToResponse(*event))
}
