package app

import (
	"context"
	"fmt"
	"log"

	rediscache "github.com/liss-ai/url-shortener/internal/cache/redis"
	"github.com/liss-ai/url-shortener/internal/config"
	"github.com/liss-ai/url-shortener/internal/connection"
	"github.com/liss-ai/url-shortener/internal/repository/cached"
	"github.com/liss-ai/url-shortener/internal/repository/memory"
	"github.com/liss-ai/url-shortener/internal/repository/postgres"
	"github.com/liss-ai/url-shortener/internal/usecase"
)

func NewRepository(cfg config.Config) (usecase.LinkRepo, func(), error) {
	switch cfg.StorageType {
	case config.StorageMemory:
		repo, err := memory.NewRepository(memory.WithDump(cfg.MemoryDumpPath))
		if err != nil {
			log.Printf("load memory dump failed, starting with empty storage: %v", err)
			repo, err = memory.NewRepository()
			if err != nil {
				return nil, nil, fmt.Errorf("create memory repository: %w", err)
			}
		}

		ctx, cancel := context.WithCancel(context.Background())
		repo.StartAutoDump(ctx, cfg.MemoryDumpInterval, func(err error) {
			log.Printf("memory dump failed: %v", err)
		})

		return repo, func() {
			cancel()
			if err := repo.Dump(); err != nil {
				log.Printf("final memory dump failed: %v", err)
			}
		}, nil
	case config.StoragePostgres:
		db, err := connection.NewPostgres(cfg.PostgresDSN)
		if err != nil {
			return nil, nil, fmt.Errorf("create postgres connection: %w", err)
		}

		var repo usecase.LinkRepo = postgres.NewRepository(db)
		var redisClient *rediscache.Client

		if cfg.RedisEnabled {
			redisClient = rediscache.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, cfg.RedisTTL)
			repo = cached.NewRepository(repo, redisClient)
		}

		return repo, func() {
			if redisClient != nil {
				if err := redisClient.Close(); err != nil {
					log.Printf("close redis connection: %v", err)
				}
			}

			if err := db.Close(); err != nil {
				log.Printf("close postgres connection: %v", err)
			}
		}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported STORAGE_TYPE: %s", cfg.StorageType)
	}
}
