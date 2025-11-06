package config

import (
	"os"
)

type Config struct {
	Port     string
	MongoURI string
	Database string
}

func FromEnv() Config {
	port := getenvDefault("PORT", "8080")
	mongoURI := getenvDefault("MONGODB_URI", "mongodb://localhost:27017")
	dbName := getenvDefault("MONGODB_DB", "events_db")

	return Config{
		Port:     port,
		MongoURI: mongoURI,
		Database: dbName,
	}
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
