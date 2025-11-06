package repository

import (
	"context"
	"time"

	"events-service/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type EventsRepository struct {
	collection *mongo.Collection
}

func NewEventsRepository(db *mongo.Database) (*EventsRepository, error) {
	collection := db.Collection("events")

	indexModel := mongo.IndexModel{
		Keys: bson.D{
			bson.E{Key: "type", Value: 1},
			bson.E{Key: "state", Value: 1},
		},
	}
	if _, err := collection.Indexes().CreateOne(context.Background(), indexModel); err != nil {
		return nil, err
	}
	if _, err := collection.Indexes().CreateOne(context.Background(), mongo.IndexModel{Keys: bson.D{{Key: "started_at", Value: -1}}}); err != nil {
		return nil, err
	}

	return &EventsRepository{collection: collection}, nil
}

func (r *EventsRepository) FindEvents(ctx context.Context, eventType string, offset, limit int) ([]models.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if eventType != "" {
		filter["type"] = eventType
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "started_at", Value: -1}}).
		SetSkip(int64(offset)).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []models.Event
	if err = cursor.All(ctx, &events); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *EventsRepository) FindUnfinishedByType(ctx context.Context, eventType string) (*models.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{
		"type":  eventType,
		"state": 0,
	}

	var event models.Event
	err := r.collection.FindOne(ctx, filter).Decode(&event)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (r *EventsRepository) CreateEvent(ctx context.Context, eventType string) (*models.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	event := models.Event{
		ID:        primitive.NewObjectID(),
		Type:      eventType,
		State:     0,
		StartedAt: time.Now(),
	}

	_, err := r.collection.InsertOne(ctx, event)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (r *EventsRepository) FinishEvent(ctx context.Context, event *models.Event) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"state":       1,
			"finished_at": now,
		},
	}

	_, err := r.collection.UpdateByID(ctx, event.ID, update)
	if err != nil {
		return err
	}

	event.State = 1
	event.FinishedAt = &now
	return nil
}
