package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GeminiAPIKey string
	Port         string
	Env          string
	MongoURI     string
	MongoDB      string
}

func Load() (*Config, error) {
	// Load .env in non-production environments; production injects env vars directly.
	_ = godotenv.Load()

	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI is not set")
	}

	mongoDB := os.Getenv("MONGO_DB")
	if mongoDB == "" {
		mongoDB = "ClauseIQ"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		GeminiAPIKey: key,
		Port:         port,
		Env:          os.Getenv("ENV"),
		MongoURI:     mongoURI,
		MongoDB:      mongoDB,
	}, nil
}
