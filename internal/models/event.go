package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StateStarted  = "started"
	StateFinished = "finished"
)

type Event struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Type       string             `bson:"type" json:"type"`
	State      int                `bson:"state" json:"-"`
	StartedAt  time.Time          `bson:"started_at" json:"startedAt"`
	FinishedAt *time.Time         `bson:"finished_at,omitempty" json:"finishedAt,omitempty"`
}

type EventResponse struct {
	Type       string  `json:"type"`
	State      string  `json:"state"`
	StartedAt  string  `json:"startedAt"`
	FinishedAt *string `json:"finishedAt,omitempty"`
}

type EventRequest struct {
	Type string `json:"type"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func EventToResponse(event Event) EventResponse {
	var state string
	var finishedAt *string

	if event.State == 0 {
		state = StateStarted
	} else {
		state = StateFinished
		if event.FinishedAt != nil {
			finishedAtStr := event.FinishedAt.Format(time.RFC3339)
			finishedAt = &finishedAtStr
		}
	}

	return EventResponse{
		Type:       event.Type,
		State:      state,
		StartedAt:  event.StartedAt.Format(time.RFC3339),
		FinishedAt: finishedAt,
	}
}
