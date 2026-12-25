package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	AppEnv       string
	DatabaseURL  string
	DBMaxConns   int32
	PollInterval time.Duration
}

func Load() (Config, error) {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return Config{}, fmt.Errorf("DATABASE_URL env variable is required")
	}

	port := getEnv("PORT", "8080")
	appEnv := getEnv("APP_ENV", "local")

	maxConns, err := strconv.Atoi(getEnv("DB_MAX_CONNS", "2"))
	if err != nil || maxConns < 1 {
		return Config{}, fmt.Errorf("DB_MAX_CONNS must be a positive integer")
	}

	pollSec, err := strconv.Atoi(getEnv("POLL_INTERVAL_SECONDS", "2"))
	if err != nil || pollSec < 1 {
		return Config{}, fmt.Errorf("POLL_INTERVAL_SECONDS must be a positive integer")
	}

	return Config{
		DatabaseURL:  dbUrl,
		Port:         port,
		AppEnv:       appEnv,
		DBMaxConns:   int32(maxConns),
		PollInterval: time.Duration(pollSec) * time.Second,
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
