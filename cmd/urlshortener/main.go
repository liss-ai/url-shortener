package main

import (
	"log"
	"net/http"

	"github.com/liss-ai/url-shortener/internal/app"
	"github.com/liss-ai/url-shortener/internal/config"
	"github.com/liss-ai/url-shortener/internal/delivery/http/handler"
	"github.com/liss-ai/url-shortener/internal/delivery/http/router"
	"github.com/liss-ai/url-shortener/internal/usecase"
)

func main() {
	cfg := config.Load()

	repo, cleanup, err := app.NewRepository(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	service := usecase.NewLinkService(repo)
	linkHandler := handler.NewLinkHandler(service)
	r := router.NewRouter(linkHandler)

	log.Printf("server started on %s with storage=%s", cfg.HTTPAddr, cfg.StorageType)
	if err := http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Fatal(err)
	}
}
