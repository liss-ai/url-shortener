package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"

	rediscache "github.com/liss-ai/url-shortener/internal/cache/redis"
	"github.com/liss-ai/url-shortener/internal/config"
	"github.com/liss-ai/url-shortener/internal/delivery/http/handler"
	"github.com/liss-ai/url-shortener/internal/delivery/http/router"
	"github.com/liss-ai/url-shortener/internal/repository/cached"
	"github.com/liss-ai/url-shortener/internal/repository/memory"
	"github.com/liss-ai/url-shortener/internal/repository/postgres"
	"github.com/liss-ai/url-shortener/internal/usecase"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()

	repo, cleanup := mustCreateRepository(cfg)
	defer cleanup()

	service := usecase.NewLinkService(repo)
	linkHandler := handler.NewLinkHandler(service)
	r := router.NewRouter(linkHandler)

	log.Printf("server started on %s with storage=%s", cfg.HTTPAddr, cfg.StorageType)
	if err := http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Fatal(err)
	}
}

func mustCreateRepository(cfg config.Config) (usecase.LinkRepo, func()) {
	switch cfg.StorageType {
	case config.StorageMemory:
		repo, err := memory.NewRepositoryWithDump(cfg.MemoryDumpPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				repo = memory.NewRepository()
			} else {
				log.Printf("load memory dump failed, starting with empty storage: %v", err)
				repo = memory.NewRepository()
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
		}
	case config.StoragePostgres:
		if cfg.PostgresDSN == "" {
			log.Fatal("POSTGRES_DSN is required when STORAGE_TYPE=postgres")
		}

		db, err := sql.Open("pgx", cfg.PostgresDSN)
		if err != nil {
			log.Fatalf("open postgres connection: %v", err)
		}

		if err := db.Ping(); err != nil {
			_ = db.Close()
			log.Fatalf("ping postgres: %v", err)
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
		}
	default:
		log.Fatalf("unsupported STORAGE_TYPE: %s", cfg.StorageType)
	}

	return nil, func() {}
}
