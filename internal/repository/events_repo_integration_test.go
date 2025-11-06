//go:build integration
// +build integration

package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"events-service/internal/db"
)

func TestEventsRepositoryIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	client, err := db.Connect(ctx, uri)
	if err != nil {
		t.Skipf("mongo not available: %v", err)
	}
	if err := db.Ping(ctx, client); err != nil {
		t.Skipf("mongo not available: %v", err)
	}

	dbName := os.Getenv("MONGODB_DB")
	if dbName == "" {
		dbName = "events_db"
	}
	mdb := client.Database(dbName)

	_ = mdb.Collection("events").Drop(ctx)

	repo, err := NewEventsRepository(mdb)
	if err != nil {
		t.Fatalf("init repo: %v", err)
	}

	typ := "integration_test"
	evt, err := repo.CreateEvent(ctx, typ)
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	if evt.Type != typ {
		t.Fatalf("unexpected type: %s", evt.Type)
	}

	found, err := repo.FindUnfinishedByType(ctx, typ)
	if err != nil {
		t.Fatalf("find unfinished: %v", err)
	}
	if found == nil {
		t.Fatalf("expected unfinished event")
	}

	if err := repo.FinishEvent(ctx, found); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if found.State != 1 {
		t.Fatalf("expected state finished, got %d", found.State)
	}
	if found.FinishedAt == nil {
		t.Fatalf("expected finishedAt to be set")
	}

	time.Sleep(100 * time.Millisecond)

	list, err := repo.FindEvents(ctx, typ, 0, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("expected events in list")
	}

	_ = mdb.Collection("events").Drop(ctx)
}
