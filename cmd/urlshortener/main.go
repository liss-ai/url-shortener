package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"context"

	"URLshorter/internal/config"
	"URLshorter/internal/delivery/http/handler"
	"URLshorter/internal/delivery/http/router"
	"URLshorter/internal/repository/memory"
	"URLshorter/internal/repository/postgres"
	"URLshorter/internal/usecase"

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

		return postgres.NewRepository(db), func() {
			if err := db.Close(); err != nil {
				log.Printf("close postgres connection: %v", err)
			}
		}
	default:
		log.Fatalf("unsupported STORAGE_TYPE: %s", cfg.StorageType)
	}

	return nil, func() {}
}
