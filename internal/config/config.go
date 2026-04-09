package config

import (
	"os"
	"strconv"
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
	RedisEnabled       bool
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	RedisTTL           time.Duration
	MemoryDumpPath     string
	MemoryDumpInterval time.Duration
}

func Load() Config {
	return Config{
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		StorageType:        getEnv("STORAGE_TYPE", StorageMemory),
		PostgresDSN:        os.Getenv("POSTGRES_DSN"),
		RedisEnabled:       getEnv("REDIS_ENABLED", "false") == "true",
		RedisAddr:          getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:      os.Getenv("REDIS_PASSWORD"),
		RedisDB:            getIntEnv("REDIS_DB", 0),
		RedisTTL:           getDurationEnv("REDIS_TTL", time.Hour),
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

func getIntEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return number
}
