package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/liss-ai/url-shortener/internal/app"
	"github.com/liss-ai/url-shortener/internal/config"
	"github.com/liss-ai/url-shortener/internal/delivery/http/handler"
	"github.com/liss-ai/url-shortener/internal/delivery/http/router"
	"github.com/liss-ai/url-shortener/internal/usecase"
	"github.com/liss-ai/url-shortener/pkg/shortcode"
)

func main() {
	cfg := config.Load()

	repo, cleanup, err := app.NewRepository(cfg)
	if err != nil {
		log.Fatal(err)
	}

	generator := shortcode.NewRandomGenerator()
	service := usecase.NewLinkService(repo, generator, generator)
	linkHandler := handler.NewLinkHandler(service)
	r := router.NewRouter(linkHandler)
	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}

	log.Printf("server started on %s with storage=%s", cfg.HTTPAddr, cfg.StorageType)

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- server.ListenAndServe()
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			cleanup()
			log.Fatal(err)
		}
	case <-signalCtx.Done():
		log.Printf("shutdown signal received, stopping server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}

		if err := <-serverErrCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server stopped with error: %v", err)
		}
	}

	cleanup()
}
