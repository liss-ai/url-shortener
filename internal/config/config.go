package config

import (
	"os"
	"time"
)

const (
	StorageMemory   = "memory"
	StoragePostgres = "postgres"
)

type Config struct {
	HTTPAddr           string
	StorageType        string
	PostgresDSN        string
	MemoryDumpPath     string
	MemoryDumpInterval time.Duration
}

func Load() Config {
	return Config{
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		StorageType:        getEnv("STORAGE_TYPE", StorageMemory),
		PostgresDSN:        os.Getenv("POSTGRES_DSN"),
		MemoryDumpPath:     os.Getenv("MEMORY_DUMP_PATH"),
		MemoryDumpInterval: getDurationEnv("MEMORY_DUMP_INTERVAL", 30*time.Second),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return duration
}
