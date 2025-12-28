package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type config struct {
	DatabaseConnection string
	Environment        string
	Session            SessionConfig
}

type SessionConfig struct {
	IdleTimeout time.Duration
	MaxLifeTime time.Duration
	SlideWindow time.Duration
}

func Load() *config {
	if os.Getenv("ENVIRONMENT") == "development" {
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatal(err)
		}
	}

	config := &config{
		DatabaseConnection: os.Getenv("DATABASE_CONNECTION"),
		Environment:        os.Getenv("ENVIRONMENT"),
		Session: SessionConfig{
			IdleTimeout: getDuration("SESSION_IDLE_TIMEOUT", time.Hour),
			MaxLifeTime: getDuration("SESSION_MAX_LIFETIME", 7*24*time.Hour),
			SlideWindow: getDuration("SESSION_SLIDE_WINDOW", 40*time.Minute),
		},
	}

	return config
}

func getDuration(key string, defaultVal time.Duration) time.Duration {
	val := os.Getenv(key)
	if val != "" {
		parsedDuration, err := time.ParseDuration(val)
		if err != nil {
			log.Fatalf("Error parsing the duration value of variable %s", key)
		}
		return parsedDuration
	}

	return defaultVal
}
