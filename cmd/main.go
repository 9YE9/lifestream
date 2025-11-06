package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"events-service/internal/config"
	"events-service/internal/db"
	"events-service/internal/handlers"
	router "events-service/internal/http"
	"events-service/internal/repository"
	"events-service/internal/service"
)

func main() {
	cfg := config.FromEnv()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := db.Connect(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		_ = client.Disconnect(context.Background())
	}()

	if err := db.Ping(ctx, client); err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}
	log.Println("Connected to MongoDB successfully")

	mdb := client.Database(cfg.Database)
	repo, err := repository.NewEventsRepository(mdb)
	if err != nil {
		log.Fatalf("Failed to init repository: %v", err)
	}
	svc := service.NewEventService(repo)
	server := handlers.NewServer(svc)
	r := router.NewRouter(server)

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", cfg.Port), r))
}
